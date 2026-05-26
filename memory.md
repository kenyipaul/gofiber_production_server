# Memory

## Project Context

This file records the project's architectural decisions, conventions, and ongoing context for maintaining consistency across AI-assisted development sessions.

---

## Active Decisions

### ADR-001: Fiber v3 over v2
- **Status**: Accepted
- **Context**: The spec initially called for Fiber v2 but user explicitly requested v3.
- **Consequence**: All middleware imports use `/v3`, `fiber.Ctx` is an interface (not pointer), CORS uses `[]string`, limiter uses `fiber.Storage`.
- **File**: `go.mod` requires `github.com/gofiber/fiber/v3 v3.3.0`

### ADR-002: Repository Interface in service.go not repository.go
- **Status**: Accepted
- **Context**: The `Repository` interface is defined alongside the `Service` that consumes it, not in the file with the PostgreSQL implementation.
- **Rationale**: This follows the dependency inversion principle — the high-level service defines the contract, the low-level repository fulfills it. It also prevents circular imports and makes the interface discoverable from the consumer side.
- **File**: `internal/domain/users/service.go`

### ADR-003: Circuit Breaker on Redis (not fail-hard)
- **Status**: Accepted
- **Context**: If Redis goes down, the application should continue serving requests without caching.
- **Consequence**: `cache.Client.markUnhealthy()` sets `healthy=false`, all cache operations return misses, the application falls back to direct database queries. A background goroutine retries every 30 seconds.
- **File**: `internal/cache/redis.go`

### ADR-004: Argon2id Password Hashing
- **Status**: Accepted
- **Context**: OWASP-recommended memory-hard algorithm for password storage.
- **Parameters**: `time=1`, `memory=64*1024 KB`, `threads=4`, `keyLen=32`
- **Storage format**: `$argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>` (6 parts split by `$`)
- **File**: `internal/domain/users/service.go`

### ADR-005: Cursor-Based Pagination
- **Status**: Accepted
- **Context**: Traditional `OFFSET/LIMIT` pagination becomes expensive and unstable with large datasets.
- **Consequence**: All list endpoints use cursor-based pagination with `WHERE id > $1 ORDER BY id LIMIT $2`.
- **File**: `internal/domain/users/repository.go`

### ADR-006: Token Rotation for Refresh Tokens
- **Status**: Accepted
- **Context**: Each refresh token can only be used once. When a new access token is requested, the old refresh token is revoked and a new one is issued.
- **Rationale**: Limits the window for stolen refresh token exploitation.
- **File**: `internal/domain/auth/service.go`

---

## Code Patterns (Do Not Deviate)

### Handler Pattern
```go
func (h *Handler) Action(c fiber.Ctx) error {
    var req RequestDTO
    if err := c.Bind().Body(&req); err != nil {
        return c.Status(400).JSON(apperrors.ErrorResponse(...))
    }
    result, err := h.service.Method(c.Context(), &req)
    if err != nil {
        // map domain error to HTTP response
    }
    return c.Status(200).JSON(apperrors.SuccessResponse(result))
}
```

### Service Pattern
```go
func (s *Service) Method(ctx context.Context, req *Request) (*Response, error) {
    // Cache-aside
    var cached Response
    found, _ := s.cache.Get(ctx, key, &cached)
    if found { return &cached, nil }

    // Business logic
    data, err := s.repo.SomeMethod(ctx, ...)
    if err != nil { return nil, err }

    // Populate cache
    s.cache.Set(ctx, key, data, ttl)

    return data, nil
}
```

### Repository Pattern
```go
func (r *PostgresRepository) Method(ctx context.Context, ...) (*Model, error) {
    query := `SELECT ... FROM table WHERE id = $1`
    model := &Model{}
    err := r.pool.QueryRow(ctx, query, arg).Scan(&model.Field, ...)
    if err != nil {
        if err == pgx.ErrNoRows { return nil, fmt.Errorf("not found") }
        return nil, fmt.Errorf("operation failed: %w", err)
    }
    return model, nil
}
```

---

## Common Pitfalls

| Pitfall | Correct Approach |
|---------|-----------------|
| Using `*fiber.Ctx` (v2 style) | Use `fiber.Ctx` (interface, no pointer) |
| String interpolation in SQL queries | Use `$1`, `$2` parameterized placeholders |
| OFFSET pagination | Use cursor-based: `WHERE id > $1 ORDER BY id LIMIT $2` |
| Global variables for DB/cache pools | Constructor injection via struct fields |
| Direct struct embedding of `pgxpool.Pool` | Use `Pool` struct wrapper with health methods |
| Storing refresh tokens as plaintext | SHA-256 hash before storage |
| `fmt.Sscanf` on password hashes with `$` | `strings.Split(hash, "$")` → 6 parts |
| Using `c.QueryInt()` (v2) | Parse manually: `strconv.Atoi(c.Query("limit"))` |

---

## Session History

- **2026-05-26**: Initial project generation. Full Go production server built with Fiber v3, PostgreSQL, Redis, JWT auth, RBAC, rate limiting, observability stack, Kubernetes deployment, OpenAPI docs.
- **2026-05-26**: Repository pattern refactored from concrete type to interface for testability. Password hash parsing fixed (6 parts, not 7). All tests passing with race detector.
- **2026-05-26**: Documentation gap closed — ARCHITECTURE.md, getting-started.md, AGENT.md, memory.md created. Git repo initialized and all 56 files committed.

---

## Upcoming / Known Gaps

- [ ] Swagger UI endpoint (`/api/docs`) — requires `swaggo/fiber-swagger` annotation setup
- [ ] Email sending handler in queue worker
- [ ] Admin user seeding via seed script (needs proper Argon2 hash generation)
- [ ] Integration test suite (requires testcontainers Docker setup)
- [ ] CI/CD pipeline config (GitHub Actions / GitLab CI)
- [ ] Rate limit per-endpoint categories (auth/public/authed/admin) — currently all use public limit
- [ ] Certificate setup for K8s ingress (cert-manager)
- [ ] Pre-commit hooks (golangci-lint, go vet)
