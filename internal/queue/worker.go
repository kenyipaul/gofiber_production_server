// File: internal/queue/worker.go

package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"
)

const (
	// Job types
	TypeEmailDelivery    = "email:deliver"
	TypeReportGeneration = "report:generate"
	TypeDataExport       = "data:export"
	TypeCleanupSessions  = "cleanup:sessions"

	// Defaults
	defaultMaxRetries = 3
	defaultTimeout    = 5 * time.Minute
)

// Worker manages background job processing.
type Worker struct {
	server      *asynq.Server
	client      *asynq.Client
	serveMux    *asynq.ServeMux
	logger      *zerolog.Logger
	concurrency int
}

// NewWorker creates a new background job worker.
func NewWorker(redisURL string, concurrency int, logger *zerolog.Logger) (*Worker, error) {
	cfg := asynq.Config{
		Concurrency: concurrency,
		Queues: map[string]int{
			"critical": 6,
			"default":  3,
			"low":      1,
		},
		StrictPriority: false,
		RetryDelayFunc: func(n int, err error, task *asynq.Task) time.Duration {
			// Exponential backoff: 1s, 5s, 15s
			delays := []time.Duration{1 * time.Second, 5 * time.Second, 15 * time.Second}
			if n < len(delays) {
				return delays[n]
			}
			return 30 * time.Second
		},
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			logger.Error().
				Str("task_type", task.Type()).
				Str("task_id", task.ResultWriter().TaskID()).
				Err(err).
				Msg("job processing failed")
		}),
	}

	redisOpt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	server := asynq.NewServer(redisOpt, cfg)
	client := asynq.NewClient(redisOpt)
	mux := asynq.NewServeMux()

	return &Worker{
		server:      server,
		client:      client,
		serveMux:    mux,
		logger:      logger,
		concurrency: concurrency,
	}, nil
}

// Start begins processing background jobs.
func (w *Worker) Start() error {
	w.logger.Info().
		Int("concurrency", w.concurrency).
		Msg("background worker starting")

	if err := w.server.Start(w.serveMux); err != nil {
		return fmt.Errorf("failed to start worker: %w", err)
	}

	return nil
}

// Stop gracefully stops the worker.
func (w *Worker) Stop() {
	w.logger.Info().Msg("background worker stopping")
	w.server.Shutdown()
	w.client.Close()
}

// RegisterHandler registers a handler for a job type.
func (w *Worker) RegisterHandler(jobType string, handler asynq.Handler) {
	w.serveMux.Handle(jobType, handler)
}

// Client returns the asynq client for enqueuing jobs.
func (w *Worker) Client() *asynq.Client {
	return w.client
}

// Enqueue enqueues a job for processing.
func (w *Worker) Enqueue(ctx context.Context, jobType string, payload []byte, opts ...asynq.Option) (string, error) {
	task := asynq.NewTask(jobType, payload, opts...)

	info, err := w.client.Enqueue(task,
		asynq.MaxRetry(defaultMaxRetries),
		asynq.Timeout(defaultTimeout),
	)
	if err != nil {
		return "", fmt.Errorf("failed to enqueue task: %w", err)
	}

	w.logger.Info().
		Str("task_id", info.ID).
		Str("task_type", jobType).
		Str("queue", info.Queue).
		Msg("job enqueued")

	return info.ID, nil
}

// ─── Job Type Handlers ───────────────────────────────────────────────────

// NewEmailHandler creates a handler for email delivery jobs.
func NewEmailHandler(logger *zerolog.Logger) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
		logger.Info().Str("task_type", task.Type()).Msg("processing email delivery")
		// TODO: Implement email sending
		return nil
	})
}

// NewCleanupHandler creates a handler for session cleanup jobs.
func NewCleanupHandler(logger *zerolog.Logger) asynq.Handler {
	return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
		logger.Info().Str("task_type", task.Type()).Msg("processing session cleanup")
		// TODO: Implement session cleanup
		return nil
	})
}
