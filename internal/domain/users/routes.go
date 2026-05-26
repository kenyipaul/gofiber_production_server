// File: internal/domain/users/routes.go

package users

import (
	"github.com/gofiber/fiber/v3"
	"github.com/yourorg/go-prod-server/internal/middleware"
)

// RegisterRoutes registers user-related routes.
func RegisterRoutes(app *fiber.App, handler *Handler, authMiddleware fiber.Handler) {
	// Public routes
	// (none for users; registration is in auth module)

	// Authenticated routes
	users := app.Group("/api/v1/users", authMiddleware)
	users.Get("/", handler.List)
	users.Get("/:id", handler.GetByID)
	users.Put("/:id", handler.Update)
	users.Delete("/:id", handler.Delete)

	// Admin-only routes
	admin := app.Group("/api/v1/admin/users", authMiddleware, middleware.RequireRoles("admin"))
	admin.Get("/", handler.List)
	admin.Get("/:id", handler.GetByID)
	admin.Put("/:id", handler.Update)
	admin.Delete("/:id", handler.Delete)
}
