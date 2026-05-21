package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"auth-service/internal/domain"
	"auth-service/internal/repository"
	"auth-service/internal/usecase"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/auth?sslmode=disable")
	httpPort := getEnv("HTTP_PORT", "8081")
	grpcPort := getEnv("PORT", "50055")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	for i := 0; i < 15; i++ {
		if err := db.Ping(); err == nil {
			break
		}
		log.Printf("waiting for postgres... %d/15", i+1)
		time.Sleep(2 * time.Second)
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatalf("migration driver: %v", err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://migrations", "postgres", driver)
	if err != nil {
		log.Fatalf("migration init: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("migration: %v", err)
	}
	log.Println("auth migrations applied ✓")

	repo := repository.NewPostgresUserRepo(db)
	uc := usecase.NewAuthUseCase(repo)

	go startHTTP(uc, httpPort)

	startGRPC(uc, grpcPort)
}

func startHTTP(uc *usecase.AuthUseCase, port string) {
	r := mux.NewRouter()
	r.Use(corsMiddleware)

	r.HandleFunc("/auth/register", handleRegister(uc)).Methods("POST", "OPTIONS")
	r.HandleFunc("/auth/login", handleLogin(uc)).Methods("POST", "OPTIONS")
	r.HandleFunc("/auth/refresh", handleRefresh(uc)).Methods("POST", "OPTIONS")
	r.HandleFunc("/auth/logout", handleLogout(uc)).Methods("POST", "OPTIONS")
	r.HandleFunc("/auth/me", jwtMiddleware(uc, handleMe(uc))).Methods("GET", "OPTIONS")

	log.Printf("auth-service HTTP  :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("http: %v", err)
	}
}

func handleRegister(uc *usecase.AuthUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email     string `json:"email"`
			Phone     string `json:"phone"`
			Password  string `json:"password"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, "invalid body", 400)
			return
		}
		user, tokens, err := uc.Register(r.Context(), req.Email, req.Phone, req.Password, req.FirstName, req.LastName)
		if err != nil {
			jsonError(w, err.Error(), 400)
			return
		}
		jsonOK(w, map[string]interface{}{
			"user":          user,
			"access_token":  tokens.AccessToken,
			"refresh_token": tokens.RefreshToken,
			"expires_at":    tokens.ExpiresAt,
		})
	}
}

func handleLogin(uc *usecase.AuthUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, "invalid body", 400)
			return
		}
		user, tokens, err := uc.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			jsonError(w, err.Error(), 401)
			return
		}
		jsonOK(w, map[string]interface{}{
			"user":          user,
			"access_token":  tokens.AccessToken,
			"refresh_token": tokens.RefreshToken,
			"expires_at":    tokens.ExpiresAt,
		})
	}
}

func handleRefresh(uc *usecase.AuthUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, "invalid body", 400)
			return
		}
		tokens, err := uc.RefreshToken(r.Context(), req.RefreshToken)
		if err != nil {
			jsonError(w, err.Error(), 401)
			return
		}
		jsonOK(w, tokens)
	}
}

func handleLogout(uc *usecase.AuthUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = uc.Logout(r.Context(), req.RefreshToken)
		jsonOK(w, map[string]bool{"success": true})
	}
}

func handleMe(uc *usecase.AuthUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value("user_id").(string)
		user, err := uc.GetProfile(r.Context(), userID)
		if err != nil {
			jsonError(w, "not found", 404)
			return
		}
		jsonOK(w, user)
	}
}

type grpcAuthServer struct {
	uc *usecase.AuthUseCase
}

func startGRPC(uc *usecase.AuthUseCase, port string) {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}
	srv := grpc.NewServer()

	reflection.Register(srv)
	log.Printf("auth-service gRPC  :%s", port)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("grpc serve: %v", err)
	}
}

func jwtMiddleware(uc *usecase.AuthUseCase, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			jsonError(w, "unauthorized", 401)
			return
		}
		claims, err := uc.ValidateToken(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			jsonError(w, "invalid token", 401)
			return
		}
		ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "role", string(claims.Role))
		next(w, r.WithContext(ctx))
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func jsonOK(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   msg,
		"success": false,
	})
}

var _ = domain.ErrUserNotFound

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
