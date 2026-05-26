// File: internal/domain/users/handler.go

package users

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	apperrors "github.com/yourorg/go-prod-server/internal/errors"
)

// Handler handles HTTP requests for user operations.
type Handler struct {
	service *Service
}

// NewHandler creates a new user handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Create handles POST /api/v1/users
func (h *Handler) Create(c fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid request body"),
		))
	}

	user, err := h.service.Create(c.Context(), &req)
	if err != nil {
		var emailExists *EmailExistsError
		if errors.As(err, &emailExists) {
			return c.Status(fiber.StatusConflict).JSON(apperrors.ErrorResponse(
				apperrors.New(apperrors.ErrUserEmailExists, err.Error()),
			))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrInternalServer, "Failed to create user"),
		))
	}

	return c.Status(fiber.StatusCreated).JSON(apperrors.SuccessResponse(user))
}

// GetByID handles GET /api/v1/users/:id
func (h *Handler) GetByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid user ID format"),
		))
	}

	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if apperrors.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(apperrors.ErrorResponse(
				apperrors.New(apperrors.ErrUserNotFound, err.Error()),
			))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrInternalServer, "Failed to get user"),
		))
	}

	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponse(user))
}

// List handles GET /api/v1/users
func (h *Handler) List(c fiber.Ctx) error {
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	req := &UserListRequest{
		Cursor: c.Query("cursor"),
		Limit:  limit,
		Email:  c.Query("email"),
	}

	// Parse is_active query param
	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		isActive := isActiveStr == "true"
		req.IsActive = &isActive
	}

	result, err := h.service.List(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrInternalServer, "Failed to list users"),
		))
	}

	meta := &apperrors.Meta{
		Page:       1,
		PerPage:    req.Limit,
		TotalCount: result.TotalCount,
	}

	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponseWithMeta(result.Users, meta))
}

// Update handles PUT /api/v1/users/:id
func (h *Handler) Update(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid user ID format"),
		))
	}

	var req UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid request body"),
		))
	}

	user, err := h.service.Update(c.Context(), id, &req)
	if err != nil {
		var emailExists *EmailExistsError
		if errors.As(err, &emailExists) {
			return c.Status(fiber.StatusConflict).JSON(apperrors.ErrorResponse(
				apperrors.New(apperrors.ErrUserEmailExists, err.Error()),
			))
		}
		if apperrors.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(apperrors.ErrorResponse(
				apperrors.New(apperrors.ErrUserNotFound, err.Error()),
			))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrInternalServer, "Failed to update user"),
		))
	}

	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponse(user))
}

// Delete handles DELETE /api/v1/users/:id
func (h *Handler) Delete(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrBadRequest, "Invalid user ID format"),
		))
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		if apperrors.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(apperrors.ErrorResponse(
				apperrors.New(apperrors.ErrUserNotFound, err.Error()),
			))
		}
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrorResponse(
			apperrors.New(apperrors.ErrInternalServer, "Failed to delete user"),
		))
	}

	return c.Status(fiber.StatusOK).JSON(apperrors.SuccessResponse(fiber.Map{
		"message": "User deleted successfully",
	}))
}


