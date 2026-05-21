package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	orderhttp "order-service/internal/delivery/http"
	"order-service/internal/domain"
	"order-service/internal/repository"
	"order-service/internal/usecase"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/gorilla/mux"
	"github.com/nats-io/nats.go"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

type noopPub struct{}
func (p *noopPub) Publish(_ context.Context, subject string, data interface{}) error {
	log.Printf("[event] %s", subject); return nil
}
var _ domain.EventPublisher = (*noopPub)(nil)

type redisStub struct{}
func (r *redisStub) Set(_ context.Context, _ string, _ *domain.Order, _ time.Duration) error { return nil }
func (r *redisStub) Get(_ context.Context, _ string) (*domain.Order, error) { return nil, context.DeadlineExceeded }
func (r *redisStub) Delete(_ context.Context, _ string) error { return nil }

func main() {
	dbURL   := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/orders?sslmode=disable")
	natsURL := getEnv("NATS_URL", "nats://nats:4222")
	port    := getEnv("HTTP_PORT", "8083")

	db, err := sql.Open("postgres", dbURL)
	if err != nil { log.Fatalf("db: %v", err) }
	defer db.Close()

	for i := 0; i < 15; i++ {
		if db.Ping() == nil { break }
		log.Printf("waiting postgres %d/15", i+1)
		time.Sleep(2 * time.Second)
	}

	drv, _ := postgres.WithInstance(db, &postgres.Config{})
	m, _ := migrate.NewWithDatabaseInstance("file://migrations", "postgres", drv)
	if m != nil {
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("migration: %v", err)
		}
	}
	log.Println("order migrations ✓")

	orderRepo  := repository.NewPostgresOrderRepo(db)
	orderCache := &redisStub{}

	var publisher domain.EventPublisher = &noopPub{}

	// Подключаемся к NATS с retry
	nc, err := nats.Connect(natsURL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(30),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		log.Printf("[nats] unavailable: %v", err)
	} else {
		log.Println("[nats] connected ✓")
		publisher = &natsPublisher{nc: nc}
		defer nc.Close()
	}

	uc := usecase.NewOrderUseCase(orderRepo, orderCache, publisher)

	// Подписываемся на payment.success
	if nc != nil {
		nc.Subscribe("payment.success", func(msg *nats.Msg) {
			var evt struct {
				OrderID string `json:"order_id"`
			}
			if err := json.Unmarshal(msg.Data, &evt); err != nil {
				log.Printf("[nats] parse error: %v", err)
				return
			}
			log.Printf("[nats] payment.success received, marking order %s as paid", evt.OrderID)
			if err := uc.MarkAsPaid(context.Background(), evt.OrderID); err != nil {
				log.Printf("[nats] MarkAsPaid error: %v", err)
			} else {
				log.Printf("[nats] order %s marked as PAID ✓", evt.OrderID)
			}
		})
		log.Println("[nats] subscribed to payment.success ✓")
	}

	r := mux.NewRouter()
	orderhttp.NewOrderHandler(uc).Register(r)
	r.HandleFunc("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "order-service"})
	}).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization", "X-User-ID", "X-User-Role"},
	})

	log.Printf("order-service :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, c.Handler(r)))
}

type natsPublisher struct{ nc *nats.Conn }
func (p *natsPublisher) Publish(_ context.Context, subject string, data interface{}) error {
	b, err := json.Marshal(data)
	if err != nil { return err }
	return p.nc.Publish(subject, b)
}

func getEnv(k, fallback string) string {
	if v := os.Getenv(k); v != "" { return v }
	return fallback
}
