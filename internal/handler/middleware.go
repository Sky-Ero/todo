package handler

import (
	"log/slog"
	"net/http"
	"time"

	"todo-service/internal/logger"

	"github.com/google/uuid"
)

// responseWriter — обертка, чтобы перехватить HTTP статус-код ответа
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func generateRequestID() string {
	return uuid.New().String()
}

func LoggingMiddleware(globalLog *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			reqID := r.Header.Get("X-Request-ID")
			if reqID == "" {
				reqID = generateRequestID()
			}

			w.Header().Set("X-Request-ID", reqID)

			reqLogger := globalLog.With(
				slog.String("req_id", reqID),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
			)

			ctx := logger.WithLogger(r.Context(), reqLogger)

			wrappedWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(wrappedWriter, r.WithContext(ctx))

			reqLogger.InfoContext(ctx, "request completed",
				slog.Int("status", wrappedWriter.statusCode),
				slog.Duration("duration", time.Since(start)),
			)
		})
	}
}
