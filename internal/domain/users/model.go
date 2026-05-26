// File: internal/domain/users/model.go

package users

import (
	"time"

	"github.com/google/uuid"
)

// Role type for RBAC.
type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleUser    Role = "user"
	RoleGuest   Role = "guest"
)

// ValidRoles contains all valid roles.
var ValidRoles = map[Role]bool{
	RoleAdmin:   true,
	RoleManager: true,
	RoleUser:    true,
	RoleGuest:   true,
}

// User represents a user in the system.
type User struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Email        string     `json:"email" db:"email"`
	PasswordHash string     `json:"-" db:"password_hash"`
	FirstName    string     `json:"first_name" db:"first_name"`
	LastName     string     `json:"last_name" db:"last_name"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	Roles        []Role     `json:"roles" db:"-"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// HasRole checks if the user has a specific role.
func (u *User) HasRole(role Role) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole checks if the user has any of the specified roles.
func (u *User) HasAnyRole(roles ...Role) bool {
	for _, r := range u.Roles {
		for _, required := range roles {
			if r == required {
				return true
			}
		}
	}
	return false
}

// FullName returns the user's full name.
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// ─── Request/Response DTOs ───────────────────────────────────────────────

// CreateUserRequest represents the request to create a user.
type CreateUserRequest struct {
	Email     string `json:"email" validate:"required,email,max=255"`
	Password  string `json:"password" validate:"required,min=12,max=128"`
	FirstName string `json:"first_name" validate:"required,min=1,max=100"`
	LastName  string `json:"last_name" validate:"required,min=1,max=100"`
}

// UpdateUserRequest represents the request to update a user.
type UpdateUserRequest struct {
	FirstName string `json:"first_name" validate:"omitempty,min=1,max=100"`
	LastName  string `json:"last_name" validate:"omitempty,min=1,max=100"`
	Email     string `json:"email" validate:"omitempty,email,max=255"`
}

// UserResponse represents the public user data returned by the API.
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	IsActive  bool      `json:"is_active"`
	Roles     []Role    `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToResponse converts a User to a UserResponse.
func ToResponse(u *User) *UserResponse {
	return &UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		IsActive:  u.IsActive,
		Roles:     u.Roles,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// UserListRequest represents paginated user list query params.
type UserListRequest struct {
	Cursor  string `json:"cursor" query:"cursor"`
	Limit   int    `json:"limit" query:"limit" validate:"omitempty,min=1,max=100"`
	Email   string `json:"email" query:"email"`
	IsActive *bool `json:"is_active" query:"is_active"`
}

// UserListResponse is a paginated list of users.
type UserListResponse struct {
	Users      []*UserResponse `json:"users"`
	NextCursor string          `json:"next_cursor,omitempty"`
	TotalCount int             `json:"total_count"`
}
