// File: internal/database/postgres.go

package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

// Pool wraps pgxpool.Pool with additional capabilities.
type Pool struct {
	*pgxpool.Pool
	config PoolConfig
	logger *zerolog.Logger
}

// PoolConfig holds pool configuration.
type PoolConfig struct {
	URL             string
	MaxConns        int
	MinConns        int
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// NewPool creates a new database connection pool.
func NewPool(ctx context.Context, cfg PoolConfig, logger *zerolog.Logger) (*Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	poolCfg.MaxConns = int32(cfg.MaxConns)
	poolCfg.MinConns = int32(cfg.MinConns)
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolCfg.MaxConnLifetimeJitter = 30 * time.Second

	poolCfg.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Verify connectivity
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info().
		Int32("max_conns", poolCfg.MaxConns).
		Int32("min_conns", poolCfg.MinConns).
		Msg("database connection pool established")

	return &Pool{
		Pool:   pool,
		config: cfg,
		logger: logger,
	}, nil
}

// PingContext checks database connectivity with a timeout.
func (p *Pool) PingContext(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return p.Pool.Ping(pingCtx)
}

// HealthCheck returns the health status of the database.
func (p *Pool) HealthCheck(ctx context.Context) (string, int64, error) {
	start := time.Now()
	err := p.PingContext(ctx)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return "down", latency, fmt.Errorf("database unreachable: %w", err)
	}

	return "up", latency, nil
}

// Stats returns pool statistics.
func (p *Pool) Stats() *pgxpool.Stat {
	return p.Pool.Stat()
}

// Close gracefully shuts down the pool.
func (p *Pool) Close() {
	p.Pool.Close()
	p.logger.Info().Msg("database connection pool closed")
}
