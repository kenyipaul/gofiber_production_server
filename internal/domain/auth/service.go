// File: internal/domain/auth/service.go

package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	usersService "github.com/yourorg/go-prod-server/internal/domain/users"
)

// Service handles authentication business logic.
type Service struct {
	pool        *pgxpool.Pool
	userSvc     *usersService.Service
	jwtSecret   string
	accessTTL   time.Duration
	refreshTTL  time.Duration
	issuer      string
	logger      *zerolog.Logger
}

// NewService creates a new authentication service.
func NewService(
	pool *pgxpool.Pool,
	userSvc *usersService.Service,
	jwtSecret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	issuer string,
	logger *zerolog.Logger,
) *Service {
	return &Service{
		pool:       pool,
		userSvc:    userSvc,
		jwtSecret:  jwtSecret,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		issuer:     issuer,
		logger:     logger,
	}
}

// Register creates a new user account and returns tokens.
func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*TokenResponse, error) {
	createReq := &usersService.CreateUserRequest{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	user, err := s.userSvc.Create(ctx, createReq)
	if err != nil {
		return nil, err
	}

	// Generate tokens for the new user
	tokens, err := s.generateTokens(ctx, user.ID, user.Email, rolesToStrings(user.Roles))
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	s.logger.Info().Str("user_id", user.ID.String()).Msg("user registered successfully")
	return tokens, nil
}

// Login authenticates a user and returns tokens.
func (s *Service) Login(ctx context.Context, req *LoginRequest) (*TokenResponse, error) {
	user, err := s.userSvc.GetByEmail(ctx, req.Email)
	if err != nil {
		s.logger.Warn().Str("email", req.Email).Msg("login failed: user not found")
		return nil, fmt.Errorf("invalid email or password")
	}

	if !user.IsActive {
		s.logger.Warn().Str("user_id", user.ID.String()).Msg("login failed: user disabled")
		return nil, fmt.Errorf("account is disabled")
	}

	// Verify password
	valid, err := usersService.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !valid {
		s.logger.Warn().Str("user_id", user.ID.String()).Msg("login failed: invalid password")
		return nil, fmt.Errorf("invalid email or password")
	}

	tokens, err := s.generateTokens(ctx, user.ID, user.Email, rolesToStrings(user.Roles))
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	s.logger.Info().Str("user_id", user.ID.String()).Msg("user logged in successfully")
	return tokens, nil
}

// RefreshTokens generates new access and refresh tokens.
func (s *Service) RefreshTokens(ctx context.Context, req *RefreshTokenRequest) (*TokenResponse, error) {
	// Hash the incoming refresh token to look it up
	tokenHash := hashToken(req.RefreshToken)

	// Find the refresh token in the database
	var storedToken RefreshToken
	err := s.pool.QueryRow(ctx,
		`SELECT id, user_id, token_hash, expires_at, created_at, revoked_at
		 FROM refresh_tokens
		 WHERE token_hash = $1 AND revoked_at IS NULL`,
		tokenHash,
	).Scan(
		&storedToken.ID,
		&storedToken.UserID,
		&storedToken.TokenHash,
		&storedToken.ExpiresAt,
		&storedToken.CreatedAt,
		&storedToken.RevokedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired refresh token")
	}

	// Check expiration
	if time.Now().UTC().After(storedToken.ExpiresAt) {
		return nil, fmt.Errorf("refresh token has expired")
	}

	// Get user to verify they still exist and are active
	user, err := s.userSvc.GetByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Revoke old refresh token
	_, err = s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1 WHERE id = $2`,
		time.Now().UTC(), storedToken.ID,
	)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to revoke old refresh token")
	}

	// Generate new tokens
	tokens, err := s.generateTokens(ctx, user.ID, user.Email, rolesToStrings(user.Roles))
	if err != nil {
		return nil, fmt.Errorf("failed to generate tokens: %w", err)
	}

	s.logger.Info().Str("user_id", user.ID.String()).Msg("tokens refreshed")
	return tokens, nil
}

// Logout revokes all refresh tokens for a user.
func (s *Service) Logout(ctx context.Context, userID uuid.UUID) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1 WHERE user_id = $2 AND revoked_at IS NULL`,
		time.Now().UTC(), userID,
	)
	if err != nil {
		return fmt.Errorf("failed to revoke refresh tokens: %w", err)
	}

	s.logger.Info().Str("user_id", userID.String()).Msg("user logged out (all tokens revoked)")
	return nil
}

// generateTokens creates access and refresh tokens for a user.
func (s *Service) generateTokens(ctx context.Context, userID uuid.UUID, email string, roles []string) (*TokenResponse, error) {
	// Generate unique token ID
	tokenID := uuid.New().String()

	// Create access token
	now := time.Now().UTC()
	accessClaims := jwt.MapClaims{
		"user_id": userID.String(),
		"email":   email,
		"roles":   roles,
		"iat":     now.Unix(),
		"exp":     now.Add(s.accessTTL).Unix(),
		"iss":     s.issuer,
		"jti":     tokenID,
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenStr, err := accessToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	// Generate refresh token
	refreshTokenRaw, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}
	refreshTokenStr := refreshTokenRaw.String()

	// Hash and store refresh token
	tokenHash := hashToken(refreshTokenStr)
	_, err = s.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		uuid.New(), userID, tokenHash, now.Add(s.refreshTTL), now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &TokenResponse{
		AccessToken:  accessTokenStr,
		ExpiresIn:    int(s.accessTTL.Seconds()),
		TokenType:    "Bearer",
		RefreshToken: refreshTokenStr,
	}, nil
}

// rolesToStrings converts Role slice to string slice.
func rolesToStrings(roles []usersService.Role) []string {
	strs := make([]string, len(roles))
	for i, r := range roles {
		strs[i] = string(r)
	}
	return strs
}

// hashToken creates a SHA-256 hash of a token for secure storage.
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// validateRefreshToken compares a raw token against its hash in constant time.
func validateRefreshToken(rawToken, storedHash string) bool {
	computedHash := hashToken(rawToken)
	return subtle.ConstantTimeCompare([]byte(computedHash), []byte(storedHash)) == 1
}
