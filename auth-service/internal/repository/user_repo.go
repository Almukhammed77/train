package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"auth-service/internal/domain"

	_ "github.com/lib/pq"
)

type postgresUserRepo struct {
	db *sql.DB
}

func NewPostgresUserRepo(db *sql.DB) domain.UserRepository {
	return &postgresUserRepo{db: db}
}

func (r *postgresUserRepo) Create(ctx context.Context, u *domain.User) error {
	q := `INSERT INTO users (id, email, phone, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
		  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	_, err := r.db.ExecContext(ctx, q,
		u.ID, u.Email, u.Phone, u.PasswordHash,
		u.FirstName, u.LastName, string(u.Role), u.IsActive,
		u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *postgresUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	q := `SELECT id, email, COALESCE(phone,''), password_hash, first_name, last_name, role, is_active, created_at, updated_at
		  FROM users WHERE id = $1`
	return scanUser(r.db.QueryRowContext(ctx, q, id))
}

func (r *postgresUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	q := `SELECT id, email, COALESCE(phone,''), password_hash, first_name, last_name, role, is_active, created_at, updated_at
		  FROM users WHERE email = $1`
	return scanUser(r.db.QueryRowContext(ctx, q, email))
}

func (r *postgresUserRepo) Update(ctx context.Context, u *domain.User) error {
	q := `UPDATE users SET phone=$1, first_name=$2, last_name=$3, updated_at=$4 WHERE id=$5`
	_, err := r.db.ExecContext(ctx, q, u.Phone, u.FirstName, u.LastName, time.Now(), u.ID)
	return err
}

func (r *postgresUserRepo) SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	q := `INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at) VALUES (gen_random_uuid(), $1, $2, $3)`
	_, err := r.db.ExecContext(ctx, q, userID, tokenHash, expiresAt)
	return err
}

func (r *postgresUserRepo) DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE token_hash=$1`, tokenHash)
	return err
}

func (r *postgresUserRepo) GetRefreshToken(ctx context.Context, tokenHash string) (string, error) {
	var userID string
	var expiresAt time.Time
	err := r.db.QueryRowContext(ctx,
		`SELECT user_id, expires_at FROM refresh_tokens WHERE token_hash=$1`,
		tokenHash,
	).Scan(&userID, &expiresAt)
	if err != nil {
		return "", domain.ErrTokenInvalid
	}
	if time.Now().After(expiresAt) {
		_ = r.DeleteRefreshToken(ctx, tokenHash)
		return "", domain.ErrTokenExpired
	}
	return userID, nil
}

func scanUser(row *sql.Row) (*domain.User, error) {
	var u domain.User
	var role string
	err := row.Scan(
		&u.ID, &u.Email, &u.Phone, &u.PasswordHash,
		&u.FirstName, &u.LastName, &role, &u.IsActive,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Role = domain.Role(role)
	return &u, nil
}
