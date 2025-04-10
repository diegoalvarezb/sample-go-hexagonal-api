//go:generate wire
//go:build wireinject
// +build wireinject

package core

import (
	"github.com/go-redis/redis/v8"
	"github.com/google/wire"
	"github.com/jmoiron/sqlx"
	"github.com/user/boilerplate-api-go/internal/core/adapters/inbound/cli"
	"github.com/user/boilerplate-api-go/internal/core/adapters/inbound/http/handlers"
	repositories "github.com/user/boilerplate-api-go/internal/core/adapters/outbound/db"
	"github.com/user/boilerplate-api-go/internal/core/application/ports/inbound"
	"github.com/user/boilerplate-api-go/internal/core/application/usecases"
	"github.com/user/boilerplate-api-go/internal/core/domain/ports"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/cache"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/config"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/database"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/logger"
)

// Container contains all the dependencies needed for the API
type Container struct {
	// Configuration
	Config      *config.Config
	Logger      logger.Logger
	DB          *sqlx.DB
	RedisClient *redis.Client

	// Repositories
	UserRepository ports.UserRepository

	// Services
	UserService inbound.UserService

	// Handlers
	UserHandler *handlers.UserHandler

	// Commands
	VersionCmd cli.VersionCommand
	StatusCmd  cli.StatusCommand
}

// Configuration and infrastructure
var infraestructureSet = wire.NewSet(
	config.LoadConfig,
	logger.NewLogger,
	database.NewPostgresClient,
	cache.NewRedisClient,
	// queue.NewQueueClient,
)

// Repositories
var repositorySet = wire.NewSet(
	repositories.NewPostgresUserRepository,
	wire.Bind(new(ports.UserRepository), new(*repositories.PostgresUserRepository)),
)

// Services
var serviceSet = wire.NewSet(
	usecases.NewUserService,
	wire.Bind(new(inbound.UserService), new(*usecases.UserService)),
)

// Handlers and middleware
var handlerSet = wire.NewSet(
	handlers.NewUserHandler,
)

// Commands
var cliCommandSet = wire.NewSet(
	cli.NewVersionCommand,
	cli.NewStatusCommand,
)

// InitializeContainer inicializa todas las dependencias para la API
func InitializeContainer(configPath string) (*Container, error) {
	wire.Build(
		infraestructureSet,
		repositorySet,
		serviceSet,
		handlerSet,
		cliCommandSet,
		wire.Struct(new(Container), "*"),
	)
	return nil, nil
}
