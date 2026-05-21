package domain

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("notification not found")

type NotificationType string
const (
	NotifOrderCreated   NotificationType = "order_created"
	NotifPaymentSuccess NotificationType = "payment_success"
	NotifPaymentFailed  NotificationType = "payment_failed"
	NotifOrderCancelled NotificationType = "order_cancelled"
)

type Notification struct {
	ID        string           `json:"id"        db:"id"`
	UserID    string           `json:"user_id"   db:"user_id"`
	OrderID   string           `json:"order_id"  db:"order_id"`
	Type      NotificationType `json:"type"      db:"type"`
	Channel   string           `json:"channel"   db:"channel"`
	Message   string           `json:"message"   db:"message"`
	SentAt    time.Time        `json:"sent_at"   db:"sent_at"`
	IsRead    bool             `json:"is_read"   db:"is_read"`
}

type NotificationRepository interface {
	Save(ctx context.Context, n *Notification) error
	GetByUserID(ctx context.Context, userID string) ([]*Notification, error)
	MarkAsRead(ctx context.Context, id string) error
}
