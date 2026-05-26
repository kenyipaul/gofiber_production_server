# Go Production Server

A production-grade Go backend server built with **Fiber v3**, featuring enterprise-grade authentication, observability, and deployment infrastructure.

## Architecture

```
.
├── cmd/api/main.go          # Application entry point with DI
├── internal/
│   ├── config/              # Environment-based configuration (viper)
│   ├── database/            # PostgreSQL (pgxpool), migrations, health checks
│   ├── middleware/           # Auth, CORS, rate limit, security, logging, metrics
│   ├── observability/       # Zerolog logging, Prometheus metrics, OpenTelemetry tracing
│   ├── validator/           # Request validation (go-playground/validator)
│   ├── cache/               # Redis client with circuit breaker
│   ├── queue/               # Background job processing (asynq)
│   ├── errors/              # Domain error types and API response wrappers
│   └── domain/              # DDD modules (users, auth)
├── migrations/              # SQL migration files
├── tests/                   # Integration tests with testcontainers
├── deployments/             # Docker, docker-compose, Kubernetes manifests
└── docs/                    # OpenAPI specification
```

## Quick Start

### Prerequisites

- Go 1.25+
- Docker & Docker Compose (for local infrastructure)
- PostgreSQL 16+
- Redis 7+

### Local Development

1. Start infrastructure:

```bash
docker compose -f deployments/docker-compose.yml up -d postgres redis
```

2. Copy environment config (rename to `.env`):

```bash
cp env-example.txt .env
```

3. Run the application:

```bash
go run ./cmd/api
```

The server will start on `http://localhost:8080` and automatically run migrations on startup.

### Using Makefile

```bash
make build        # Build the binary
make run          # Run the application
make test         # Run unit tests
make test-race    # Run tests with race detection
make lint         # Run golangci-lint
```

## API Endpoints

### Authentication

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login |
| POST | `/api/v1/auth/refresh` | Refresh access token |
| POST | `/api/v1/auth/logout` | Logout (revoke tokens) |
| GET | `/api/v1/auth/me` | Get current user |

### Users

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/users` | List users (paginated) |
| GET | `/api/v1/users/:id` | Get user by ID |
| PUT | `/api/v1/users/:id` | Update user |
| DELETE | `/api/v1/users/:id` | Delete user |

### Health

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health/live` | Liveness probe |
| GET | `/health/ready` | Readiness probe (checks deps) |
| GET | `/health/startup` | Startup probe |

### Metrics

| Method | Path | Description |
|--------|------|-------------|
| GET | `/metrics` | Prometheus metrics |

## Environment Variables

See `env-example.txt` for all available configuration options with descriptions.

## Deployment

### Docker

```bash
docker build -t go-prod-server -f deployments/Dockerfile .
docker run -p 8080:8080 go-prod-server
```

### Docker Compose (Full Stack)

```bash
docker compose -f deployments/docker-compose.yml up -d
```

### Kubernetes

```bash
kubectl apply -f deployments/k8s/
```

## Testing

```bash
# Unit tests
go test -v -cover ./...

# With race detection
go test -race -cover ./...

# Integration tests (requires testcontainers)
go test -v -tags=integration ./tests/...
```

## License

MIT
