package logger

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"
)

var globalLogger *serviceLogger

type ctxKeyFields struct{}
type ctxKeyTags struct{}

type serviceLogger struct {
	slog *slog.Logger
}

// Config is the logger configuration.
type Config struct {
	Level slog.Leveler
	JSON  bool
}

// New initializes the global logger.
func New(cfg Config) error {
	if cfg.Level == nil {
		cfg.Level = slog.LevelInfo
	}

	var handler slog.Handler
	if cfg.JSON {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.Level})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.Level})
	}

	globalLogger = &serviceLogger{slog: slog.New(handler)}
	return nil
}

func Fields(ctx context.Context) map[string]interface{} {
	if ctx == nil {
		return map[string]interface{}{}
	}
	if v := ctx.Value(ctxKeyFields{}); v != nil {
		if m, ok := v.(map[string]interface{}); ok {
			return m
		}
	}
	return map[string]interface{}{}
}

func Tags(ctx context.Context) map[string]string {
	if ctx == nil {
		return map[string]string{}
	}
	if v := ctx.Value(ctxKeyTags{}); v != nil {
		if m, ok := v.(map[string]string); ok {
			return m
		}
	}
	return map[string]string{}
}

func WithField(ctx context.Context, k string, v interface{}) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	fields := Fields(ctx)
	newFields := make(map[string]interface{}, len(fields)+1)
	for fk, fv := range fields {
		newFields[fk] = fv
	}
	newFields[k] = v
	return context.WithValue(ctx, ctxKeyFields{}, newFields)
}

func WithError(ctx context.Context, err error) context.Context {
	if err == nil {
		return ctx
	}
	return WithField(ctx, "error", err.Error())
}

func logWithLevel(ctx context.Context, level slog.Level, args ...interface{}) {
	if globalLogger == nil {
		log.Println("logger is not initialized")
		return
	}

	msg := fmt.Sprint(args...)

	var attrs []slog.Attr
	for k, v := range Fields(ctx) {
		attrs = append(attrs, slog.Any(k, v))
	}
	for k, v := range Tags(ctx) {
		attrs = append(attrs, slog.String(k, v))
	}

	globalLogger.slog.LogAttrs(ctx, level, msg, attrs...)
}

func Debug(ctx context.Context, args ...interface{}) { logWithLevel(ctx, slog.LevelDebug, args...) }
func Info(ctx context.Context, args ...interface{})  { logWithLevel(ctx, slog.LevelInfo, args...) }
func Warning(ctx context.Context, args ...interface{}) {
	logWithLevel(ctx, slog.LevelWarn, args...)
}
func Error(ctx context.Context, args ...interface{}) { logWithLevel(ctx, slog.LevelError, args...) }

func Flush(_ time.Duration) bool { return true }
