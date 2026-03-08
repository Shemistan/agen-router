package storage

import (
	"context"

	"github.com/Shemistan/agen-router/internal/models"
)

// UserStorage defines the repository interface for users.
type UserStorage interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error)
}
