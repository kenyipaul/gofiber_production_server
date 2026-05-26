// File: internal/middleware/metrics.go

package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/yourorg/go-prod-server/internal/observability"
)

// NewMetricsMiddleware creates a Fiber middleware that collects HTTP metrics.
func NewMetricsMiddleware(metrics *observability.Metrics) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		reqSize := len(c.Request().Body())

		err := c.Next()

		duration := time.Since(start).Seconds()
		status := c.Response().StatusCode()
		respSize := len(c.Response().Body())

		path := ""
		if c.Route() != nil {
			path = c.Route().Path
		}
		if path == "" {
			path = string(c.Request().URI().Path())
		}

		statusStr := strconv.Itoa(status)
		metrics.HTTPRequestsTotal.WithLabelValues(c.Method(), path, statusStr).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(c.Method(), path, statusStr).Observe(duration)
		metrics.HTTPRequestSizeBytes.WithLabelValues(c.Method(), path).Observe(float64(reqSize))
		metrics.HTTPResponseSizeBytes.WithLabelValues(c.Method(), path, statusStr).Observe(float64(respSize))

		return err
	}
}
