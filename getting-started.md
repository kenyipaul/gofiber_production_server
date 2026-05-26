# Getting Started

## Prerequisites

- **Go 1.25+** — Fiber v3 requires Go 1.25 or newer
- **Docker & Docker Compose** — for local PostgreSQL and Redis
- **Make** — optional, simplifies common commands

---

## 1. Clone & Infrastructure

```bash
# Clone the repository
git clone <repo-url> go-prod-server
cd go-prod-server

# Start PostgreSQL 16 and Redis 7
docker compose -f deployments/docker-compose.yml up -d postgres redis
```

This starts:
- PostgreSQL on `localhost:5432` (user: `postgres`, password: `postgres`, db: `goprodserver`)
- Redis on `localhost:6379`
- Adminer on `localhost:8081` (web-based DB admin)

---

## 2. Configure Environment

```bash
cp env-example.txt .env
```

Edit `.env` to match your setup. Key variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/goprodserver?sslmode=disable` | PostgreSQL connection |
| `REDIS_URL` | `redis://localhost:6379/0` | Redis connection |
| `JWT_SECRET` | (must set) | 256-bit random secret (min 32 chars) |
| `APP_PORT` | `8080` | HTTP listen port |

---

## 3. Run the Application

```bash
# Direct
go run ./cmd/api

# Or via Make
make run
```

The server will:
1. Connect to PostgreSQL and Redis
2. Auto-run pending database migrations (`DATABASE_MIGRATE_ON_STARTUP=true`)
3. Start on `http://localhost:8080`
4. Log to stdout with structured JSON

---

## 4. Verify It's Working

```bash
# Health check
curl http://localhost:8080/health/live
# → {"status":"alive"}

# Readiness (checks DB + Redis)
curl http://localhost:8080/health/ready
# → {"status":"ready","checks":{"database":{...},"redis":{...}},...}

# Register a user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"TestPass123!@#","first_name":"Test","last_name":"User"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"TestPass123!@#"}'
# Returns access_token + refresh_token
```

---

## 5. Common Commands

```bash
make build              # Build binary to bin/api
make run                # Run the server
make test               # Run unit tests
make test-race          # Run tests with race detector
make lint               # Run golangci-lint
make migrate-up         # Run pending migrations
make docker-build       # Build production Docker image
make docker-up          # Start full stack via Docker Compose
```

---

## 6. Project Layout

```
├── cmd/api/main.go           # Entry point, dependency wiring
├── internal/
│   ├── config/               # Env-based configuration
│   ├── database/             # pgxpool, migrations, health checks
│   ├── middleware/            # Auth, CORS, rate limit, security, etc.
│   ├── observability/        # Logger, metrics, tracing
│   ├── validator/            # Request validation
│   ├── cache/                # Redis with circuit breaker
│   ├── queue/                # Background jobs (asynq)
│   ├── errors/               # API response format, error codes
│   └── domain/
│       ├── users/            # User CRUD (model, repo, service, handler)
│       └── auth/             # Auth flows (login, register, refresh)
├── migrations/               # SQL migration files
├── deployments/              # Docker, docker-compose, K8s manifests
└── docs/                     # OpenAPI specification
```

---

## 7. Testing

```bash
# Unit tests
go test -v -cover ./internal/...

# With race detection
go test -race -cover ./internal/...

# Integration tests (requires Docker for testcontainers)
go test -v -tags=integration ./tests/...
```

---

## 8. API Documentation

Interactive API docs are available via the OpenAPI spec:

```bash
# View the OpenAPI spec
cat docs/swagger.yaml

# Serve Swagger UI (requires swaggo setup)
# Open http://localhost:8080/api/docs in your browser
```

---

## Troubleshooting

| Problem | Likely Cause | Fix |
|---------|-------------|-----|
| `connection refused` on startup | PostgreSQL not running | `docker compose -f deployments/docker-compose.yml up -d postgres` |
| `invalid JWT secret` | `JWT_SECRET` too short or missing | Set a 32+ character secret in `.env` |
| `migration failed` | Database URL mismatch | Check `DATABASE_URL` in `.env` matches your postgres config |
| `Redis unavailable` warning | Redis not running | Server still works — falls back to in-memory rate limiting |
