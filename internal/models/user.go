package models

import "time"

// User represents a user stored in the database.
type User struct {
	ID         int64     `json:"id"`
	TelegramID int64     `json:"telegram_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateUserRequest is the DTO for creating a new user.
type CreateUserRequest struct {
	TelegramID int64 `json:"telegram_id"`
}
