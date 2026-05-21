package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

type ctxKey string

const (
	ctxUserID   ctxKey = "user_id"
	ctxUserRole ctxKey = "user_role"
)

var (
	authURL         string
	trainURL        string
	orderURL        string
	paymentURL      string
	notificationURL string
	jwtSecret       []byte
)

func main() {
	authURL         = getEnv("AUTH_SERVICE_URL",         "http://auth-service:8081")
	trainURL        = getEnv("TRAIN_SERVICE_URL",        "http://train-service:8082")
	orderURL        = getEnv("ORDER_SERVICE_URL",        "http://order-service:8083")
	paymentURL      = getEnv("PAYMENT_SERVICE_URL",      "http://payment-service:8084")
	notificationURL = getEnv("NOTIFICATION_SERVICE_URL", "http://notification-service:8085")
	jwtSecret       = []byte(getEnv("JWT_SECRET", "supersecretkey"))
	port            := getEnv("PORT", "8080")

	r := mux.NewRouter()

	r.PathPrefix("/auth/").HandlerFunc(proxy(authURL))
	r.HandleFunc("/health", healthCheck).Methods("GET")

	api := r.PathPrefix("/api").Subrouter()
	api.Use(jwtMiddleware)
	api.PathPrefix("/trains").HandlerFunc(proxy(trainURL))
	api.PathPrefix("/orders").HandlerFunc(proxy(orderURL))
	api.PathPrefix("/payments").HandlerFunc(proxy(paymentURL))
	api.PathPrefix("/notifications").HandlerFunc(proxy(notificationURL))

	protected := r.NewRoute().Subrouter()
	protected.Use(jwtMiddleware)
	protected.PathPrefix("/trains/").HandlerFunc(proxy(trainURL))
	protected.PathPrefix("/orders/").HandlerFunc(proxy(orderURL))
	protected.PathPrefix("/payments/").HandlerFunc(proxy(paymentURL))
	protected.PathPrefix("/notifications/").HandlerFunc(proxy(notificationURL))

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: false,
	})

	log.Printf("╔══════════════════════════════╗")
	log.Printf("║  api-gateway       :%s      ║", port)
	log.Printf("╚══════════════════════════════╝")

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      c.Handler(r),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

var corsHeaders = map[string]bool{
	"Access-Control-Allow-Origin":      true,
	"Access-Control-Allow-Methods":     true,
	"Access-Control-Allow-Headers":     true,
	"Access-Control-Allow-Credentials": true,
	"Access-Control-Expose-Headers":    true,
	"Access-Control-Max-Age":           true,
}

func proxy(target string) http.HandlerFunc {
	client := &http.Client{Timeout: 30 * time.Second}
	return func(w http.ResponseWriter, r *http.Request) {
		url := target + r.RequestURI
		body, _ := io.ReadAll(r.Body)

		req, err := http.NewRequestWithContext(r.Context(), r.Method, url, bytes.NewReader(body))
		if err != nil {
			jsonErr(w, "proxy build error", 502)
			return
		}
		for k, vv := range r.Header {
			for _, v := range vv {
				req.Header.Add(k, v)
			}
		}
		if uid, ok := r.Context().Value(ctxUserID).(string); ok && uid != "" {
			req.Header.Set("X-User-ID", uid)
			if role, ok := r.Context().Value(ctxUserRole).(string); ok {
				req.Header.Set("X-User-Role", role)
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			jsonErr(w, fmt.Sprintf("service unavailable: %v", err), 503)
			return
		}
		defer resp.Body.Close()

		for k, vv := range resp.Header {
			if corsHeaders[k] {
				continue
			}
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}

func jwtMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			next.ServeHTTP(w, r)
			return
		}
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			jsonErr(w, "missing Authorization header", 401)
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("bad method")
			}
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			jsonErr(w, "invalid or expired token", 401)
			return
		}
		claims := token.Claims.(jwt.MapClaims)
		uid, _  := claims["user_id"].(string)
		role, _ := claims["role"].(string)

		ctx := context.WithValue(r.Context(), ctxUserID, uid)
		ctx  = context.WithValue(ctx, ctxUserRole, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "api-gateway",
		"time":    time.Now().Format(time.RFC3339),
	})
}

func jsonErr(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{"error": msg, "success": false})
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
