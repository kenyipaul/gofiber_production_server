// File: internal/domain/auth/handler.go

package auth

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	apperrors "github.com/yourorg/go-prod-server/internal/errors"
	"github.com/yourorg/go-prod-server/internal/middleware"
	usersDomain "github.com/yourorg/go-prod-server/internal/domain/users"
)

// Handler handles HTTP requests for authentication.
type Handler struct {
	service *Service
}

// NewHandler creates a new auth handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register handles POST /api/v1/auth/register
func (h *Handler) Register(c fiber.Ctx) error {
	var req RegisterRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid request body"),
		))
	}

	tokens, err := h.service.Register(c.Context(), &req)
	if err != nil {
		var emailExists *usersDomain.EmailExistsError
		if errors.As(err, &emailExists) {
			return c.Status(fiber.StatusConflict).JSON(apperrors.ErrorResponse(
				apperrors.New(apperrors.ErrUserEmailExists, "Email already registered"),
			))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrInternalServer, "Registration failed"),
		))
	}

	return c.Status(fiber.StatusCreated).JSON(apperrors.SuccessResponse(tokens))
}

// Login handles POST /api/v1/auth/login
func (h *Handler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid request body"),
		))
	}

	tokens, err := h.service.Login(c.Context(), &req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrCredentials, "Invalid email or password"),
		))
	}

	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponse(tokens))
}

// Refresh handles POST /api/v1/auth/refresh
func (h *Handler) Refresh(c fiber.Ctx) error {
	var req RefreshTokenRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid request body"),
		))
	}

	tokens, err := h.service.RefreshTokens(c.Context(), &req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrTokenInvalid, "Invalid or expired refresh token"),
		))
	}

	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponse(tokens))
}

// Logout handles POST /api/v1/auth/logout
func (h *Handler) Logout(c fiber.Ctx) error {
	userID, ok := middleware.GetUserUUID(c.Context())
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrUnauthorized, "Not authenticated"),
		))
	}

	if err := h.service.Logout(c.Context(), userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrInternalServer, "Logout failed"),
		))
	}

	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponse(fiber.Map{
		"message": "Logged out successfully",
	}))
}

// Me handles GET /api/v1/auth/me
func (h *Handler) Me(c fiber.Ctx) error {
	userID, ok := middleware.GetUserUUID(c.Context())
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrUnauthorized, "Not authenticated"),
		))
	}

	_ = userID // TODO: return user profile
	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponse(fiber.Map{
		"user_id": userID.String(),
	}))
}


