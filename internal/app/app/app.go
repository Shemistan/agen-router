package app

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Shemistan/agen-router/internal/client/node_client"
	"github.com/Shemistan/agen-router/internal/config"
	"github.com/Shemistan/agen-router/internal/service"
	"github.com/Shemistan/agen-router/internal/storage"
	"github.com/Shemistan/agen-router/internal/utils/closer"
)

type application struct {
	db     *sql.DB
	config *config.Config

	// storages
	userStorage storage.UserStorage

	// services
	userManager service.UserManager

	// clients
	nodeClient *node_client.Client
}

func newApp() *application {
	return &application{}
}

func (a *application) getConfig(_ context.Context) *config.Config {
	if a.config == nil {
		cfg, err := config.Load()
		if err != nil {
			panic(fmt.Errorf("failed to load config: %w", err))
		}
		a.config = cfg
	}
	return a.config
}

func (a *application) getDB(ctx context.Context) *sql.DB {
	if a.db == nil {
		dsn := config.BuildDSN(a.getConfig(ctx))
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			panic(fmt.Errorf("failed to open database: %w", err))
		}

		if err := db.Ping(); err != nil {
			panic(fmt.Errorf("failed to ping database: %w", err))
		}

		a.db = db
		closer.Add(db.Close)
	}
	return a.db
}
