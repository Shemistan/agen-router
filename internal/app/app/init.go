package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/Shemistan/agen-router/internal/api"
	"github.com/Shemistan/agen-router/internal/client/tg_bot"
	"github.com/Shemistan/agen-router/internal/client/tg_client"
	"github.com/Shemistan/agen-router/internal/config"
	"github.com/Shemistan/agen-router/internal/utils/closer"
	"github.com/Shemistan/agen-router/internal/utils/logger"
	"github.com/Shemistan/agen-router/internal/utils/recovery"
)

// Run initializes and starts the application.
func Run() error {
	defer func() {
		closer.CloseAll()
		closer.Wait()
	}()

	// Load .env for local development (ignored if missing).
	_ = godotenv.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize logger.
	_ = logger.New(logger.Config{
		Level: config.GetLogLevel(),
		JSON:  false,
	})

	a := newApp()
	cfg := a.getConfig(ctx)

	// Validate required config.
	if cfg.BotToken == "" {
		return fmt.Errorf("BOT_TOKEN is required")
	}

	// ---- Telegram bot ----
	botClient, err := tg_bot.New(cfg.BotToken)
	if err != nil {
		return fmt.Errorf("failed to create telegram bot client: %w", err)
	}

	nodeClient, err := a.getNodeClient(ctx)
	if err != nil {
		logger.Warning(ctx, "node client unavailable, Check Node will be disabled:", err)
	}

	telegramService := tg_client.New(
		botClient,
		a.getUserManager(ctx),
		nodeClient,
	)

	updates := botClient.StartPolling(ctx)

	go func() {
		defer recovery.RecoverGoroutine(ctx, "telegram-bot-handler")
		logger.Info(ctx, "starting telegram bot update handler")
		for update := range updates {
			func() {
				defer recovery.RecoverGoroutine(ctx, "telegram-bot-update")
				telegramService.HandleUpdate(ctx, update)
			}()
		}
		logger.Info(ctx, "telegram bot update handler stopped")
	}()

	// ---- HTTP server ----
	handler := api.New()
	router := handler.RegisterRoutes()

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		defer recovery.RecoverGoroutine(ctx, "http-server")
		logger.Info(ctx, "starting HTTP server on port", cfg.HTTPPort)
		serverErrors <- server.ListenAndServe()
	}()

	// ---- Graceful shutdown ----
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("server error: %w", err)
		}
	case sig := <-shutdown:
		logger.Info(ctx, "received shutdown signal:", sig)
		cancel()

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error(ctx, "failed to gracefully shutdown server:", err)
			return fmt.Errorf("failed to shutdown server: %w", err)
		}
	}

	return nil
}
