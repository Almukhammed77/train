package domain

import (
	"context"
	"errors"
	"time"
)

// ══════════════════════════════════════════════
//  DOMAIN LAYER — только бизнес-сущности и интерфейсы.
//  Никаких зависимостей от БД, gRPC, HTTP.
// ══════════════════════════════════════════════

// ─── Entities ─────────────────────────────────

type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusPaid      OrderStatus = "paid"
	StatusCancelled OrderStatus = "cancelled"
	StatusRefunded  OrderStatus = "refunded"
)

var (
	ErrOrderNotFound    = errors.New("order not found")
	ErrOrderMaxTickets  = errors.New("maximum 4 tickets per order")
	ErrOrderAlreadyPaid = errors.New("order already paid")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrSeatOccupied     = errors.New("seat already occupied")
)

type Passenger struct {
	FirstName    string `json:"first_name" db:"first_name"`
	LastName     string `json:"last_name"  db:"last_name"`
	IIN          string `json:"iin"        db:"iin"`
	DocumentType string `json:"document_type" db:"document_type"`
	DocumentNo   string `json:"document_no"   db:"document_no"`
	Phone        string `json:"phone"      db:"phone"`
	Email        string `json:"email"      db:"email"`
}

type TicketItem struct {
	SeatID    string    `json:"seat_id"    db:"seat_id"`
	Passenger Passenger `json:"passenger"`
	Price     float64   `json:"price"      db:"price"`
}

type Order struct {
	ID          string      `json:"id"           db:"id"`
	UserID      string      `json:"user_id"      db:"user_id"`
	RouteID     string      `json:"route_id"     db:"route_id"`
	Items       []TicketItem `json:"items"`
	TotalAmount float64     `json:"total_amount" db:"total_amount"`
	Status      OrderStatus `json:"status"       db:"status"`
	CreatedAt   time.Time   `json:"created_at"   db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"   db:"updated_at"`
}

// ─── Repository Interface ─────────────────────
// Usecase зависит от этого интерфейса, а не от конкретной БД

type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id string) (*Order, error)
	GetByUserID(ctx context.Context, userID string) ([]*Order, error)
	UpdateStatus(ctx context.Context, id string, status OrderStatus) error
	Delete(ctx context.Context, id string) error
}

// ─── Cache Interface ──────────────────────────

type OrderCache interface {
	Set(ctx context.Context, key string, order *Order, ttl time.Duration) error
	Get(ctx context.Context, key string) (*Order, error)
	Delete(ctx context.Context, key string) error
}

// ─── Event Publisher Interface ────────────────
// Для публикации событий в NATS

type EventPublisher interface {
	Publish(ctx context.Context, subject string, data interface{}) error
}

// ─── NATS Events ──────────────────────────────

const (
	EventOrderCreated   = "order.created"
	EventOrderCancelled = "order.cancelled"
	EventOrderPaid      = "order.paid"
)

type OrderCreatedEvent struct {
	OrderID  string    `json:"order_id"`
	UserID   string    `json:"user_id"`
	RouteID  string    `json:"route_id"`
	Total    float64   `json:"total"`
	Email    string    `json:"email"`
	Phone    string    `json:"phone"`
	Time     time.Time `json:"time"`
}

type OrderCancelledEvent struct {
	OrderID string    `json:"order_id"`
	UserID  string    `json:"user_id"`
	Time    time.Time `json:"time"`
}
