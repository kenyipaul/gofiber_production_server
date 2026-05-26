// File: internal/middleware/auth.go

package middleware

import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// CtxKeyUserID is the context key for user ID.
type CtxKeyUserID struct{}

// CtxKeyRoles is the context key for user roles.
type CtxKeyRoles struct{}

// CtxKeyTokenID is the context key for the JWT token ID.
type CtxKeyTokenID struct{}

// Claims represents JWT claims with roles.
type Claims struct {
	UserID string   `json:"user_id"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

// AuthConfig holds authentication middleware configuration.
type AuthConfig struct {
	JWTSecret  string
	Issuer     string
	SkipPaths  []string
}

// NewAuthMiddleware creates JWT authentication middleware.
func NewAuthMiddleware(cfg AuthConfig) fiber.Handler {
	skipMap := make(map[string]bool, len(cfg.SkipPaths))
	for _, p := range cfg.SkipPaths {
		skipMap[p] = true
	}

	return func(c fiber.Ctx) error {
		// Skip auth for public paths
		if skipMap[c.Path()] {
			return c.Next()
		}

		// Extract token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "Missing authorization header",
				},
			})
		}

		// Expect "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "TOKEN_INVALID",
					"message": "Invalid authorization format. Expected: Bearer <token>",
				},
			})
		}

		tokenStr := parts[1]

		// Parse and validate token
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(cfg.JWTSecret), nil
		})

		if err != nil {
			if strings.Contains(err.Error(), "expired") {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"success": false,
					"error": fiber.Map{
						"code":    "TOKEN_EXPIRED",
						"message": "Access token has expired",
					},
				})
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "TOKEN_INVALID",
					"message": "Invalid or malformed token",
				},
			})
		}

		if !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "TOKEN_INVALID",
					"message": "Token is not valid",
				},
			})
		}

		// Verify issuer
		if claims.Issuer != cfg.Issuer {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "TOKEN_INVALID",
					"message": "Invalid token issuer",
				},
			})
		}

		// Store claims in context
		ctx := c.Context()
		ctx = context.WithValue(ctx, CtxKeyUserID{}, claims.UserID)
		ctx = context.WithValue(ctx, CtxKeyRoles{}, claims.Roles)
		ctx = context.WithValue(ctx, CtxKeyTokenID{}, claims.ID)
		c.SetContext(ctx)

		// Add user info to OpenTelemetry span
		span := trace.SpanFromContext(ctx)
		if span.IsRecording() {
			span.SetAttributes(
				attribute.String("user.id", claims.UserID),
				attribute.String("user.email", claims.Email),
			)
		}

		return c.Next()
	}
}

// RequireRoles creates middleware that requires specific roles for access.
func RequireRoles(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		rolesVal := c.Context().Value(CtxKeyRoles{})
		if rolesVal == nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "FORBIDDEN",
					"message": "Insufficient permissions",
				},
			})
		}

		userRoles, ok := rolesVal.([]string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "FORBIDDEN",
					"message": "Insufficient permissions",
				},
			})
		}

		roleSet := make(map[string]bool, len(userRoles))
		for _, r := range userRoles {
			roleSet[r] = true
		}

		for _, required := range roles {
			if roleSet[required] {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "FORBIDDEN",
				"message": "Insufficient permissions",
			},
		})
	}
}

// GetUserID extracts the user ID from the context.
func GetUserID(ctx context.Context) (string, bool) {
	id := ctx.Value(CtxKeyUserID{})
	if id == nil {
		return "", false
	}
	uid, ok := id.(string)
	return uid, ok
}

// GetUserUUID extracts the user ID as uuid.UUID from the context.
func GetUserUUID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := GetUserID(ctx)
	if !ok {
		return uuid.Nil, false
	}
	uid, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, false
	}
	return uid, true
}

// GetUserRoles extracts the user roles from the context.
func GetUserRoles(ctx context.Context) ([]string, bool) {
	roles := ctx.Value(CtxKeyRoles{})
	if roles == nil {
		return nil, false
	}
	r, ok := roles.([]string)
	return r, ok
}
