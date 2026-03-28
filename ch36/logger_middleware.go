package main

import (
	"context"
	"net/http"
	"time"
)

// LoggerMiddleware adds request context to every log entry.
func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = "generated-uuid"
		}
		// Inject trace_id into logger
		logger := slogDefaultWith("trace_id", traceID, "method", r.Method, "path", r.URL.Path)
		ctx := context.WithValue(r.Context(), loggerKey, logger)

		logger.Info("request started")
		start := time.Now()
		next.ServeHTTP(w, r.WithContext(ctx))
		logger.Info("request completed",
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

var loggerKey = struct{}{}

func slogDefaultWith(args ...any) *structuredLogger {
	return &structuredLogger{args: args}
}

type structuredLogger struct {
	args []any
}

func (l *structuredLogger) Info(msg string, args ...any) {
	// In production, use slog.Default().With(l.args...).Info(msg, args...)
}
