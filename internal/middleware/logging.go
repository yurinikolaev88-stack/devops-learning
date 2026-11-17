package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

func LoggingMiddleware(next http.Handler) http.Handler {
	// Исправлено: убрана лишняя скобка перед {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // тут происходит приведение типа 
		start := time.Now()

		next.ServeHTTP(w, r) // Вызов оригинального хэндлера (например, вашего h.List)

		slog.Info("запрос",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(start).String(),
		)
	})
}
