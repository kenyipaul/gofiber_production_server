// File: internal/database/health.go

package database

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/yourorg/go-prod-server/internal/cache"
)

// HealthChecker performs health checks on dependencies.
type HealthChecker struct {
	db     *Pool
	redis  *cache.Client
	start  time.Time
}

// NewHealthChecker creates a new health checker.
func NewHealthChecker(db *Pool, redis *cache.Client) *HealthChecker {
	return &HealthChecker{
		db:    db,
		redis: redis,
		start: time.Now(),
	}
}

// CheckResult represents the result of a health check.
type CheckResult struct {
	Status    string `json:"status"`
	LatencyMs int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

// HealthResponse represents the full health check response.
type HealthResponse struct {
	Status    string                 `json:"status"`
	Checks    map[string]CheckResult `json:"checks"`
	Timestamp string                 `json:"timestamp"`
}

// Liveness handles GET /health/live
func (h *HealthChecker) Liveness(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "alive",
	})
}

// Readiness handles GET /health/ready
func (h *HealthChecker) Readiness(c fiber.Ctx) error {
	results := make(map[string]CheckResult)

	// Check database
	dbStatus, dbLatency, dbErr := h.db.HealthCheck(c.Context())
	dbResult := CheckResult{Status: dbStatus, LatencyMs: dbLatency}
	if dbErr != nil {
		dbResult.Error = dbErr.Error()
	}
	results["database"] = dbResult

	// Check Redis
	redisStatus, redisLatency, redisErr := h.redis.HealthCheck(c.Context())
	redisResult := CheckResult{Status: redisStatus, LatencyMs: redisLatency}
	if redisErr != nil {
		redisResult.Error = redisErr.Error()
	}
	results["redis"] = redisResult

	// Determine overall status
	overall := "ready"
	for _, result := range results {
		if result.Status == "down" {
			overall = "unhealthy"
			break
		}
	}

	resp := HealthResponse{
		Status:    overall,
		Checks:    results,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	statusCode := fiber.StatusOK
	if overall == "unhealthy" {
		statusCode = fiber.StatusServiceUnavailable
	}

	return c.Status(statusCode).JSON(resp)
}

// Startup handles GET /health/startup
func (h *HealthChecker) Startup(c fiber.Ctx) error {
	// Check if the application has been running long enough to be fully initialized
	uptime := time.Since(h.start)
	if uptime < 5*time.Second {
		// Still starting up - check basic connectivity
		if err := h.db.PingContext(c.Context()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "starting",
				"uptime": uptime.String(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "started",
		"uptime":  uptime.String(),
	})
}

// RegisterHealthRoutes registers health check endpoints.
func RegisterHealthRoutes(app *fiber.App, checker *HealthChecker) {
	app.Get("/health/live", checker.Liveness)
	app.Get("/health/ready", checker.Readiness)
	app.Get("/health/startup", checker.Startup)
}
