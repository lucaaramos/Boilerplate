package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/lucaaramos/boilerplate/backend/internal/platform/response"
)

// Recovery catches panics in HTTP handlers, logs the stack trace,
// and returns a standardized 500 JSON error response.
func Recovery(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("panic recovered",
						slog.Any("panic", rec),
						slog.String("method", r.Method),
						slog.String("path", r.URL.Path),
						slog.String("stack", string(debug.Stack())),
					)
					response.Error(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
