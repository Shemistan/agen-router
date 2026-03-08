package app

import (
	"context"

	"github.com/Shemistan/agen-router/internal/service"
	"github.com/Shemistan/agen-router/internal/service/user_manager"
)

func (a *application) getUserManager(ctx context.Context) service.UserManager {
	if a.userManager == nil {
		a.userManager = user_manager.New(a.getUserStorage(ctx))
	}
	return a.userManager
}
