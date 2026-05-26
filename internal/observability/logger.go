// File: internal/observability/logger.go

package observability

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
)

// CtxKey is the context key for the logger.
type CtxKey struct{}

// Logger wraps zerolog.Logger for structured logging.
type Logger struct {
	zerolog.Logger
}

// NewLogger creates a new structured logger.
func NewLogger(level string, service string) *Logger {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.DebugLevel
	}

	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	zerolog.TimeFieldFormat = time.RFC3339Nano

	var output io.Writer = os.Stdout

	// Pretty-print in development
	if level == "debug" {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	logger := zerolog.New(output).
		Level(lvl).
		With().
		Timestamp().
		Str("service", service).
		Logger()

	return &Logger{Logger: logger}
}

// WithRequestID returns a logger with request ID field set.
func (l *Logger) WithRequestID(requestID string) *Logger {
	nl := l.With().Str("request_id", requestID).Logger()
	return &Logger{Logger: nl}
}

// WithUserID returns a logger with user ID field set.
func (l *Logger) WithUserID(userID string) *Logger {
	nl := l.With().Str("user_id", userID).Logger()
	return &Logger{Logger: nl}
}

// FromContext retrieves the logger from the context, or returns the fallback.
func FromContext(ctx context.Context, fallback *Logger) *Logger {
	if l, ok := ctx.Value(CtxKey{}).(*Logger); ok && l != nil {
		return l
	}
	return fallback
}

// ToContext stores the logger in the context.
func ToContext(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, CtxKey{}, logger)
}

// LogFunc returns a logger function for Fiber's logger middleware.
func (l *Logger) LogFunc() zerolog.Logger {
	return l.Logger
}
