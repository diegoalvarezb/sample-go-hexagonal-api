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
├── cmd                  # Application entry points
│   ├── http             # HTTP/REST API server
│   └── cli              # Command-line interface
├── internal             # Private application code
│   └── core             # Application core
│       ├── domain       # Domain layer (business rules)
│       │   ├── entities # Domain entities
│       │   ├── ports    # Domain ports (interfaces)
│       │   └── services # Domain services
│       ├── application  # Application layer (use cases)
│       │   ├── dtos     # Data transfer objects
│       │   ├── ports    # Application ports (interfaces)
│       │   └── usecases # Use cases
│       ├── adapters     # Adapters for external interfaces
│       │   ├── inbound  # Inbound adapters (HTTP, CLI)
│       │   └── outbound # Outbound adapters (DB, cache, etc.)
│       └── infrastructure # Infrastructure layer
│           ├── cache    # Cache implementation (Redis)
│           ├── config   # Application configuration
│           ├── database # Database connection
│           ├── kernel   # System kernel (HTTP/CLI setup)
│           └── logger   # Logging system
├── migrations           # Database migrations
├── scripts              # Utility scripts for development
└── .air.toml            # Configuration for hot-reload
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
git clone https://github.com/user/boilerplate-api-go.git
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

### Development Mode with Hot Reload

To start the application in development mode with automatic reload:

```bash
# HTTP server only
./scripts/dev.sh http

# CLI only
./scripts/dev.sh cli

# Both components
./scripts/dev.sh all
```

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

This means you can work on both the HTTP API and CLI simultaneously with code changes reflected immediately.

#### Getting Started

1. Clone the repository:
```bash
git clone https://github.com/user/boilerplate-api-go.git
cd boilerplate-api-go
```

2. Copy the environment file:
```bash
cp app.env.example app.env
```

3. Start the development environment:
```bash
# Using the helper script (recommended)
./scripts/docker-dev.sh start

# Or directly with docker compose
docker compose up
```

4. Your application is now running at http://localhost:8080 with hot-reload enabled!

#### Using the Development Helper Script

The project includes a helper script that simplifies common development tasks:

```bash
# Start development environment
./scripts/docker-dev.sh start

# Start in background
./scripts/docker-dev.sh start -d

# Restart all services
./scripts/docker-dev.sh restart

# Stop all services
./scripts/docker-dev.sh stop

# Rebuild containers and start
./scripts/docker-dev.sh rebuild

# View logs (all services)
./scripts/docker-dev.sh logs

# View logs for a specific service
./scripts/docker-dev.sh logs app
./scripts/docker-dev.sh logs postgres

# Run CLI commands
./scripts/docker-dev.sh cli version
./scripts/docker-dev.sh cli status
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
