package user_storage

import (
	"database/sql"

	dep "github.com/Shemistan/agen-router/internal/storage"
)

type storage struct {
	db *sql.DB
}

// New creates a new UserStorage backed by the given DB connection.
func New(db *sql.DB) dep.UserStorage {
	return &storage{db: db}
}
