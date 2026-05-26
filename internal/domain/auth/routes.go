// File: internal/domain/auth/routes.go

package auth

import (
	"github.com/gofiber/fiber/v3"
)

// RegisterRoutes registers authentication routes.
func RegisterRoutes(app *fiber.App, handler *Handler, authMiddleware fiber.Handler) {
	// Public auth routes
	auth := app.Group("/api/v1/auth")
	auth.Post("/register", handler.Register)
	auth.Post("/login", handler.Login)
	auth.Post("/refresh", handler.Refresh)

	// Protected auth routes
	authProtected := app.Group("/api/v1/auth", authMiddleware)
	authProtected.Post("/logout", handler.Logout)
	authProtected.Get("/me", handler.Me)
}
