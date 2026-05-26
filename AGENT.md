# AGENT.md — AI Agent Guide

This file provides context and instructions for AI agents working with this codebase.

## Project Identity

- **Name**: Go Production Server
- **Language**: Go 1.25+
- **Framework**: Fiber v3 (`github.com/gofiber/fiber/v3`)
- **Database**: PostgreSQL 16 via pgxpool v5
- **Cache**: Redis via go-redis v9 (with circuit breaker)
- **Module Path**: `github.com/yourorg/go-prod-server`

---

## Critical Conventions

### 1. Fiber v3 API (NOT v2)
Fiber v3 is a breaking change from v2. Key differences:

```go
// WRONG — v2 API (pointer to Ctx)
app.Get("/", func(c *fiber.Ctx) error { ... })

// CORRECT — v3 API (Ctx is an interface)
app.Get("/", func(c fiber.Ctx) error { ... })
```

Middleware imports changed:
```go
// v3 imports
"github.com/gofiber/fiber/v3/middleware/cors"
"github.com/gofiber/fiber/v3/middleware/limiter"
"github.com/gofiber/fiber/v3/middleware/requestid"
```

CORS config changed:
```go
// v3 — AllowOrigins is []string
AllowOrigins: []string{"https://example.com"}

// v2 — AllowOrigins was comma-separated string
// AllowOrigins: "https://example.com"
```

Rate limiter field renames:
```go
// v3 names
Expiration              // was Duration
Storage                 // was Store (now uses fiber.Storage interface)
KeyGenerator            // was Key
```

### 2. Repository Interface Pattern
The `users.Repository` is an **interface** defined in `internal/domain/users/service.go`, not in `repository.go`. The concrete implementation is `PostgresRepository` in `repository.go`.

```go
// In service.go — the service depends on this interface
type Repository interface {
    Create(ctx, user) error
    GetByID(ctx, id) (*User, error)
    GetByEmail(ctx, email) (*User, error)
    List(ctx, cursor, limit, email, isActive) ([]*User, int, string, error)
    Update(ctx, user) error
    Delete(ctx, id) error
    EmailExists(ctx, email, excludeID) (bool, error)
    GetRoles(ctx, userID) ([]Role, error)
    SetRoles(ctx, userID, roles) error
}
```

### 3. Dependency Injection — Zero Globals
No `init()` functions set global state. Everything is wired in `cmd/api/main.go`:

```go
// Pattern: constructor functions return concrete types
func NewService(repo Repository, cache Cache, logger *zerolog.Logger) *Service
```

### 4. Error Handling
All API responses use the JSON envelope from `internal/errors/errors.go`:

```go
apperrors.SuccessResponse(data)
apperrors.SuccessResponseWithMeta(data, meta)
apperrors.ErrorResponse(appErr)
```

Error codes are SCREAMING_SNAKE_CASE: `USER_NOT_FOUND`, `AUTH_TOKEN_EXPIRED`, etc.
HTTP mapping via `apperrors.HTTPStatus(code)`.

### 5. Database Queries
- **Always parameterized**: `$1`, `$2` placeholders (never `fmt.Sprintf`)
- **Always context-backed**: every query accepts `context.Context`
- **Cursor pagination only**: `WHERE id > $1 ORDER BY id LIMIT $2` (no OFFSET)
- **Transactions**: `tx, err := pool.Begin(ctx)` + `defer tx.Rollback(ctx)`

### 6. Caching Pattern
Cache-aside with circuit breaker:
```go
// 1. Try cache
found, err := cache.Get(ctx, key, &dest)
if found { return dest, nil }

// 2. Query DB on miss
data, err := repo.Get(ctx, id)

// 3. Populate cache (non-critical, log on failure)
cache.Set(ctx, key, data, ttl)

// 4. Return
return data, nil
```

### 7. Password Hashing
Argon2id with format: `$argon2id$v=19$m=65536,t=1,p=4$<base64_salt>$<base64_hash>`

Parsing splits on `$` yielding 6 parts (first is empty due to leading `$`).

---

## Testing Conventions

- Unit tests use **mock implementations** of the `Repository` interface
- Integration tests use **testcontainers-go** with real PostgreSQL and Redis
- Table-driven tests (`t.Run`) for comprehensive scenario coverage
- `t.Parallel()` for concurrent test execution
- `t.Cleanup()` for resource cleanup instead of `defer`

```go
// Mock repository pattern
type mockRepo struct{ users map[string]*User }
func (m *mockRepo) Create(ctx, user) error { ... }
```

---

## Adding a New Domain Module

1. Create `internal/domain/<module>/` directory
2. Define models and DTOs in `model.go`
3. Define `Repository` interface and implement `PostgresRepository` in `repository.go`
4. Implement business logic in `service.go` (depends on Repository interface)
5. Create HTTP handlers in `handler.go`
6. Register routes in `routes.go`
7. Wire in `cmd/api/main.go`
8. Write tests in `service_test.go`

---

## Environment Variables

All config is loaded via `viper` in `internal/config/config.go`. See `env-example.txt` for the full list with descriptions.

---

## Deployment

- **Docker**: Multi-stage build in `deployments/Dockerfile` (builder → scratch)
- **Docker Compose**: Full stack in `deployments/docker-compose.yml`
- **Kubernetes**: Manifests in `deployments/k8s/` (deployment, service, HPA, ingress)
- **Health probes**: liveness (`/health/live`), readiness (`/health/ready`), startup (`/health/startup`)
