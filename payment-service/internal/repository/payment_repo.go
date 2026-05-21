package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"payment-service/internal/domain"

	_ "github.com/lib/pq"
)

// ══════════════════════════════════════════════
//  PAYMENT REPOSITORY — PostgreSQL
// ══════════════════════════════════════════════

type postgresPaymentRepo struct {
	db *sql.DB
}

func NewPostgresPaymentRepo(db *sql.DB) domain.PaymentRepository {
	return &postgresPaymentRepo{db: db}
}

func (r *postgresPaymentRepo) Create(ctx context.Context, p *domain.Payment) error {
	q := `INSERT INTO payments (id, order_id, user_id, amount, method, status, transaction_no, global_count, error_message, created_at)
		  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	_, err := r.db.ExecContext(ctx, q,
		p.ID, p.OrderID, p.UserID, p.Amount, string(p.Method),
		string(p.Status), p.TransactionNo, p.GlobalCount, p.ErrorMessage, p.CreatedAt,
	)
	return err
}

func (r *postgresPaymentRepo) GetByID(ctx context.Context, id string) (*domain.Payment, error) {
	q := `SELECT id, order_id, user_id, amount, method, status, transaction_no, global_count, COALESCE(error_message,''), created_at
		  FROM payments WHERE id=$1`
	return scanPayment(r.db.QueryRowContext(ctx, q, id))
}

func (r *postgresPaymentRepo) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Payment, int, error) {
	var total int
	r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments WHERE user_id=$1`, userID).Scan(&total)

	rows, err := r.db.QueryContext(ctx,
		`SELECT id, order_id, user_id, amount, method, status, transaction_no, global_count, COALESCE(error_message,''), created_at
		 FROM payments WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []*domain.Payment
	for rows.Next() {
		p, err := scanPaymentRow(rows)
		if err != nil {
			return nil, 0, err
		}
		payments = append(payments, p)
	}
	return payments, total, rows.Err()
}

func (r *postgresPaymentRepo) UpdateStatus(ctx context.Context, id string, status domain.PaymentStatus) error {
	_, err := r.db.ExecContext(ctx, `UPDATE payments SET status=$1 WHERE id=$2`, string(status), id)
	return err
}

func (r *postgresPaymentRepo) GetGlobalCount(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments`).Scan(&count)
	return count, err
}

// ─── Redis Cache ──────────────────────────────

type PaymentCacheImpl struct{}

func NewPaymentCache() domain.PaymentCache {
	return &PaymentCacheImpl{}
}

func (c *PaymentCacheImpl) Set(ctx context.Context, key string, p *domain.Payment, ttl time.Duration) error {
	return nil // stub
}
func (c *PaymentCacheImpl) Get(ctx context.Context, key string) (*domain.Payment, error) {
	return nil, fmt.Errorf("not cached")
}
func (c *PaymentCacheImpl) Delete(ctx context.Context, key string) error { return nil }

// ★ IncrGlobalCounter — атомарный счётчик (без Redis используем БД)
func (c *PaymentCacheImpl) IncrGlobalCounter(ctx context.Context) (int, error) {
	return 0, fmt.Errorf("use db fallback")
}

// ─── Helpers ──────────────────────────────────

func scanPayment(row *sql.Row) (*domain.Payment, error) {
	p := &domain.Payment{}
	var method, status string
	err := row.Scan(&p.ID, &p.OrderID, &p.UserID, &p.Amount,
		&method, &status, &p.TransactionNo, &p.GlobalCount, &p.ErrorMessage, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrPaymentNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Method = domain.PaymentMethod(method)
	p.Status = domain.PaymentStatus(status)
	return p, nil
}

func scanPaymentRow(rows *sql.Rows) (*domain.Payment, error) {
	p := &domain.Payment{}
	var method, status string
	err := rows.Scan(&p.ID, &p.OrderID, &p.UserID, &p.Amount,
		&method, &status, &p.TransactionNo, &p.GlobalCount, &p.ErrorMessage, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	p.Method = domain.PaymentMethod(method)
	p.Status = domain.PaymentStatus(status)
	return p, nil
}
