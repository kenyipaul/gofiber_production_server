// File: internal/domain/users/service.go

package users

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/argon2"
)

// Repository defines the interface for user data access.
type Repository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	List(ctx context.Context, cursor string, limit int, email string, isActive *bool) ([]*User, int, string, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uuid.UUID) error
	EmailExists(ctx context.Context, email string, excludeID *uuid.UUID) (bool, error)
	GetRoles(ctx context.Context, userID uuid.UUID) ([]Role, error)
	SetRoles(ctx context.Context, userID uuid.UUID, roles []Role) error
}

// Cache defines the caching interface for user data.
type Cache interface {
	Get(ctx context.Context, key string, dest interface{}) (bool, error)
	Set(ctx context.Context, key string, value interface{}, ttl int) error
	Delete(ctx context.Context, keys ...string) error
}

// Service handles user business logic.
type Service struct {
	repo   Repository
	cache  Cache
	logger *zerolog.Logger
}

// NewService creates a new user service.
func NewService(repo Repository, cache Cache, logger *zerolog.Logger) *Service {
	return &Service{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

// Create registers a new user.
func (s *Service) Create(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	// Check if email already exists
	exists, err := s.repo.EmailExists(ctx, req.Email, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, NewEmailExistsError(req.Email)
	}

	// Hash password
	passwordHash, err := hashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &User{
		Email:        req.Email,
		PasswordHash: passwordHash,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Invalidate cache
	_ = s.cache.Delete(ctx, cacheKey(user.ID.String()))

	s.logger.Info().Str("user_id", user.ID.String()).Msg("user created")
	return ToResponse(user), nil
}

// GetByID retrieves a user by ID with caching.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*UserResponse, error) {
	// Try cache first
	cacheKey := cacheKey(id.String())
	var cached UserResponse
	found, err := s.cache.Get(ctx, cacheKey, &cached)
	if err == nil && found {
		return &cached, nil
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	resp := ToResponse(user)

	// Populate cache (TTL: 1 hour for stable data)
	if err := s.cache.Set(ctx, cacheKey, resp, 3600); err != nil {
		s.logger.Warn().Err(err).Str("user_id", id.String()).Msg("failed to cache user")
	}

	return resp, nil
}

// GetByEmail retrieves a user by email.
func (s *Service) GetByEmail(ctx context.Context, email string) (*User, error) {
	return s.repo.GetByEmail(ctx, email)
}

// List returns a paginated list of users.
func (s *Service) List(ctx context.Context, req *UserListRequest) (*UserListResponse, error) {
	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 20
	}

	users, totalCount, nextCursor, err := s.repo.List(ctx, req.Cursor, req.Limit, req.Email, req.IsActive)
	if err != nil {
		return nil, err
	}

	responses := make([]*UserResponse, len(users))
	for i, u := range users {
		responses[i] = ToResponse(u)
	}

	return &UserListResponse{
		Users:      responses,
		NextCursor: nextCursor,
		TotalCount: totalCount,
	}, nil
}

// Update modifies an existing user.
func (s *Service) Update(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Email != "" && req.Email != user.Email {
		exists, err := s.repo.EmailExists(ctx, req.Email, &id)
		if err != nil {
			return nil, fmt.Errorf("failed to check email: %w", err)
		}
		if exists {
			return nil, NewEmailExistsError(req.Email)
		}
		user.Email = req.Email
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	// Invalidate cache
	_ = s.cache.Delete(ctx, cacheKey(id.String()))

	s.logger.Info().Str("user_id", id.String()).Msg("user updated")
	return ToResponse(user), nil
}

// Delete soft-deletes a user.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	// Invalidate cache
	_ = s.cache.Delete(ctx, cacheKey(id.String()))

	s.logger.Info().Str("user_id", id.String()).Msg("user deleted")
	return nil
}

// ─── Password Hashing ────────────────────────────────────────────────────

const (
	argonTime    = 1
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

// hashPassword hashes a password using Argon2id.
func hashPassword(password string) (string, error) {
	salt, err := generateRandomBytes(saltLen)
	if err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	// Format: $argon2id$v=19$m=65536,t=1,p=4$<base64_salt>$<base64_hash>
	b64Salt := base64Encode(salt)
	b64Hash := base64Encode(hash)

	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads, b64Salt, b64Hash), nil
}

// VerifyPassword compares a password against an Argon2id hash.
func VerifyPassword(password, encodedHash string) (bool, error) {
	// Parse the hash format: $argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>
	// Split by "$" yields: ["", "argon2id", "v=19", "m=...,t=...,p=...", "<salt>", "<hash>"]
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, fmt.Errorf("invalid hash format (got %d parts)", len(parts))
	}

	if parts[1] != "argon2id" {
		return false, fmt.Errorf("unsupported algorithm: %s", parts[1])
	}

	// Parse version, memory, time, threads from v=19$m=65536,t=1,p=4
	var versionStr string
	var memory, timeVal, threads int
	if _, err := fmt.Sscanf(parts[2], "v=%s", &versionStr); err != nil {
		return false, fmt.Errorf("invalid version: %w", err)
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &timeVal, &threads); err != nil {
		return false, fmt.Errorf("invalid parameters: %w", err)
	}

	b64Salt := parts[4]
	b64Hash := parts[5]

	salt, err := base64Decode(b64Salt)
	if err != nil {
		return false, fmt.Errorf("failed to decode salt: %w", err)
	}

	expectedHash, err := base64Decode(b64Hash)
	if err != nil {
		return false, fmt.Errorf("failed to decode hash: %w", err)
	}

	computedHash := argon2.IDKey([]byte(password), salt, uint32(timeVal), uint32(memory), uint8(threads), uint32(len(expectedHash)))

	return constantTimeCompare(computedHash, expectedHash), nil
}

// ─── Helper Functions ────────────────────────────────────────────────────

func cacheKey(id string) string {
	return "users:" + id
}
