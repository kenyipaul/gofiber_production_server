// File: cmd/api/main.go

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"github.com/rs/zerolog"

	"github.com/yourorg/go-prod-server/internal/cache"
	"github.com/yourorg/go-prod-server/internal/config"
	"github.com/yourorg/go-prod-server/internal/database"
	"github.com/yourorg/go-prod-server/internal/domain/auth"
	"github.com/yourorg/go-prod-server/internal/domain/users"
	"github.com/yourorg/go-prod-server/internal/middleware"
	"github.com/yourorg/go-prod-server/internal/observability"
	"github.com/yourorg/go-prod-server/internal/queue"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger := observability.NewLogger(cfg.App.LogLvl, cfg.App.Name)
	logger.Info().Str("env", cfg.App.Env).Msg("starting application")

	// Initialize metrics
	metrics := observability.NewMetrics()

	// Initialize tracer
	ctx := context.Background()
	tracer, err := observability.NewTracerProvider(ctx, observability.TracerConfig{
		Enabled:     cfg.OTEL.Enabled,
		Endpoint:    cfg.OTEL.OTLPEndpoint,
		ServiceName: cfg.OTEL.ServiceName,
		SampleRate:  cfg.OTEL.SampleRate,
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize tracer")
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tracer.Shutdown(shutdownCtx); err != nil {
			logger.Error().Err(err).Msg("tracer shutdown error")
		}
	}()

	// Initialize database
	dbPool, err := database.NewPool(ctx, database.PoolConfig{
		URL:             cfg.DB.URL,
		MaxConns:        cfg.DB.MaxConns,
		MinConns:        cfg.DB.MinConns,
		MaxConnLifetime: cfg.DB.MaxConnLifetime,
		MaxConnIdleTime: cfg.DB.MaxConnIdleTime,
	}, &logger.Logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize database")
	}
	defer dbPool.Close()

	// Run migrations if enabled
	if cfg.DB.MigrateOnStart {
		migrator, err := database.NewMigrationRunner(cfg.DB.URL, "migrations")
		if err != nil {
			logger.Fatal().Err(err).Msg("failed to create migration runner")
		}
		if err := migrator.Run(); err != nil {
			logger.Fatal().Err(err).Msg("failed to run migrations")
		}
		migrator.Close()
		logger.Info().Msg("database migrations completed")
	}

	// Initialize Redis
	redisClient, err := cache.NewClient(ctx, cache.Config{
		URL:          cfg.Redis.URL,
		PoolSize:     cfg.Redis.PoolSize,
		MinIdleConns: cfg.Redis.MinIdleConns,
		MaxRetries:   cfg.Redis.MaxRetries,
		DialTimeout:  cfg.Redis.DialTimeout,
		ReadTimeout:  cfg.Redis.ReadTimeout,
		WriteTimeout: cfg.Redis.WriteTimeout,
	})
	if err != nil {
		logger.Warn().Err(err).Msg("Redis unavailable — running without cache")
		redisClient = nil
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	// Initialize repositories
	userRepo := users.NewRepository(dbPool.Pool)

	// Initialize cache adapters (no-op if Redis is unavailable)
	cacheAdapter := &cacheWrapper{client: redisClient, logger: &logger.Logger}

	// Initialize services
	userSvc := users.NewService(userRepo, cacheAdapter, &logger.Logger)
	authSvc := auth.NewService(
		dbPool.Pool,
		userSvc,
		cfg.Auth.JWTSecret,
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.RefreshTokenTTL,
		cfg.Auth.Issuer,
		&logger.Logger,
	)

	// Initialize handlers
	userHandler := users.NewHandler(userSvc)
	authHandler := auth.NewHandler(authSvc)

	// Initialize health checker
	healthChecker := database.NewHealthChecker(dbPool, redisClient)

	// Initialize background worker
	worker, err := queue.NewWorker(cfg.Asynq.RedisURL, cfg.Asynq.Concurrency, &logger.Logger)
	if err != nil {
		logger.Warn().Err(err).Msg("failed to initialize background worker")
	} else {
		worker.RegisterHandler(queue.TypeEmailDelivery, queue.NewEmailHandler(&logger.Logger))
		worker.RegisterHandler(queue.TypeCleanupSessions, queue.NewCleanupHandler(&logger.Logger))
		go func() {
			if err := worker.Start(); err != nil {
				logger.Error().Err(err).Msg("background worker error")
			}
		}()
		defer worker.Stop()
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ServerHeader: "Fiber",
		BodyLimit:    10 * 1024 * 1024, // 10MB
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	})

	// ─── Global Middleware ────────────────────────────────────────────────
	app.Use(middleware.NewRecover(middleware.RecoverConfig{
		EnableStackTrace: cfg.App.Env == "development",
	}))
	app.Use(requestid.New())
	app.Use(middleware.NewLoggerMiddleware(&logger.Logger))
	app.Use(middleware.NewSecurityHeaders(middleware.SecurityConfig{
		CSPDirectives: cfg.Sec.CSPDirectives,
		HSTSMaxAge:    cfg.Sec.HSTSMaxAge,
	}))

	// CORS
	if len(cfg.CORS.AllowedOrigins) > 0 {
		app.Use(middleware.NewCORS(cfg.CORS.AllowedOrigins))
	}

	// Rate limiting (if Redis is available)
	if redisClient != nil {
		redisStorage := middleware.NewRedisStorage(redisClient.RedisClient())
		app.Use(middleware.NewRateLimiter(middleware.RateLimitConfig{
			PublicMax: cfg.Rate.PublicMax,
			Storage:   redisStorage,
		}))
	}

	// Metrics
	app.Use(middleware.NewMetricsMiddleware(metrics))

	// ─── Auth Middleware ──────────────────────────────────────────────────
	authMw := middleware.NewAuthMiddleware(middleware.AuthConfig{
		JWTSecret: cfg.Auth.JWTSecret,
		Issuer:    cfg.Auth.Issuer,
		SkipPaths: []string{
			"/health/live",
			"/health/ready",
			"/health/startup",
			"/metrics",
			"/api/docs",
			"/api/v1/auth/login",
			"/api/v1/auth/register",
			"/api/v1/auth/refresh",
		},
	})

	// ─── Health Routes ────────────────────────────────────────────────────
	database.RegisterHealthRoutes(app, healthChecker)

	// ─── Metrics Route ────────────────────────────────────────────────────
	app.Get("/metrics", func(c fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; charset=utf-8")
		metricFamilies, err := prometheus.DefaultGatherer.Gather()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		for _, mf := range metricFamilies {
			if _, err := expfmt.MetricFamilyToText(c.Response().BodyWriter(), mf); err != nil {
				return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
			}
		}
		return nil
	})

	// ─── Domain Routes ────────────────────────────────────────────────────
	users.RegisterRoutes(app, userHandler, authMw)
	auth.RegisterRoutes(app, authHandler, authMw)

	// ─── 404 Handler ──────────────────────────────────────────────────────
	app.Use(func(c fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":    "NOT_FOUND",
				"message": fmt.Sprintf("Route %s not found", c.Path()),
			},
		})
	})

	// ─── Graceful Shutdown ────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%d", cfg.App.Port)
		logger.Info().Str("addr", addr).Msg("server starting")

		if err := app.Listen(addr); err != nil {
			logger.Fatal().Err(err).Msg("server error")
		}
	}()

	// Wait for shutdown signal
	sig := <-quit
	logger.Info().Str("signal", sig.String()).Msg("shutting down server")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("server shutdown error")
	}

	logger.Info().Msg("server stopped gracefully")
}

// cacheWrapper adapts the Redis cache client to the users.Cache interface.
type cacheWrapper struct {
	client *cache.Client
	logger *zerolog.Logger
}

func (w *cacheWrapper) Get(ctx context.Context, key string, dest interface{}) (bool, error) {
	if w.client == nil {
		return false, nil
	}
	found, err := w.client.Get(ctx, key, dest)
	if err != nil {
		w.logger.Warn().Err(err).Str("key", key).Msg("cache get error")
		return false, nil
	}
	return found, nil
}

func (w *cacheWrapper) Set(ctx context.Context, key string, value interface{}, ttl int) error {
	if w.client == nil {
		return nil
	}
	return w.client.Set(ctx, key, value, time.Duration(ttl)*time.Second)
}

func (w *cacheWrapper) Delete(ctx context.Context, keys ...string) error {
	if w.client == nil {
		return nil
	}
	return w.client.Delete(ctx, keys...)
}
