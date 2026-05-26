// File: internal/domain/users/helpers.go

package users

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
)

// generateRandomBytes generates cryptographically secure random bytes.
func generateRandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return b, nil
}

// base64Encode encodes bytes to base64 string.
func base64Encode(data []byte) string {
	return base64.RawStdEncoding.EncodeToString(data)
}

// base64Decode decodes a base64 string.
func base64Decode(s string) ([]byte, error) {
	return base64.RawStdEncoding.DecodeString(s)
}

// constantTimeCompare compares two byte slices in constant time.
func constantTimeCompare(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}

// ─── Domain Errors ───────────────────────────────────────────────────────

// EmailExistsError is returned when an email already exists.
type EmailExistsError struct {
	Email string
}

func (e *EmailExistsError) Error() string {
	return fmt.Sprintf("user with email %s already exists", e.Email)
}

// NewEmailExistsError creates a new EmailExistsError.
func NewEmailExistsError(email string) *EmailExistsError {
	return &EmailExistsError{Email: email}
}

// UserNotFoundError is returned when a user is not found.
type UserNotFoundError struct {
	ID string
}

func (e *UserNotFoundError) Error() string {
	return fmt.Sprintf("user not found: %s", e.ID)
}
