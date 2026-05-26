#!/bin/bash
# File: scripts/seed.sh
# Development data seeding script

set -euo pipefail

DATABASE_URL="${DATABASE_URL:-postgres://postgres:postgres@localhost:5432/goprodserver?sslmode=disable}"

echo "Seeding development data..."
go run scripts/seed.go
