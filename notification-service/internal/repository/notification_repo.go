package repository

import (
	"context"
	"database/sql"

	"notification-service/internal/domain"
	_ "github.com/lib/pq"
)

type postgresNotifRepo struct { db *sql.DB }

func NewPostgresNotifRepo(db *sql.DB) domain.NotificationRepository {
	return &postgresNotifRepo{db: db}
}

func (r *postgresNotifRepo) Save(ctx context.Context, n *domain.Notification) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO notifications (id, user_id, order_id, type, channel, message, sent_at, is_read)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		n.ID, n.UserID, n.OrderID, string(n.Type), n.Channel, n.Message, n.SentAt, n.IsRead)
	return err
}

func (r *postgresNotifRepo) GetByUserID(ctx context.Context, userID string) ([]*domain.Notification, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, order_id, type, channel, message, sent_at, is_read
		 FROM notifications WHERE user_id=$1 ORDER BY sent_at DESC`, userID)
	if err != nil { return nil, err }
	defer rows.Close()

	var list []*domain.Notification
	for rows.Next() {
		var n domain.Notification
		var tp string
		rows.Scan(&n.ID, &n.UserID, &n.OrderID, &tp, &n.Channel, &n.Message, &n.SentAt, &n.IsRead)
		n.Type = domain.NotificationType(tp)
		list = append(list, &n)
	}
	return list, rows.Err()
}

func (r *postgresNotifRepo) MarkAsRead(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notifications SET is_read=true WHERE id=$1`, id)
	return err
}
