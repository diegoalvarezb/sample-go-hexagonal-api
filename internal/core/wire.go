//go:generate wire
//go:build wireinject
// +build wireinject

package core

import (
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/cli"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/http/handlers"
	repositories "bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/outbound/db"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/application/ports/inbound"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/application/usecases"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/domain/ports"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/cache"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/config"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/database"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/logger"
	"github.com/go-redis/redis/v8"
	"github.com/google/wire"
	"github.com/jmoiron/sqlx"
)

// Container contains all the dependencies needed for the API
type Container struct {
	// Configuration
	Config *config.Config
	Logger logger.Logger
	DB     *sqlx.DB
	Redis  *redis.Client

	// Repositories
	UserRepository ports.UserRepository

	// Services
	UserService inbound.UserService

	// Handlers
	UserHandler *handlers.UserHandler

	// Commands
	CliVersionCommand cli.VersionCommand
	CliStatusCommand  cli.StatusCommand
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
