.PHONY: build run test test-race lint migrate-up migrate-down migrate-create seed clean docker-build docker-up swagger

# ─── Build ───────────────────────────────────────────────────────────────
build:
	go build -ldflags="-w -s" -o bin/api ./cmd/api

run:
	go run ./cmd/api

# ─── Test ─────────────────────────────────────────────────────────────────
test:
	go test -v -cover ./...

test-race:
	go test -race -cover ./...

test-integration:
	go test -v -tags=integration ./tests/...

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# ─── Lint ─────────────────────────────────────────────────────────────────
lint:
	golangci-lint run ./...

# ─── Database Migrations ──────────────────────────────────────────────────
migrate-up:
	@read -p "Enter database URL: " DB_URL; \
	migrate -path migrations -database "$$DB_URL" up

migrate-down:
	@read -p "Enter database URL: " DB_URL; \
	migrate -path migrations -database "$$DB_URL" down 1

migrate-create:
	@read -p "Enter migration name: " NAME; \
	migrate create -ext sql -dir migrations -seq $$NAME

# ─── Development ──────────────────────────────────────────────────────────
dev:
	air --port 8080

seed:
	go run scripts/seed.go

# ─── Docker ───────────────────────────────────────────────────────────────
docker-build:
	docker build -t go-prod-server -f deployments/Dockerfile .

docker-up:
	docker compose -f deployments/docker-compose.yml up -d

docker-down:
	docker compose -f deployments/docker-compose.yml down

# ─── Swagger ──────────────────────────────────────────────────────────────
swagger:
	swag init -g cmd/api/main.go -o docs

# ─── Tools ────────────────────────────────────────────────────────────────
tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/vektra/mockery/v2@latest
	go install github.com/air-verse/air@latest

# ─── Clean ────────────────────────────────────────────────────────────────
clean:
	rm -rf bin/ coverage.out coverage.html
