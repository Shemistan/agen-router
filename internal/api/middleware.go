package api

import (
	"context"
	"net/http"

	"github.com/Shemistan/agen-router/internal/utils/recovery"
)

// RecoveryMiddleware wraps HTTP handlers with panic recovery.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				ctx := r.Context()
				if ctx == nil {
					ctx = context.Background()
				}
				recovery.RecoverHTTPHandler(ctx, r.URL.Path)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"status":"error","message":"Internal server error"}`)) //nolint:errcheck
			}
		}()
		next.ServeHTTP(w, r)
	})
}
