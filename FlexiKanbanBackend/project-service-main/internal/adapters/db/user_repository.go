package db

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// PostgresUserRepository provides read-only user lookups.
type PostgresUserRepository struct {
	conn *sql.DB
}

func NewPostgresUserRepository(conn *sql.DB) ports.UserRepository {
	return &PostgresUserRepository{conn: conn}
}

func (r *PostgresUserRepository) GetUserIDByEmail(ctx context.Context, email string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(strings.ToLower(email))
	if trimmed == "" {
		return uuid.Nil, domain.ErrInvalidInput
	}
	row := r.conn.QueryRowContext(ctx, `
        SELECT id
        FROM users
        WHERE LOWER(email) = $1
    `, trimmed)
	var id uuid.UUID
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, domain.ErrNotFound
		}
		return uuid.Nil, err
	}
	return id, nil
}
