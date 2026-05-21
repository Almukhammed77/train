package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"notification-service/internal/domain"
	"notification-service/internal/repository"
	"notification-service/internal/usecase"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/gorilla/mux"
	"github.com/nats-io/nats.go"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

type PaymentSuccessEvent struct {
	PaymentID     string    `json:"payment_id"`
	OrderID       string    `json:"order_id"`
	UserID        string    `json:"user_id"`
	Amount        float64   `json:"amount"`
	TransactionNo string    `json:"transaction_no"`
	Time          time.Time `json:"time"`
}

type PaymentFailedEvent struct {
	PaymentID string    `json:"payment_id"`
	OrderID   string    `json:"order_id"`
	UserID    string    `json:"user_id"`
	Reason    string    `json:"reason"`
	Time      time.Time `json:"time"`
}

func main() {
	dbURL   := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable")
	port    := getEnv("HTTP_PORT", "8085")
	natsURL := getEnv("NATS_URL", "nats://nats:4222")
	authURL := getEnv("AUTH_SERVICE_URL", "http://auth-service:8081")

	db, err := sql.Open("postgres", dbURL)
	if err != nil { log.Fatalf("db: %v", err) }
	defer db.Close()

	for i := 0; i < 15; i++ {
		if db.Ping() == nil { break }
		log.Printf("waiting postgres %d/15", i+1)
		time.Sleep(2 * time.Second)
	}

	drv, _ := postgres.WithInstance(db, &postgres.Config{})
	m, err := migrate.NewWithDatabaseInstance("file://migrations", "postgres", drv)
	if err != nil { log.Fatalf("migration: %v", err) }
	if err := m.Up(); err != nil && err != migrate.ErrNoChange { log.Fatalf("migration up: %v", err) }
	log.Println("notification migrations ✓")

	repo    := repository.NewPostgresNotifRepo(db)
	smtpCfg := usecase.LoadSMTPConfig()
	uc      := usecase.NewNotificationUseCase(smtpCfg, repo)

	// Подключаемся к NATS
	nc, err := nats.Connect(natsURL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(30),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		log.Printf("[nats] connect error: %v — email notifications disabled", err)
	} else {
		log.Println("[nats] connected ✓")

		// Подписка на успешный платёж
		nc.Subscribe("payment.success", func(msg *nats.Msg) {
			var evt PaymentSuccessEvent
			if err := json.Unmarshal(msg.Data, &evt); err != nil {
				log.Printf("[nats] parse error: %v", err)
				return
			}
			log.Printf("[nats] payment.success: order=%s user=%s amount=%.0f", evt.OrderID, evt.UserID, evt.Amount)

			email := getUserEmail(authURL, evt.UserID)
			if email == "" {
				log.Printf("[nats] could not get email for user %s", evt.UserID)
				return
			}

			uc.Send(context.Background(), evt.UserID, evt.OrderID, email, usecase.NotifPaymentSuccess)
		})

		// Подписка на неудачный платёж
		nc.Subscribe("payment.failed", func(msg *nats.Msg) {
			var evt PaymentFailedEvent
			if err := json.Unmarshal(msg.Data, &evt); err != nil {
				return
			}
			log.Printf("[nats] payment.failed: order=%s user=%s", evt.OrderID, evt.UserID)

			email := getUserEmail(authURL, evt.UserID)
			if email == "" { return }

			uc.Send(context.Background(), evt.UserID, evt.OrderID, email, usecase.NotifPaymentFailed)
		})

		log.Println("[nats] subscribed to payment.success, payment.failed ✓")
	}

	r := mux.NewRouter()

	r.HandleFunc("/notifications/my", func(w http.ResponseWriter, req *http.Request) {
		userID := req.Header.Get("X-User-ID")
		if userID == "" { jsonErr(w, "unauthorized", 401); return }
		list, _ := uc.GetNotifications(req.Context(), userID)
		if list == nil { list = []*domain.Notification{} }
		jsonOK(w, map[string]interface{}{"notifications": list})
	}).Methods("GET")

	r.HandleFunc("/notifications/{id}/read", func(w http.ResponseWriter, req *http.Request) {
		vars := mux.Vars(req)
		uc.MarkAsRead(req.Context(), vars["id"])
		jsonOK(w, map[string]bool{"success": true})
	}).Methods("POST")

	r.HandleFunc("/notifications/send", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			UserID  string `json:"user_id"`
			OrderID string `json:"order_id"`
			Email   string `json:"email"`
			Type    string `json:"type"`
		}
		json.NewDecoder(req.Body).Decode(&body)
		uc.Send(context.Background(), body.UserID, body.OrderID, body.Email,
			usecase.NotificationType(body.Type))
		jsonOK(w, map[string]bool{"success": true})
	}).Methods("POST")

	r.HandleFunc("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "notification-service"})
	}).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization", "X-User-ID"},
	})

	log.Printf("notification-service :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, c.Handler(r)))
}

// getUserEmail получает email пользователя из auth-service
func getUserEmail(authURL, userID string) string {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(authURL + "/auth/users/" + userID)
	if err != nil {
		log.Printf("[auth] get user error: %v", err)
		return ""
	}
	defer resp.Body.Close()
	var result struct {
		Email string `json:"email"`
		User  struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	if result.Email != "" { return result.Email }
	return result.User.Email
}

func jsonOK(w http.ResponseWriter, d interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(d)
}
func jsonErr(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{"error": msg})
}
func getEnv(k, fallback string) string {
	if v := os.Getenv(k); v != "" { return v }
	return fallback
}
