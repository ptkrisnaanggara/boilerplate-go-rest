# Go API Boilerplate

Production-ready Go REST API boilerplate with clean architecture, best-practice security, and comprehensive error handling.

## Architecture Highlights

### Security
- Constant-time API key comparison (prevents timing attacks)
- Security headers (HSTS, CSP, X-Frame-Options, etc.)
- JWT with refresh token rotation and Redis-based blacklisting
- Request body size limiting
- Input validation with structured error responses
- Multi-stage Docker build with non-root user (`scratch` image)
- No secrets in code, validated config loading

### Error Handling
- Custom `AppError` type with error codes, HTTP status, and field-level validation errors
- Centralized error handler middleware
- Error wrapping with `errors.Is`/`errors.As` support
- Panic recovery with stack trace logging
- Fail-open pattern for non-critical services (Redis rate limiter)

### Observability
- Structured logging with Go 1.21+ `log/slog` (JSON in production, text in dev)
- Request ID propagation (auto-generated or from `X-Request-Id` header)
- Context-aware logging (request_id, user_id in every log line)
- HTTP request logging with latency, status, client IP
- Health check endpoint with dependency status (DB, Redis)

### Performance & Reliability
- Graceful shutdown with configurable timeout
- Connection pooling (PostgreSQL, Redis)
- Sliding window rate limiter (Redis sorted sets)
- Request timeout middleware
- Database transaction helper with automatic rollback

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Framework | Gin |
| ORM | GORM + PostgreSQL |
| Cache/Rate Limit | Redis (go-redis) |
| Queue | RabbitMQ (amqp091-go) |
| Auth | JWT (access + refresh tokens) |
| RBAC | Casbin |
| Config | Struct-based with env validation |
| Logging | log/slog (structured) |
| Docs | Swagger (swaggo) |
| Deploy | Docker (multi-stage) + K8s + GitLab CI/CD |

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL 16+
- Redis 7+
- RabbitMQ (optional)

### Quick Start

```bash
# Clone and enter
git clone <repo-url> && cd boilerplate-go-rest

# Copy and configure environment
cp .env.example .env
# Edit .env with your values (especially JWT_SECRET, PG_*, REDIS_*)

# Install dependencies
go mod tidy

# Start infrastructure with Docker Compose
docker compose up -d postgres redis

# Run migrations
make migrate

# Start with hot reload
make run
```

### Docker (Full Stack)

```bash
docker compose up -d
```

## Project Structure

```
.
├── main.go                        # Entry point + Swagger annotations
├── bootstrap/main.go              # App init, router setup, graceful shutdown
├── config/
│   ├── config.go                  # Struct-based config with validation
│   └── casbin_model.conf          # RBAC policy model
├── facades/
│   ├── database.go                # PostgreSQL singleton (GORM)
│   └── redis.go                   # Redis singleton
├── routes/web.go                  # Route registration (public/protected/internal)
├── cmd/
│   ├── migrate.go                 # Migration CLI commands
│   └── seeder.go                  # Seeder CLI commands
├── app/
│   ├── apperror/errors.go         # Custom error types + constructors
│   ├── logger/logger.go           # Structured logging (slog)
│   ├── casts/jwt_claims.go        # JWT claims parsing
│   ├── controllers/controller.go  # HTTP handlers (health, profile)
│   ├── database/
│   │   ├── migration_manager.go   # SQL migration engine
│   │   ├── seeder_manager.go      # Seeder engine
│   │   └── migrations/*.sql       # Migration files
│   ├── helpers/
│   │   ├── response_helper.go     # API responses + pagination + validation
│   │   ├── database_helper.go     # Transaction helper + pagination scope
│   │   ├── amqp_helper.go         # RabbitMQ publisher
│   │   ├── elastic_helper.go      # ElasticSearch log shipping
│   │   ├── env_helper.go          # Environment variable helpers
│   │   ├── hash_helper.go         # bcrypt password hashing
│   │   ├── json_helper.go         # JSON marshal helper
│   │   └── reference_helper.go    # UUID + time helpers
│   ├── middleware/
│   │   ├── middleware.go          # Core middleware stack
│   │   └── auth_middleware.go     # JWT auth + RBAC + token blacklist
│   ├── models/
│   │   ├── base.go                # BaseModel with timestamps
│   │   └── user.go                # Sample User model
│   ├── requests/auth_request.go   # Request DTOs
│   ├── responses/auth_response.go # Response DTOs
│   └── services/jwt_service.go    # JWT service (token pair, refresh, revoke)
├── deploy/                        # Environment configs (beta, prod)
├── docs/docs.go                   # Swagger auto-generated
├── k8s/template-gke.yaml          # K8s manifests (Deployment, HPA, Service, PDB)
├── Dockerfile                     # Multi-stage build (scratch, non-root)
├── docker-compose.yml             # Local dev (app + Postgres + Redis)
├── .gitlab-ci.yml                 # CI/CD pipeline
├── Makefile                       # Dev commands
└── .air.toml                      # Hot reload config
```

## Middleware Stack (Order)

```
1. RecoveryMiddleware      → Panic recovery with stack trace
2. RequestIDMiddleware     → X-Request-Id generation/propagation
3. SecureHeadersMiddleware → Security headers (HSTS, CSP, etc.)
4. LoggerMiddleware        → Structured HTTP request logging
5. ErrorHandlerMiddleware  → Centralized error handling
6. CORS                    → Cross-origin resource sharing
7. RateLimiterMiddleware   → Sliding window rate limiting
8. BodySizeLimitMiddleware → Request body size cap (10MB)
```

## CLI Commands

```bash
# Migrations
go run . make:migration create_posts_table
go run . migrate:all
go run . rollback:batch
go run . rollback:all
go run . migrate:fresh

# Seeders
go run . make:seeder --name UserSeeder
go run . db:seed
go run . rollback:seeder
```

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/` | None | Hello world |
| GET | `/health` | None | Health check (DB + Redis status) |
| GET | `/swagger/*` | None | Swagger docs |
| GET | `/api/v1/profile` | JWT | User profile |

### Error Response Format

```json
{
  "status": 422,
  "code": "VALIDATION_ERROR",
  "message": "email is required",
  "fields": {
    "email": "email is required",
    "password": "password must be at least 6 characters"
  }
}
```

### Authentication Headers

```
X-API-Key: <your-api-key>
X-Correlation-Id: <uuid>
X-Transmission-Date-Time: <ISO8601>
Authorization: Bearer <jwt-token>
```

## Development

```bash
make run      # Hot reload (air)
make build    # Build binary
make test     # Run tests
make swag     # Generate Swagger docs
make fmt      # Format code
make tidy     # Tidy modules
make migrate  # Run all migrations
make seed     # Run all seeders
make fresh    # Reset DB + re-migrate
```

## Deployment

- **Dockerfile**: Multi-stage build → `scratch` image (~15MB), non-root user
- **docker-compose.yml**: Local dev with Postgres 16 + Redis 7
- **k8s/template-gke.yaml**: GKE deployment with HPA, PDB, health probes
- **.gitlab-ci.yml**: Build → Beta (manual) → Production (tag-based, manual)

## License

MIT
