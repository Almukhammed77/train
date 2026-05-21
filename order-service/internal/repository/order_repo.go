package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"order-service/internal/domain"

	_ "github.com/lib/pq"
)

// ══════════════════════════════════════════════
//  REPOSITORY LAYER — PostgreSQL реализация
// ══════════════════════════════════════════════

type postgresOrderRepo struct {
	db *sql.DB
}

func NewPostgresOrderRepo(db *sql.DB) domain.OrderRepository {
	return &postgresOrderRepo{db: db}
}

func (r *postgresOrderRepo) Create(ctx context.Context, o *domain.Order) error {
	itemsJSON, err := json.Marshal(o.Items)
	if err != nil {
		return fmt.Errorf("marshal items: %w", err)
	}

	query := `
		INSERT INTO orders (id, user_id, route_id, items, total_amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err = r.db.ExecContext(ctx, query,
		o.ID, o.UserID, o.RouteID, itemsJSON,
		o.TotalAmount, string(o.Status), o.CreatedAt, o.UpdatedAt,
	)
	return err
}

func (r *postgresOrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	query := `
		SELECT id, user_id, route_id, items, total_amount, status, created_at, updated_at
		FROM orders WHERE id = $1`

	row := r.db.QueryRowContext(ctx, query, id)
	return scanOrder(row)
}

func (r *postgresOrderRepo) GetByUserID(ctx context.Context, userID string) ([]*domain.Order, error) {
	query := `
		SELECT id, user_id, route_id, items, total_amount, status, created_at, updated_at
		FROM orders WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*domain.Order
	for rows.Next() {
		var (
			id, userID, routeID, status string
			itemsJSON                   []byte
			total                       float64
			createdAt, updatedAt        time.Time
		)
		if err := rows.Scan(&id, &userID, &routeID, &itemsJSON, &total, &status, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		var items []domain.TicketItem
		_ = json.Unmarshal(itemsJSON, &items)
		orders = append(orders, &domain.Order{
			ID: id, UserID: userID, RouteID: routeID,
			Items: items, TotalAmount: total,
			Status:    domain.OrderStatus(status),
			CreatedAt: createdAt, UpdatedAt: updatedAt,
		})
	}
	return orders, rows.Err()
}

func (r *postgresOrderRepo) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error {
	query := `UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, string(status), time.Now(), id)
	return err
}

func (r *postgresOrderRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM orders WHERE id = $1`, id)
	return err
}

func scanOrder(row *sql.Row) (*domain.Order, error) {
	var (
		id, userID, routeID, status string
		itemsJSON                   []byte
		total                       float64
		createdAt, updatedAt        time.Time
	)
	if err := row.Scan(&id, &userID, &routeID, &itemsJSON, &total, &status, &createdAt, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrOrderNotFound
		}
		return nil, err
	}
	var items []domain.TicketItem
	_ = json.Unmarshal(itemsJSON, &items)
	return &domain.Order{
		ID: id, UserID: userID, RouteID: routeID,
		Items: items, TotalAmount: total,
		Status:    domain.OrderStatus(status),
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}, nil
}

// ─── Redis Cache ──────────────────────────────

type redisOrderCache struct {
	client redisClient
}

// redisClient — интерфейс для тестирования (можно подменить моком)
type redisClient interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	Del(ctx context.Context, key string) error
}

func NewRedisOrderCache(client redisClient) domain.OrderCache {
	return &redisOrderCache{client: client}
}

func (c *redisOrderCache) Set(ctx context.Context, key string, order *domain.Order, ttl time.Duration) error {
	data, err := json.Marshal(order)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, ttl)
}

func (c *redisOrderCache) Get(ctx context.Context, key string) (*domain.Order, error) {
	data, err := c.client.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	var order domain.Order
	if err := json.Unmarshal(data, &order); err != nil {
		return nil, err
	}
	return &order, nil
}

func (c *redisOrderCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key)
}

// RedisClientIface — exported for main.go stub
type RedisClientIface interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	Del(ctx context.Context, key string) error
}
