package user_storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"

	"github.com/Shemistan/agen-router/internal/models"
	"github.com/Shemistan/agen-router/internal/storage/constant"
)

// CreateUser inserts a new user row and returns the created user.
func (s *storage) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	query := psql.Insert(constant.UsersTable).
		Columns("telegram_id").
		Values(req.TelegramID).
		Suffix("ON CONFLICT (telegram_id) DO NOTHING RETURNING id, telegram_id, created_at")

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("CreateUser build query: %w", err)
	}

	var user models.User
	err = s.db.QueryRowContext(ctx, sqlStr, args...).Scan(
		&user.ID,
		&user.TelegramID,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		// User already exists — idempotent, not an error.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("CreateUser exec: %w", err)
	}

	return &user, nil
}
