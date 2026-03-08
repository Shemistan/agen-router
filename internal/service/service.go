package service

import (
	"context"

	"github.com/Shemistan/agen-router/internal/models"
)

// UserManager defines the business logic interface for users.
type UserManager interface {
	CreateUser(ctx context.Context, telegramID int64) (*models.User, error)
}
