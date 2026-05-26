// File: tests/integration/setup.go

// Package integration provides helpers for integration tests using Testcontainers.
//
//go:build integration

package integration

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestContainer holds references to running containers.
type TestContainer struct {
	Postgres testcontainers.Container
	Redis    testcontainers.Container
}

// StartPostgres starts a PostgreSQL container for testing.
func StartPostgres(ctx context.Context) (testcontainers.Container, string, error) {
	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections"),
			wait.ForListeningPort("5432/tcp"),
		).WithDeadline(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to start postgres: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get host: %w", err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		return nil, "", fmt.Errorf("failed to get mapped port: %w", err)
	}

	dsn := fmt.Sprintf("postgres://test:test@%s:%s/testdb?sslmode=disable", host, port.Port())
	return container, dsn, nil
}

// StartRedis starts a Redis container for testing.
func StartRedis(ctx context.Context) (testcontainers.Container, string, error) {
	req := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("* Ready to accept connections"),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to start redis: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get host: %w", err)
	}

	port, err := container.MappedPort(ctx, "6379")
	if err != nil {
		return nil, "", fmt.Errorf("failed to get mapped port: %w", err)
	}

	redisURL := fmt.Sprintf("redis://%s:%s/0", host, port.Port())
	return container, redisURL, nil
}

// SetupTestInfrastructure starts both Postgres and Redis containers.
func SetupTestInfrastructure(ctx context.Context) (*TestContainer, string, string, error) {
	pgContainer, pgDSN, err := StartPostgres(ctx)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to start postgres: %w", err)
	}

	redisContainer, redisURL, err := StartRedis(ctx)
	if err != nil {
		// Clean up postgres if redis fails
		pgContainer.Terminate(ctx) //nolint:errcheck
		return nil, "", "", fmt.Errorf("failed to start redis: %w", err)
	}

	log.Printf("Test infrastructure ready:")
	log.Printf("  Postgres: %s", pgDSN)
	log.Printf("  Redis: %s", redisURL)

	return &TestContainer{
		Postgres: pgContainer,
		Redis:    redisContainer,
	}, pgDSN, redisURL, nil
}

// Teardown stops all running containers.
func Teardown(ctx context.Context, tc *TestContainer) {
	if tc == nil {
		return
	}

	if tc.Postgres != nil {
		if err := tc.Postgres.Terminate(ctx); err != nil {
			log.Printf("Failed to stop postgres: %v", err)
		}
	}

	if tc.Redis != nil {
		if err := tc.Redis.Terminate(ctx); err != nil {
			log.Printf("Failed to stop redis: %v", err)
		}
	}

	log.Println("Test infrastructure cleaned up")
}
