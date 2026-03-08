package recovery

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/Shemistan/agen-router/internal/utils/logger"
)

// RecoverGoroutine recovers from panic in a goroutine and logs it.
func RecoverGoroutine(ctx context.Context, goroutineName string) {
	if r := recover(); r != nil {
		stack := debug.Stack()
		logger.Error(ctx, fmt.Sprintf("PANIC RECOVERED in goroutine [%s]: %v\nStack trace:\n%s",
			goroutineName, r, string(stack)))
	}
}

// RecoverHTTPHandler recovers from panic in an HTTP handler.
func RecoverHTTPHandler(ctx context.Context, handlerName string) {
	if r := recover(); r != nil {
		stack := debug.Stack()
		logger.Error(ctx, fmt.Sprintf("PANIC RECOVERED in HTTP handler [%s]: %v\nStack trace:\n%s",
			handlerName, r, string(stack)))
	}
}
