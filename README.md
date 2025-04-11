# Go API Boilerplate

This project is a boilerplate for a REST API implemented in Go, following the principles of Clean Architecture and Domain-Driven Design (DDD).

## Features

- **Clean Architecture with DDD**: Clear separation of responsibilities in layers (domain, application, adapters, infrastructure)
- **High Performance**: Designed for maximum efficiency and scalability
- **PostgreSQL**: Support for PostgreSQL relational database
- **Redis**: Cache implementation and token management
- **Middleware**: Includes rate limiting, JWT authentication
- **Asynchronous Tasks**: Queue system with Asynq for background processing
- **Dependency Injection**: Dependency management and organization
- **Traceability**: Structured logging and error handling

## Project Structure

```
.
├── cmd                      # Application entry points
│   ├── http                 # HTTP/REST API server with main routing and middleware
│   └── cli                  # Command-line interface for admin tasks and utilities
├── internal                 # Private application code
│   └── core                 # Application core following Clean Architecture
│       ├── domain           # Business entities, value objects, and domain services
│       │   └── ports        # Outbound domain ports
│       ├── application      # Use cases and business logic
│       │   └── ports        # Interface definitions
│       │       ├── inbound  # Input ports (HTTP handlers, CLI commands)
│       │       └── outbound # Output ports (repositories, external services)
│       ├── adapters         # Implementation of ports
│       │   ├── inbound      # HTTP handlers, CLI commands implementation
│       │   └── outbound     # Database repositories, cache, external APIs
│       └── infrastructure   # Technical concerns (DB, cache, logging, config)
├── migrations               # Database schema migrations and seed data
├── scripts                  # Build, deployment, and development automation
└── .air.toml                # Hot-reload configuration for development
```

## Requirements

- Go 1.20 or higher
- PostgreSQL
- Redis
- Development tools (optional):
  - [Air](https://github.com/air-verse/air) (for hot-reload)
  - [golangci-lint](https://golangci-lint.run/) (for linting)
  - [Wire](https://github.com/google/wire) (for dependency injection)
  - [Docker](https://www.docker.com/) and [Docker Compose](https://docs.docker.com/compose/) (for containerization)

## Installation

1. Clone the repository:

```bash
git clone https://bitbucket.org/diegoalvarezb/boilerplate-api-go.git
cd boilerplate-api-go
```

2. Install dependencies:

```bash
go mod download
```

3. Copy the `app.env.example` file to `app.env` and configure environment variables:

```bash
cp app.env.example app.env
```

## Development

### Building

To build the application:

```bash
./scripts/build.sh
```

This will generate binaries in the `bin/` directory:
- `bin/http`: HTTP/API server
- `bin/cli`: Command-line interface

### Testing

To run tests:

```bash
# Run all tests
./scripts/test.sh

# Run tests for a specific package
./scripts/test.sh ./internal/core/domain/...
```

This script:
- Runs tests with race condition detection
- Generates a coverage report
- Runs golangci-lint for static analysis

### Development Environment with Docker

This project uses Docker and Air for a smooth development experience with hot-reload capabilities. Any code changes you make will automatically rebuild and restart the application.

#### Prerequisites

- [Docker](https://www.docker.com/products/docker-desktop/) and Docker Compose
- Docker Desktop must be running

> **Note on Go versions**: This project requires Go 1.21 or higher. The Docker configuration uses Go 1.24, which is specified in the Dockerfile. If you're developing locally without Docker, make sure your Go version is compatible with what's specified in go.mod.

#### Hot-Reload Features

The Docker development environment includes hot-reload for both components:

- **HTTP Server**: Changes to HTTP server code will automatically rebuild and restart the server
- **CLI Tool**: Changes to CLI code will automatically rebuild the CLI binary

#### Getting Started

1. Clone the repository:
```bash
git clone https://bitbucket.org/diegoalvarezb/boilerplate-api-go.git
cd boilerplate-api-go
```

2. Copy the environment file:
```bash
cp app.env.example app.env
```

3. Start the development environment:
```bash
# Start all services
docker compose up

# Start in background (detached mode)
docker compose up -d
```

4. Your application is now running at http://localhost:8080 with hot-reload enabled!

#### Common Docker Commands for Development

Here are useful Docker Compose commands for development and maintenance:

```bash
# Start all services
docker compose up

# Start in background (detached mode)
docker compose up -d

# Stop all services
docker compose down

# Stop and remove volumes (clean everything)
docker compose down -v

# Restart services
docker compose restart

# Rebuild containers and start
docker compose up --build

# View logs from all services
docker compose logs -f

# View logs of a specific service
docker compose logs -f app
docker compose logs -f postgres

# Run a one-off command in the app container
docker compose exec app /bin/sh

# Run the CLI inside the container
docker compose exec app /app/bin/cli version
docker compose exec app /app/bin/cli status

# Check status of services
docker compose ps

# Scale a specific service (if needed)
docker compose up -d --scale service_name=3

# Inspect network connections
docker network inspect boilerplate-api-network

# Check Docker resource usage
docker system df

# Check resource usage
docker stats
```

#### Available Services

- API: http://localhost:8080
- PostgreSQL: localhost:5432
- Redis: localhost:6379
- PgAdmin: http://localhost:5050 (email: admin@admin.com, password: admin)

### Database Migrations

To manage database migrations:

```bash
# Create a new migration
./scripts/migrations.sh create migration_name

# Apply all pending migrations
./scripts/migrations.sh up

# Revert the last migration
./scripts/migrations.sh down

# Check migrations status
./scripts/migrations.sh status
```

## Running

### HTTP Server

To start the HTTP server:

```bash
# Using go run
go run cmd/http/main.go

# Using the compiled binary
./bin/http
```

### CLI

The CLI provides commands to interact with the application:

```bash
# View version
./bin/cli version

# Check services status (DB, Redis, logs)
./bin/cli status
```

## Architecture

The project follows the principles of Clean Architecture and Domain-Driven Design:

1. **Domain Layer**: Contains business entities and domain rules.
2. **Application Layer**: Implements application use cases.
3. **Adapters Layer**: Converts data between the application layer and external services.
4. **Infrastructure Layer**: Provides concrete implementations and configuration.

### Dependency Injection

The project uses [Wire](https://github.com/google/wire) for dependency injection. To regenerate Wire files after changes:

```bash
cd internal/core && go run github.com/google/wire/cmd/wire
```

## Adding New Features

### Adding a New CLI Command

1. Create a new file in `internal/core/adapters/inbound/cli/`
2. Implement the command using Cobra
3. Register the command in `internal/core/wire.go`
4. Regenerate wire_gen.go

### Adding a New HTTP Endpoint

1. Create the controller in `internal/core/adapters/inbound/http/handlers/`
2. Register the route in `internal/core/adapters/inbound/http/router.go`
3. Implement the use case in `internal/core/application/usecases/`

### Adding a New Entity

1. Define the entity in `internal/core/domain/entities/`
2. Define the repository interface in `internal/core/domain/ports/`
3. Implement the repository in `internal/core/adapters/outbound/db/`
4. Create DTOs in `internal/core/application/dtos/`
5. Implement use cases in `internal/core/application/usecases/`

## License

MIT
