package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	trainhttp "train-service/internal/delivery/http"
	"train-service/internal/repository"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

func main() {
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/trains?sslmode=disable")
	port  := getEnv("HTTP_PORT", "8082")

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
	log.Println("train migrations applied ✓")

	repo := repository.NewPostgresTrainRepo(db)

	// ★ Seed вагоны и места при первом запуске
	ctx := context.Background()
	if err := repo.SeedSeatsIfEmpty(ctx); err != nil {
		log.Printf("seed warning: %v", err)
	} else {
		log.Println("seats seeded ✓")
	}

	r := mux.NewRouter()
	handler := trainhttp.NewTrainHandler(repo)
	handler.Register(r)

	r.HandleFunc("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte(`{"status":"ok","service":"train-service"}`))
	}).Methods("GET")

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	})

	log.Printf("╔══════════════════════════════╗")
	log.Printf("║  train-service  :%s         ║", port)
	log.Printf("╚══════════════════════════════╝")

	if err := http.ListenAndServe(":"+port, c.Handler(r)); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
