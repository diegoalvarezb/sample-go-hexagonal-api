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

## Getting Started

### Requirements

- Go 1.21 or higher
- PostgreSQL
- Redis
- Development tools (optional):
  - [Air](https://github.com/air-verse/air) (for hot-reload)
  - [golangci-lint](https://golangci-lint.run/) (for linting)
  - [Wire](https://github.com/google/wire) (for dependency injection)
  - [Docker](https://www.docker.com/) and [Docker Compose](https://docs.docker.com/compose/) (for containerization)

### Installation

1. Clone the repository:

```bash
git clone https://github.com/username/boilerplate-api-go.git
cd boilerplate-api-go
```

2. Install dependencies:

```bash
go mod download
```

3. Copy the environment file:

```bash
cp app.env.example app.env
```

### Development Environment with Docker

This project uses Docker and Air for a smooth development experience with hot-reload capabilities.

#### Prerequisites

- [Docker](https://www.docker.com/products/docker-desktop/) and Docker Compose
- Docker Desktop must be running

> **Note**: This project requires Go 1.21 or higher. The Docker configuration uses Go 1.24. If you're developing locally without Docker, make sure your Go version is compatible.

#### Starting the Development Environment

1. Start all services:
```bash
docker compose up -d
```

2. Your application is now running with hot-reload enabled

#### Available Services

- API:
  - HTTP: http://boilerplate-api-go.test:8080
  - HTTPS: https://boilerplate-api-go.test:8443
- PostgreSQL: localhost:5432
- Redis: localhost:6379

#### HTTPS Support

The boilerplate includes support for both HTTP and HTTPS:

- **HTTP Access**: The API is accessible via HTTP on port 8080 (recommended for development)
- **HTTPS Access**: The API is also accessible via HTTPS on port 8443 (for testing HTTPS features)
- **No Automatic Redirects**: Both HTTP and HTTPS endpoints work independently
- **Custom Domain**: You can access the API using the domain `boilerplate-api-go.test` (requires adding to your hosts file)

For local development, using HTTP (port 8080) is simpler as it avoids browser security warnings related to self-signed certificates.

> **Note**: For production, replace the self-signed certificates with valid SSL certificates from a trusted Certificate Authority.

#### Nginx Configuration

The application uses Nginx as a reverse proxy with the following features:

- **Reverse Proxy**: Routes requests to the Go application
- **Dual Protocol Support**: Both HTTP and HTTPS available
- **Development Optimized**: Cache disabled for easier debugging
- **Health Check Endpoint**: Available at `/health` for monitoring

To modify the Nginx configuration, edit `docker/nginx/nginx.conf` and restart the containers.

#### Common Docker Commands

```bash
# Start in background mode
docker compose up -d

# Stop all services
docker compose down

# Stop and remove volumes (clean everything)
docker compose down -v

# Rebuild and start containers
docker compose up --build -d

# View logs from all services
docker compose logs -f

# View logs of a specific service
docker compose logs -f app
docker compose logs -f postgres

# Run a shell in the container
docker compose exec app /bin/sh

# Run the CLI inside the container
docker compose exec app /app/bin/cli version

# Check status of services
docker compose ps

# Inspect network connections
docker network inspect boilerplate-api-network

# Clean up Docker resources
docker system prune -a

# Clean up unused images
docker image prune -a

# Clean up build cache
docker builder prune -f

# View Docker disk usage
docker system df

# Monitor resource usage
docker stats
```

### Building

To build the application manually:

```bash
./scripts/build.sh
```

This generates binaries in the `bin/` directory:
- `bin/http`: HTTP/API server
- `bin/cli`: Command-line interface

## Architecture

The project follows Clean Architecture and Domain-Driven Design principles:

1. **Domain Layer**: Business entities and domain rules
2. **Application Layer**: Use cases and application logic
3. **Adapters Layer**: Interface adapters
4. **Infrastructure Layer**: Frameworks and tools

### Project Structure

```
.
├── cmd                        # Application entry points
│   ├── http                   # HTTP/REST API server
│   └── cli                    # Command-line interface
├── internal                   # Private application code
│   └── core                   # Application main Bounded Context
│       ├── domain             # Business entities and rules
│       │   └── ports          # Outbound domain ports
│       │       └── outbound   # Output ports (repositories)
│       ├── application        # Use cases and ports
│       │   └── ports          # Interface definitions
│       │       ├── inbound    # Input ports (HTTP handlers, CLI commands)
│       │       └── outbound   # Output ports (external services, application services)
│       ├── adapters           # Interface adapters
│       │   ├── inbound        # HTTP handlers, CLI commands implementation
│       │   └── outbound       # Database repositories, cache, external APIs
│       └── infrastructure     # External interfaces
├── migrations                 # Database migrations
├── scripts                    # Automation scripts
└── docker                     # Docker configuration
```

### Dependency Injection

This project uses [Wire](https://github.com/google/wire) for dependency injection:

```bash
cd internal/core && go run github.com/google/wire/cmd/wire
```

## Development Guide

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

## Future Enhancements

### Production Configuration
- Implement production-specific configurations and optimizations
- Enhance security for production deployments
- Configure valid SSL certificates for production environments
- Set up backup and recovery strategies

### Database Model Relationships
- Add support for One-to-Many and Many-to-Many entity relationships
- Implement complex queries with joins
- Optimize query performance and index structures
- Add soft delete functionality for main entities

## License

MIT
