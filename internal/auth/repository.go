package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (*User, error) {
	const q = `
		SELECT id, email, password_hash, created_at, updated_at
		FROM users
		WHERE LOWER(email) = LOWER(?)`
	return r.scanOne(ctx, q, email)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*User, error) {
	const q = `
		SELECT id, email, password_hash, created_at, updated_at
		FROM users
		WHERE id = ?`
	return r.scanOne(ctx, q, id)
}

func (r *Repository) Create(ctx context.Context, email, passwordHash string) (int64, error) {
	const q = `INSERT INTO users (email, password_hash) VALUES (?, ?)`
	res, err := r.db.ExecContext(ctx, q, email, passwordHash)
	if err != nil {
		return 0, fmt.Errorf("inserir usuário: %w", err)
	}
	return res.LastInsertId()
}

func (r *Repository) UpdatePasswordHash(ctx context.Context, id int64, hash string) error {
	const q = `
		UPDATE users
		SET password_hash = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')
		WHERE id = ?`
	res, err := r.db.ExecContext(ctx, q, hash, id)
	if err != nil {
		return fmt.Errorf("atualizar senha: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *Repository) scanOne(ctx context.Context, query string, args ...any) (*User, error) {
	var (
		u                     User
		createdAt, updatedAt  string
	)
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("consultar usuário: %w", err)
	}
	if t, err := parseTimestamp(createdAt); err == nil {
		u.CreatedAt = t
	}
	if t, err := parseTimestamp(updatedAt); err == nil {
		u.UpdatedAt = t
	}
	return &u, nil
}

func parseTimestamp(s string) (time.Time, error) {
	for _, layout := range []string{
		"2006-01-02T15:04:05.000Z",
		time.RFC3339Nano,
		time.RFC3339,
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("timestamp não reconhecido: %q", s)
}
