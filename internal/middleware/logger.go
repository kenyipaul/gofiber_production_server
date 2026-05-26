// File: internal/middleware/logger.go

package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/rs/zerolog"
)

// NewLoggerMiddleware creates a request logging middleware.
func NewLoggerMiddleware(logger *zerolog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		reqID := requestid.FromContext(c)

		// Add request ID to response header
		c.Set("X-Request-ID", reqID)

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start)
		status := c.Response().StatusCode()

		// Build log entry
		logEntry := logger.Info()
		if err != nil || status >= 500 {
			logEntry = logger.Error()
		} else if status >= 400 {
			logEntry = logger.Warn()
		}

		logEntry.
			Str("request_id", reqID).
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status_code", status).
			Dur("duration_ms", duration).
			Int("body_size", len(c.Response().Body())).
			Str("ip", c.IP()).
			Str("user_agent", c.Get("User-Agent")).
			Msg("request completed")

		return err
	}
}

// LogLevelFromStatus returns a zerolog level based on HTTP status code.
func LogLevelFromStatus(status int) zerolog.Level {
	switch {
	case status >= 500:
		return zerolog.ErrorLevel
	case status >= 400:
		return zerolog.WarnLevel
	default:
		return zerolog.InfoLevel
	}
}

// ResponseSize returns the response body size as a string.
func ResponseSize(c fiber.Ctx) string {
	return strconv.Itoa(len(c.Response().Body()))
}
