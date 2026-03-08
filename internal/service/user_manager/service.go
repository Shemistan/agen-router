package user_manager

import (
	dep "github.com/Shemistan/agen-router/internal/service"
	"github.com/Shemistan/agen-router/internal/storage"
)

type service struct {
	storage storage.UserStorage
}

// New creates a new UserManager service.
func New(storage storage.UserStorage) dep.UserManager {
	return &service{storage: storage}
}
