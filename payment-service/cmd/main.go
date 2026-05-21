package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	paymenthttp "payment-service/internal/delivery/http"
	"payment-service/internal/domain"
	"payment-service/internal/repository"
	"payment-service/internal/usecase"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"github.com/rs/cors"
)

type natsPublisher struct{ nc *nats.Conn }

func (p *natsPublisher) Publish(_ context.Context, subject string, data interface{}) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	log.Printf("[nats] publish %s", subject)
	return p.nc.Publish(subject, b)
}

type noopPublisher struct{}

func (p *noopPublisher) Publish(_ context.Context, subject string, data interface{}) error {
	log.Printf("[event:noop] %s: %+v", subject, data)
	return nil
}

var _ domain.EventPublisher = (*noopPublisher)(nil)

func main() {
	dbURL   := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/payments?sslmode=disable")
	natsURL := getEnv("NATS_URL", "nats://localhost:4222")
	port    := getEnv("HTTP_PORT", "8084")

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

	driver, _ := postgres.WithInstance(db, &postgres.Config{})
	m, err := migrate.NewWithDatabaseInstance("file://migrations", "postgres", driver)
	if err != nil {
		log.Fatalf("migration init: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("migration: %v", err)
	}
	log.Println("payment migrations applied ✓")

	repo  := repository.NewPostgresPaymentRepo(db)
	cache := repository.NewPaymentCache()

	var publisher domain.EventPublisher = &noopPublisher{}
	nc, err := nats.Connect(natsURL,
		nats.Timeout(5*time.Second),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(10),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		log.Printf("[nats] unavailable, using noop: %v", err)
	} else {
		log.Printf("[nats] connected to %s", natsURL)
		publisher = &natsPublisher{nc: nc}
		defer nc.Close()
	}

	uc := usecase.NewPaymentUseCase(repo, cache, publisher)

	r := mux.NewRouter()
	paymenthttp.NewPaymentHandler(uc).Register(r)
	r.HandleFunc("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "payment-service"})
	}).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization", "X-User-ID", "X-User-Role"},
	})

	log.Printf("payment-service :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, c.Handler(r)))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
