// File: internal/database/migrations.go

package database

import (
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// MigrationRunner handles database migrations.
type MigrationRunner struct {
	dbURL    string
	migrate  *migrate.Migrate
}

// NewMigrationRunner creates a new migration runner.
func NewMigrationRunner(dbURL string, migrationsPath string) (*MigrationRunner, error) {
	sourceURL := fmt.Sprintf("file://%s", migrationsPath)

	m, err := migrate.New(sourceURL, dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrator: %w", err)
	}

	return &MigrationRunner{
		dbURL:   dbURL,
		migrate: m,
	}, nil
}

// Run applies all pending migrations.
func (r *MigrationRunner) Run() error {
	if err := r.migrate.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Println("[migrations] all migrations applied successfully")
	return nil
}

// Down rolls back the last migration.
func (r *MigrationRunner) Down() error {
	if err := r.migrate.Steps(-1); err != nil {
		return fmt.Errorf("failed to roll back migration: %w", err)
	}
	log.Println("[migrations] last migration rolled back successfully")
	return nil
}

// Force sets the migration version.
func (r *MigrationRunner) Force(version int) error {
	if err := r.migrate.Force(version); err != nil {
		return fmt.Errorf("failed to force migration version: %w", err)
	}
	return nil
}

// Version returns the current migration version.
func (r *MigrationRunner) Version() (uint, bool, error) {
	return r.migrate.Version()
}

// Close closes the migration runner.
func (r *MigrationRunner) Close() error {
	srcErr, dbErr := r.migrate.Close()
	if srcErr != nil {
		return srcErr
	}
	return dbErr
}
