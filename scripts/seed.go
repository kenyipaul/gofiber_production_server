// File: scripts/seed.go
// Go version of the seed script for cross-platform compatibility.

package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:postgres@localhost:5432/goprodserver?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Check if admin exists
	var adminExists bool
	err = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = 'admin@example.com')`).Scan(&adminExists)
	if err != nil {
		log.Fatalf("Failed to check admin user: %v", err)
	}

	if !adminExists {
		adminID := uuid.New()
		_, err = pool.Exec(ctx, `
			INSERT INTO users (id, email, password_hash, first_name, last_name, is_active)
			VALUES ($1, 'admin@example.com', 'development-only-hash', 'Admin', 'User', true)`,
			adminID)
		if err != nil {
			log.Fatalf("Failed to create admin user: %v", err)
		}

		_, err = pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'admin'), ($1, 'user')`, adminID)
		if err != nil {
			log.Fatalf("Failed to assign admin roles: %v", err)
		}
		fmt.Println("Admin user created: admin@example.com")
	} else {
		fmt.Println("Admin user already exists")
	}

	// Seed demo users
	for i := 1; i <= 10; i++ {
		email := fmt.Sprintf("user%d@example.com", i)
		var exists bool
		pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
		if !exists {
			userID := uuid.New()
			_, err := pool.Exec(ctx, `
				INSERT INTO users (id, email, password_hash, first_name, last_name, is_active)
				VALUES ($1, $2, 'development-only-hash', 'User', $3, true)`,
				userID, email, fmt.Sprintf("Number %d", i))
			if err != nil {
				log.Printf("Failed to create user %s: %v", email, err)
				continue
			}
			pool.Exec(ctx, `INSERT INTO user_roles (user_id, role) VALUES ($1, 'user')`, userID)
			fmt.Printf("Created user: %s\n", email)
		}
	}

	fmt.Println("Seeding complete!")
}
