// File: internal/middleware/ratelimit.go

package middleware

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/redis/go-redis/v9"
)

// RateLimitConfig holds rate limit configuration for different endpoint categories.
type RateLimitConfig struct {
	AuthMax   int
	PublicMax int
	AuthedMax int
	AdminMax  int
	Storage   fiber.Storage
}

// NewRateLimiter creates a configurable rate limiter middleware.
func NewRateLimiter(cfg RateLimitConfig) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        cfg.PublicMax,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMITED",
					"message": "Too many requests. Please try again later.",
				},
			})
		},
		Storage: cfg.Storage,
	})
}

// NewAuthRateLimiter creates a strict rate limiter for auth endpoints.
func NewAuthRateLimiter(max int, storage fiber.Storage) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP() + ":auth"
		},
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "RATE_LIMITED",
					"message": "Too many authentication attempts. Please try again later.",
				},
			})
		},
		Storage: storage,
	})
}

// NewRedisStorage creates a Redis-backed fiber.Storage for the rate limiter.
func NewRedisStorage(rdb *redis.Client) fiber.Storage {
	return &redisFiberStorage{client: rdb}
}

type redisFiberStorage struct {
	client *redis.Client
}

func (s *redisFiberStorage) Get(key string) ([]byte, error) {
	data, err := s.client.Get(nil, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	return data, err
}

func (s *redisFiberStorage) GetWithContext(ctx context.Context, key string) ([]byte, error) {
	return s.Get(key)
}

func (s *redisFiberStorage) Set(key string, val []byte, exp time.Duration) error {
	return s.client.Set(nil, key, val, exp).Err()
}

func (s *redisFiberStorage) SetWithContext(ctx context.Context, key string, val []byte, exp time.Duration) error {
	return s.Set(key, val, exp)
}

func (s *redisFiberStorage) Delete(key string) error {
	return s.client.Del(nil, key).Err()
}

func (s *redisFiberStorage) DeleteWithContext(ctx context.Context, key string) error {
	return s.Delete(key)
}

func (s *redisFiberStorage) Reset() error {
	return s.client.FlushAll(nil).Err()
}

func (s *redisFiberStorage) ResetWithContext(ctx context.Context) error {
	return s.Reset()
}

func (s *redisFiberStorage) Close() error {
	return nil
}
