package domain

import (
	"context"
	"errors"
	"time"
)

// ══════════════════════════════════════════════
//  PAYMENT SERVICE — DOMAIN LAYER
// ══════════════════════════════════════════════

type PaymentStatus string
type PaymentMethod string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentSuccess  PaymentStatus = "success"
	PaymentFailed   PaymentStatus = "failed"
	PaymentRefunded PaymentStatus = "refunded"

	MethodCard      PaymentMethod = "card"
	MethodKaspi     PaymentMethod = "kaspi_pay"
	MethodHalyk     PaymentMethod = "halyk_bank"
)

var (
	ErrPaymentNotFound   = errors.New("payment not found")
	ErrPaymentFailed     = errors.New("payment processing failed") // каждый 5-й
	ErrAlreadyRefunded   = errors.New("payment already refunded")
	ErrInvalidAmount     = errors.New("invalid amount")
)

type Payment struct {
	ID             string        `json:"id"              db:"id"`
	OrderID        string        `json:"order_id"        db:"order_id"`
	UserID         string        `json:"user_id"         db:"user_id"`
	Amount         float64       `json:"amount"          db:"amount"`
	Method         PaymentMethod `json:"method"          db:"method"`
	Status         PaymentStatus `json:"status"          db:"status"`
	TransactionNo  string        `json:"transaction_no"  db:"transaction_no"`
	GlobalCount    int           `json:"global_count"    db:"global_count"` // счётчик всех платежей
	ErrorMessage   string        `json:"error_message"   db:"error_message"`
	CreatedAt      time.Time     `json:"created_at"      db:"created_at"`
}

// IsFailureDue — возвращает true если это каждый 5-й платёж
func IsFailureDue(count int) bool {
	return count > 0 && count%5 == 0
}

// ─── Repository Interface ─────────────────────

type PaymentRepository interface {
	Create(ctx context.Context, p *Payment) error
	GetByID(ctx context.Context, id string) (*Payment, error)
	GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*Payment, int, error)
	UpdateStatus(ctx context.Context, id string, status PaymentStatus) error
	GetGlobalCount(ctx context.Context) (int, error) // для счётчика каждого 5-го
}

type PaymentCache interface {
	Set(ctx context.Context, key string, p *Payment, ttl time.Duration) error
	Get(ctx context.Context, key string) (*Payment, error)
	Delete(ctx context.Context, key string) error
	IncrGlobalCounter(ctx context.Context) (int, error) // атомарный инкремент в Redis
}

type EventPublisher interface {
	Publish(ctx context.Context, subject string, data interface{}) error
}

// ─── NATS Events ──────────────────────────────

const (
	EventPaymentSuccess = "payment.success"
	EventPaymentFailed  = "payment.failed"
	EventPaymentRefund  = "payment.refunded"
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
	Count     int       `json:"count"` // номер платежа
	Time      time.Time `json:"time"`
}
