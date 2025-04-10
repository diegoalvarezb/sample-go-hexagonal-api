//go:generate wire
//go:build wireinject
// +build wireinject

package core

import (
	"github.com/google/wire"
	"github.com/user/boilerplate-api-go/internal/core/adapters/inbound/http/handlers"
	repositories "github.com/user/boilerplate-api-go/internal/core/adapters/outbound/db"
	"github.com/user/boilerplate-api-go/internal/core/application/ports/inbound"
	"github.com/user/boilerplate-api-go/internal/core/application/usecases"
	"github.com/user/boilerplate-api-go/internal/core/domain/ports"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/config"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/database"
)

// Container contiene todas las dependencias necesarias para la API
type Container struct {
	Config      *config.Config
	UserService *usecases.UserService
	UserHandler *handlers.UserHandler
}

// InitializeContainer inicializa todas las dependencias para la API
func InitializeContainer(configPath string) (*Container, error) {
	wire.Build(
		// Configuración
		config.LoadConfig,

		// Infraestructura
		database.NewPostgresClient,
		// cache.NewRedisClient,
		// queue.NewQueueClient,

		// Repositorios
		repositories.NewPostgresUserRepository,
		wire.Bind(new(ports.UserRepository), new(*repositories.PostgresUserRepository)),

		// Servicios de aplicación
		usecases.NewUserService,
		wire.Bind(new(inbound.UserService), new(*usecases.UserService)),

		// Controladores y middleware
		handlers.NewUserHandler,

		// Container
		wire.Struct(new(Container), "*"),
	)
	return nil, nil
}
