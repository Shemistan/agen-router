package user_manager

import (
	"context"
	"fmt"

	"github.com/Shemistan/agen-router/internal/models"
)

// CreateUser saves a new user by telegram_id and returns the persisted entity.
func (s *service) CreateUser(ctx context.Context, telegramID int64) (*models.User, error) {
	user, err := s.storage.CreateUser(ctx, models.CreateUserRequest{
		TelegramID: telegramID,
	})
	if err != nil {
		return nil, fmt.Errorf("CreateUser: %w", err)
	}

	return user, nil
}
