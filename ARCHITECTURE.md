# Architecture

## System Overview

Go Production Server is a **layered REST API** built with Fiber v3, following Domain-Driven Design principles with strict separation of concerns. The architecture enforces a unidirectional dependency flow: **Router → Handler → Service → Repository → Database**.

```
┌─────────────────────────────────────────────────────────────┐
│                        Fiber Router                          │
│  Middleware: Recover → RequestID → Logger → Security → CORS  │
│             → RateLimit → Metrics → Auth                      │
├─────────────────────────────────────────────────────────────┤
│                         Handlers                              │
│  Parse request, validate input, call service, format response │
├─────────────────────────────────────────────────────────────┤
│                         Services                              │
│  Business logic, caching orchestration, cross-cutting concerns│
├─────────────────────────────────────────────────────────────┤
│                       Repositories                            │
│  Data access via pgxpool, parameterized queries, transactions │
├─────────────────────────────────────────────────────────────┤
│                     PostgreSQL + Redis                         │
│  Primary DB + Cache/Queue backend                              │
└─────────────────────────────────────────────────────────────┘
```

---

## Layer Architecture

### 1. Router Layer (`cmd/api/main.go`)
- Single entry point with full dependency injection
- Fiber app configuration (timeouts, body limits, app name)
- Middleware registration order matters (listed above)
- Route registration per domain module
- Graceful shutdown via OS signals (SIGINT/SIGTERM)

### 2. Handler Layer (`internal/domain/*/handler.go`)
- Converts HTTP request to domain call
- Validates input via `c.Bind().Body()` + validator tags
- Calls service layer
- Maps domain errors to HTTP responses using `apperrors.HTTPStatus()`
- Returns consistent `APIResponse` JSON format

### 3. Service Layer (`internal/domain/*/service.go`)
- Pure business logic, no HTTP awareness
- Orchestrates repository, cache, and external calls
- Implements cache-aside pattern (check cache → query DB → populate cache)
- Defines interfaces that repositories must satisfy
- Returns domain errors (`AppError` with machine-readable codes)

### 4. Repository Layer (`internal/domain/*/repository.go`)
- Data access via `pgxpool.Pool` with context-backed queries
- All queries use parameterized `$1`, `$2` placeholders (never string interpolation)
- Cursor-based pagination (`WHERE id > $1 ORDER BY id LIMIT $2`)
- Transaction management with `defer tx.Rollback(ctx)` safety pattern
- Interface-based for testability with mocks

---

## Domain Modules

### Auth
```
POST /api/v1/auth/register   → Register new user + return tokens
POST /api/v1/auth/login      → Authenticate + return tokens
POST /api/v1/auth/refresh    → Rotate refresh token
POST /api/v1/auth/logout     → Revoke all refresh tokens
GET  /api/v1/auth/me         → Get current user profile
```

### Users
```
GET    /api/v1/users         → List users (cursor pagination)
GET    /api/v1/users/:id     → Get user by UUID
PUT    /api/v1/users/:id     → Update user
DELETE /api/v1/users/:id     → Soft-delete user
```

### Health
```
GET /health/live     → Liveness probe (always 200)
GET /health/ready    → Readiness probe (checks DB + Redis)
GET /health/startup  → Startup probe (defer ready)
```

---

## Key Design Decisions

### Why Fiber v3 (not v2 or net/http)
- v3 introduces `fiber.Ctx` as interface (not pointer) — cleaner API
- Built-in middleware: requestid, recover, limiter, CORS, healthcheck
- Zero-allocation router built on fasthttp
- Import path: `github.com/gofiber/fiber/v3`

### Why pgxpool (not database/sql + lib/pq)
- Native PostgreSQL protocol (no cgo)
- Connection pooling baked in with configurable health checks
- Batch operations (`pgx.Batch`) and COPY protocol for bulk
- Context cancellation support on every query

### Why Argon2id (not bcrypt/scrypt)
- Memory-hard algorithm resists GPU/ASIC attacks
- Configurable time/memory/threads parameters
- Side-channel resistant
- Industry standard for password hashing (OWASP recommended)

### Why zerolog (not logrus/slog)
- Zero-allocation JSON logging
- `Fatal()`, `Error()`, `Warn()`, `Info()`, `Debug()` levels
- Field-based structured logging with `Str()`, `Int()`, `Dur()`
- `ConsoleWriter` for development, JSON for production

### Why Repository Interface Pattern
- Enables mocking in tests without actual database
- Services depend on interfaces, not concrete implementations
- Easy to swap underlying storage (Postgres → CockroachDB, etc.)
- Defined in `service.go` alongside the service that uses it

### Cache-Aside Pattern
```
1. Check Redis: GET key → cache hit → return data
2. Cache miss → query PostgreSQL
3. Populate cache: SET key EX ttl
4. Return data to client
```
On Redis failure, circuit breaker marks it unhealthy and falls back to database directly, with automatic recovery loop.

### Cursor-Based Pagination (no OFFSET)
- `WHERE id > $1 ORDER BY id LIMIT $2`
- Stable across inserts (OFFSET skips new rows incorrectly)
- Consistent performance regardless of page depth
- Return `next_cursor` for the client to pass on subsequent request

### Token Rotation
- Access tokens: 15-minute expiry, sent via `Authorization: Bearer`
- Refresh tokens: 7-day expiry, SHA-256 hashed in DB, sent via request body
- Every refresh: old token is revoked, new token pair issued
- Prevents stolen refresh tokens from being reused

---

## Middleware Pipeline

```
Request
  │
  ▼
Recover          → Catches panics, logs stack trace, returns 500
  │
  ▼
RequestID        → Injects UUID v4 into context and response header
  │
  ▼
Logger           → Logs method, path, status, duration, body size, IP
  │
  ▼
Security Headers → CSP, HSTS, X-Frame-Options, X-Content-Type-Options
  │
  ▼
CORS             → Validates Origin against whitelist
  │
  ▼
Rate Limiter     → Sliding window via Redis (or in-memory fallback)
  │
  ▼
Metrics          → Prometheus histograms for duration, request/response size
  │
  ▼
Auth (JWT)       → Validates Bearer token, injects user_id/roles into context
  │
  ▼
Handler          → Domain-specific route handler
```

---

## Dependency Injection

Zero global variables. All dependencies wired explicitly in `cmd/api/main.go`:

```go
// Simplified wiring order:
cfg := config.Load()           → viper-based env config
logger := observability.New()  → zerolog logger
metrics := observability.New() → Prometheus metrics
tracer := observability.New()  → OTel tracer (no-op if disabled)
dbPool := database.New()       → pgxpool connection pool
redis := cache.New()           → Redis client with circuit breaker
userRepo := users.NewRepo()    → implements users.Repository interface
userSvc := users.NewService()  → accepts Repository interface
authSvc := auth.NewService()   → depends on userSvc
handler := users.NewHandler()  → depends on service
app := fiber.New()             → Fiber app instance
// Register middleware, routes, health checks
app.Listen()
```

---

## Observability Stack

| Concern | Tool | Endpoint / Output |
|---------|------|------------------|
| Logging | zerolog | stdout (JSON in prod, pretty in dev) |
| Metrics | Prometheus | `GET /metrics` (text format) |
| Tracing | OpenTelemetry | OTLP exporter to Jaeger/Tempo |
| Health | Custom | `GET /health/live`, `/ready`, `/startup` |

Every log entry includes: `timestamp`, `level`, `request_id`, `method`, `path`, `status_code`, `duration_ms`.

---

## Error Handling Convention

All API responses follow a consistent JSON envelope:

```json
// Success
{ "success": true, "data": { ... } }

// Error
{ "success": false, "error": { "code": "USER_NOT_FOUND", "message": "..." } }

// Paginated
{ "success": true, "data": [...], "meta": { "page": 1, "per_page": 20, "total_count": 42 } }
```

Error codes are SCREAMING_SNAKE_CASE with domain prefixes: `USER_NOT_FOUND`, `AUTH_TOKEN_EXPIRED`, `RATE_LIMITED`.
