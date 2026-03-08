package app

import (
	"context"

	"github.com/Shemistan/agen-router/internal/storage"
	"github.com/Shemistan/agen-router/internal/storage/user_storage"
)

func (a *application) getUserStorage(ctx context.Context) storage.UserStorage {
	if a.userStorage == nil {
		a.userStorage = user_storage.New(a.getDB(ctx))
	}
	return a.userStorage
}
