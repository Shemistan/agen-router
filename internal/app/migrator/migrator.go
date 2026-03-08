package migrator

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	goose "github.com/pressly/goose/v3"

	"github.com/Shemistan/agen-router/internal/config"
)

// Run initializes and runs the database migrator.
func Run() error {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	logger := log.New(os.Stdout, "[migrator] ", log.LstdFlags|log.Lshortfile)

	dsn := config.BuildDSN(cfg)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close() // nolint:errcheck

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}
	logger.Println("connected to database")

	migrationDir := "migration"
	goose.SetLogger(logger)
	goose.SetDialect("postgres") // nolint:errcheck

	logger.Printf("applying migrations from %s", migrationDir)
	if err := goose.Up(db, migrationDir); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	logger.Println("all migrations completed successfully")
	return nil
}
