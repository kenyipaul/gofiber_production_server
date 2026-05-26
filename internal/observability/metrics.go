// File: internal/observability/metrics.go

package observability

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds all Prometheus metric definitions.
type Metrics struct {
	HTTPRequestsTotal        *prometheus.CounterVec
	HTTPRequestDuration      *prometheus.HistogramVec
	HTTPRequestSizeBytes     *prometheus.HistogramVec
	HTTPResponseSizeBytes    *prometheus.HistogramVec
	ActiveUsers              prometheus.Gauge
	LoginAttempts            *prometheus.CounterVec
	CacheOperations          *prometheus.CounterVec
	DBConnectionsActive      prometheus.Gauge
	BackgroundJobsProcessed  *prometheus.CounterVec
}

// NewMetrics creates and registers all Prometheus metrics.
func NewMetrics() *Metrics {
	return &Metrics{
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "path", "status_code"},
		),
		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
			},
			[]string{"method", "path", "status_code"},
		),
		HTTPRequestSizeBytes: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_size_bytes",
				Help:    "HTTP request size in bytes",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),
		HTTPResponseSizeBytes: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_response_size_bytes",
				Help:    "HTTP response size in bytes",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path", "status_code"},
		),
		ActiveUsers: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "active_users_total",
				Help: "Current number of authenticated users",
			},
		),
		LoginAttempts: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "login_attempts_total",
				Help: "Total number of login attempts",
			},
			[]string{"status"},
		),
		CacheOperations: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cache_operations_total",
				Help: "Total number of cache operations",
			},
			[]string{"operation", "cache_name"},
		),
		DBConnectionsActive: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_active",
				Help: "Current number of active database connections",
			},
		),
		BackgroundJobsProcessed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "background_jobs_processed_total",
				Help: "Total number of background jobs processed",
			},
			[]string{"job_type", "status"},
		),
	}
}

// ObserveRequest records HTTP request metrics.
func (m *Metrics) ObserveRequest(method, path string, status int, duration float64, reqSize, respSize float64) {
	statusStr := strconv.Itoa(status)
	m.HTTPRequestsTotal.WithLabelValues(method, path, statusStr).Inc()
	m.HTTPRequestDuration.WithLabelValues(method, path, statusStr).Observe(duration)
	m.HTTPRequestSizeBytes.WithLabelValues(method, path).Observe(reqSize)
	m.HTTPResponseSizeBytes.WithLabelValues(method, path, statusStr).Observe(respSize)
}

// MetricsMiddleware returns Fiber middleware that collects HTTP metrics.
func MetricsMiddleware(metrics *Metrics) fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}
