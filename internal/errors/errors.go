// File: internal/errors/errors.go

package errors

import (
	"errors"
	"net/http"
)

// Domain error codes.
const (
	// General
	ErrInternalServer   = "INTERNAL_SERVER_ERROR"
	ErrBadRequest       = "BAD_REQUEST"
	ErrNotFound         = "NOT_FOUND"
	ErrConflict         = "CONFLICT"
	ErrUnprocessable    = "UNPROCESSABLE_ENTITY"
	ErrValidation       = "VALIDATION_ERROR"
	ErrMethodNotAllowed = "METHOD_NOT_ALLOWED"

	// Auth
	ErrUnauthorized      = "UNAUTHORIZED"
	ErrForbidden         = "FORBIDDEN"
	ErrTokenExpired      = "TOKEN_EXPIRED"
	ErrTokenInvalid      = "TOKEN_INVALID"
	ErrRateLimited       = "RATE_LIMITED"
	ErrCredentials       = "INVALID_CREDENTIALS"
	ErrPasswordReset     = "PASSWORD_RESET_LIMITED"
	ErrSessionExpired    = "SESSION_EXPIRED"

	// Users
	ErrUserNotFound      = "USER_NOT_FOUND"
	ErrUserEmailExists   = "USER_EMAIL_EXISTS"
	ErrUserDisabled      = "USER_DISABLED"

	// Domain-specific
	ErrInsufficientFunds = "INSUFFICIENT_FUNDS"
	ErrInvalidState      = "INVALID_STATE_TRANSITION"
)

// AppError is a domain error with a code and message.
type AppError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
	Err     error       `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError.
func New(code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// NewWithError wraps an existing error with an AppError.
func NewWithError(code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// NewValidationError creates a validation error with details.
func NewValidationError(details interface{}) *AppError {
	return &AppError{
		Code:    ErrValidation,
		Message: "Input validation failed",
		Details: details,
	}
}

// HTTPStatus maps an error code to an HTTP status code.
func HTTPStatus(code string) int {
	switch code {
	case ErrBadRequest, ErrValidation:
		return http.StatusBadRequest
	case ErrUnauthorized, ErrCredentials, ErrTokenExpired, ErrTokenInvalid, ErrSessionExpired:
		return http.StatusUnauthorized
	case ErrForbidden:
		return http.StatusForbidden
	case ErrNotFound, ErrUserNotFound:
		return http.StatusNotFound
	case ErrConflict, ErrUserEmailExists:
		return http.StatusConflict
	case ErrUnprocessable, ErrInvalidState, ErrInsufficientFunds:
		return http.StatusUnprocessableEntity
	case ErrRateLimited, ErrPasswordReset:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// IsNotFound checks if the error is a not-found error.
func IsNotFound(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == ErrNotFound || appErr.Code == ErrUserNotFound
	}
	return false
}

// IsConflict checks if the error is a conflict error.
func IsConflict(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == ErrConflict || appErr.Code == ErrUserEmailExists
	}
	return false
}

// IsValidation checks if the error is a validation error.
func IsValidation(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == ErrValidation || appErr.Code == ErrBadRequest
	}
	return false
}

// ─── API Response Types ──────────────────────────────────────────────────

// APIResponse is the standard API response wrapper.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *AppError   `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta holds pagination metadata.
type Meta struct {
	Page       int `json:"page,omitempty"`
	PerPage    int `json:"per_page,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
	TotalCount int `json:"total_count,omitempty"`
}

// SuccessResponse creates a success API response.
func SuccessResponse(data interface{}) *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    data,
	}
}

// SuccessResponseWithMeta creates a success response with pagination.
func SuccessResponseWithMeta(data interface{}, meta *Meta) *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
}

// ErrorResponse creates an error API response from an AppError.
func ErrorResponse(appErr *AppError) *APIResponse {
	return &APIResponse{
		Success: false,
		Error:   appErr,
	}
}
