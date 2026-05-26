// File: internal/cache/redis.go

package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client wraps the Redis client with circuit breaker and cache-aside pattern.
type Client struct {
	client  *redis.Client
	config  Config
	healthy bool
}

// Config holds Redis client configuration.
type Config struct {
	URL          string
	PoolSize     int
	MinIdleConns int
	MaxRetries   int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// NewClient creates a new Redis client with circuit breaker support.
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	opts, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	opts.PoolSize = cfg.PoolSize
	opts.MinIdleConns = cfg.MinIdleConns
	opts.MaxRetries = cfg.MaxRetries
	opts.DialTimeout = cfg.DialTimeout
	opts.ReadTimeout = cfg.ReadTimeout
	opts.WriteTimeout = cfg.WriteTimeout

	rdb := redis.NewClient(opts)

	// Verify connectivity
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := rdb.Ping(pingCtx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Printf("[cache] Redis connection established (pool=%d, idle=%d)", cfg.PoolSize, cfg.MinIdleConns)

	return &Client{
		client:  rdb,
		config:  cfg,
		healthy: true,
	}, nil
}

// Get retrieves a value from cache by key.
func (c *Client) Get(ctx context.Context, key string, dest interface{}) (bool, error) {
	if !c.healthy {
		return false, nil // Circuit breaker: skip cache
	}

	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return false, nil // Cache miss
	}
	if err != nil {
		c.markUnhealthy(err)
		return false, nil // Fall back to DB, log warning
	}

	if err := json.Unmarshal(val, dest); err != nil {
		return false, fmt.Errorf("failed to unmarshal cached value: %w", err)
	}

	return true, nil
}

// Set stores a value in cache with TTL.
func (c *Client) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if !c.healthy {
		return nil // Circuit breaker: skip cache
	}

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value for cache: %w", err)
	}

	if err := c.client.Set(ctx, key, data, ttl).Err(); err != nil {
		c.markUnhealthy(err)
		return nil // Non-critical, continue without cache
	}

	return nil
}

// Delete removes a key from cache.
func (c *Client) Delete(ctx context.Context, keys ...string) error {
	if !c.healthy {
		return nil
	}

	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		c.markUnhealthy(err)
		return nil
	}

	return nil
}

// Exists checks if a key exists in cache.
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	if !c.healthy {
		return false, nil
	}

	n, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		c.markUnhealthy(err)
		return false, nil
	}

	return n > 0, nil
}

// Incr increments a key and returns the new value.
func (c *Client) Incr(ctx context.Context, key string) (int64, error) {
	if !c.healthy {
		return 0, fmt.Errorf("redis is unhealthy")
	}

	return c.client.Incr(ctx, key).Result()
}

// Expire sets a TTL on a key.
func (c *Client) Expire(ctx context.Context, key string, ttl time.Duration) error {
	if !c.healthy {
		return nil
	}

	return c.client.Expire(ctx, key, ttl).Err()
}

// Ping checks Redis connectivity.
func (c *Client) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// HealthCheck returns the health status of Redis.
func (c *Client) HealthCheck(ctx context.Context) (string, int64, error) {
	start := time.Now()
	err := c.Ping(ctx)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return "down", latency, fmt.Errorf("redis unreachable: %w", err)
	}

	return "up", latency, nil
}

// Close gracefully shuts down the Redis client.
func (c *Client) Close() error {
	return c.client.Close()
}

// markUnhealthy marks the cache as unhealthy and logs a warning.
func (c *Client) markUnhealthy(err error) {
	if c.healthy {
		c.healthy = false
		log.Printf("[cache] WARNING: Redis marked as unhealthy: %v — falling back to database", err)

		// Attempt recovery after 30 seconds
		go c.recoveryLoop()
	}
}

// recoveryLoop attempts to reconnect to Redis.
func (c *Client) recoveryLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := c.client.Ping(ctx).Err()
		cancel()

		if err == nil {
			c.healthy = true
			log.Println("[cache] Redis connection restored")
			return
		}
	}
}

// RedisClient returns the underlying Redis client (for use with Fiber rate limiter storage).
func (c *Client) RedisClient() *redis.Client {
	return c.client
}

// Namespace returns a namespaced cache key.
func Namespace(prefix, key string) string {
	return fmt.Sprintf("goprod:%s:%s", prefix, key)
}
