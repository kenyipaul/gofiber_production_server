// File: internal/middleware/security.go

package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

// SecurityConfig holds security header configuration.
type SecurityConfig struct {
	CSPDirectives string
	HSTSMaxAge    int
}

// NewSecurityHeaders creates middleware that sets security headers.
func NewSecurityHeaders(cfg SecurityConfig) fiber.Handler {
	hsts := fmt.Sprintf("max-age=%d; includeSubDomains; preload", cfg.HSTSMaxAge)

	return func(c fiber.Ctx) error {
		c.Set("Content-Security-Policy", cfg.CSPDirectives)
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Strict-Transport-Security", hsts)
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		return c.Next()
	}
}
