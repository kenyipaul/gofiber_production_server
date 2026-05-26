// File: internal/middleware/recover.go

package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

// RecoverConfig holds configuration for the recover middleware.
type RecoverConfig struct {
	EnableStackTrace bool
}

// NewRecover creates a panic recovery middleware that logs stack traces.
func NewRecover(cfg RecoverConfig) fiber.Handler {
	return recover.New(recover.Config{
		EnableStackTrace: cfg.EnableStackTrace,
	})
}
