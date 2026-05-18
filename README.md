# Go API Boilerplate

Clean architecture Go REST API boilerplate with production-ready infrastructure.

## Tech Stack

- **Framework**: Gin
- **ORM**: GORM + PostgreSQL
- **Cache**: Redis (rate limiting)
- **Queue**: RabbitMQ
- **Auth**: JWT + Casbin RBAC
- **Docs**: Swagger (swaggo)
- **Deploy**: Docker + Kubernetes (GKE) + GitLab CI/CD

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL 16+
- Redis 7+
- RabbitMQ (optional)

### Quick Start

```bash
# Clone the repo
git clone <repo-url> && cd boilerplate-go-rest

# Copy environment file
cp .env.example .env

# Install dependencies
go mod tidy

# Start with Docker Compose
docker compose up -d

# Or run locally with hot reload
make run
```

### Using Docker Compose

```bash
docker compose up -d    # Start all services
docker compose down     # Stop all services
```

## Project Structure

```
.
├── main.go                    # Entry point
├── bootstrap/                 # App initialization (CLI + web server)
├── cmd/                       # CLI commands (migrate, seed)
├── config/                    # Configuration files (Casbin model)
├── facades/                   # Singleton connections (DB, Redis)
├── routes/                    # Route registration
├── app/
│   ├── casts/                 # Type casting (JWT claims)
│   ├── controllers/           # HTTP handlers
│   ├── database/
│   │   ├── migrations/        # SQL migration files
│   │   └── seeders/           # Database seeders
│   ├── helpers/               # Utility functions
│   ├── middleware/            # HTTP middleware
│   ├── models/                # GORM models
│   ├── requests/              # Request DTOs
│   ├── responses/             # Response DTOs
│   └── services/              # Business logic
├── deploy/                    # Environment configs
├── docs/                      # Swagger docs
├── k8s/                       # Kubernetes manifests
├── resources/templates/       # Template files
└── storage/                   # File storage
```

## CLI Commands

```bash
# Migrations
go run . make:migration create_posts_table   # Generate migration
go run . migrate:all                          # Run all pending migrations
go run . rollback:batch                       # Rollback last batch
go run . rollback:all                         # Rollback everything
go run . migrate:fresh                        # Reset and re-run all

# Seeders
go run . make:seeder --name UserSeeder       # Generate seeder
go run . db:seed                              # Run all seeders
go run . rollback:seeder                      # Rollback last seeder batch
```

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/` | None | Hello world |
| GET | `/health` | None | Health check |
| GET | `/swagger/*` | None | Swagger docs |
| GET | `/api/v1/profile` | JWT | User profile |

### Authentication

Protected routes require:
- `X-API-Key` header
- `X-Correlation-Id` header
- `X-Transmission-Date-Time` header
- `Authorization: Bearer <token>` (for JWT-protected routes)

## Development

```bash
make run      # Start with hot reload (air)
make build    # Build binary
make test     # Run tests
make swag     # Generate Swagger docs
make fmt      # Format code
make tidy     # Tidy modules
```

## Deployment

The project includes:
- **Dockerfile** for containerization
- **docker-compose.yml** for local development
- **k8s/template-gke.yaml** for GKE deployment (Deployment, HPA, Service, PDB)
- **.gitlab-ci.yml** for CI/CD pipeline (build, beta, production)

## License

MIT
