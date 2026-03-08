package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// Config represents the application configuration.
type Config struct {
	ServiceEnv string `toml:"service_env"`
	HTTPPort   int    `toml:"http_port"`
	BotToken   string `toml:"bot_token"`
	Database   DatabaseConfig
	Node       NodeConfig
}

// DatabaseConfig represents database configuration.
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Name     string
	SSLMode  string
	Password string
}

// NodeConfig represents the second service (node) connection config.
type NodeConfig struct {
	URL      string // e.g. https://node:8443
	CertFile string
	KeyFile  string
	CAFile   string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	var cfg Config

	cfg.Database.Host = os.Getenv("DB_HOST")
	cfg.Database.User = os.Getenv("DB_USER")
	cfg.Database.Name = os.Getenv("DB_NAME")
	cfg.Database.Password = os.Getenv("DB_PASSWORD")
	cfg.Database.SSLMode = os.Getenv("DB_SSLMODE")

	if v := os.Getenv("DB_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.Database.Port) // nolint:errcheck
	}

	if v := os.Getenv("SERVICE_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.HTTPPort) // nolint:errcheck
	}

	cfg.ServiceEnv = os.Getenv("SERVICE_ENV")
	cfg.BotToken = os.Getenv("BOT_TOKEN")

	cfg.Node.URL = os.Getenv("NODE_URL")
	cfg.Node.CertFile = os.Getenv("NODE_CLIENT_CERT_FILE")
	cfg.Node.KeyFile = os.Getenv("NODE_CLIENT_KEY_FILE")
	cfg.Node.CAFile = os.Getenv("NODE_CA_FILE")

	// Defaults
	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = "disable"
	}
	if cfg.HTTPPort == 0 {
		cfg.HTTPPort = 8080
	}

	return &cfg, nil
}

// BuildDSN constructs a PostgreSQL DSN string.
func BuildDSN(cfg *Config) string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)
}

// GetLogLevel returns the slog level from the LOG_LEVEL env variable.
func GetLogLevel() slog.Level {
	switch strings.ToLower(os.Getenv("LOG_LEVEL")) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
