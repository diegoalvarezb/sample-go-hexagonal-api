package kernel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/user/boilerplate-api-go/internal/core"
	coreHttp "github.com/user/boilerplate-api-go/internal/core/adapters/inbound/http"
	coreHandlers "github.com/user/boilerplate-api-go/internal/core/adapters/inbound/http/handlers"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/config"
)

// HttpServer encapsulates an HTTP server based on Gin
type HttpServer struct {
	router      *gin.Engine
	httpServer  *http.Server
	httpConfig  *config.HTTPServerConfig
	logger      *logrus.Logger
	userHandler *coreHandlers.UserHandler
}

// NewHttpServer creates a new instance of the HTTP server
func NewHttpServer(
	logger *logrus.Logger,
	appConfig *config.Config,
	userHandler *coreHandlers.UserHandler,
) *HttpServer {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	server := &HttpServer{
		router:      router,
		httpConfig:  &appConfig.Server,
		logger:      logger,
		userHandler: userHandler,
	}

	server.SetupRoutes()

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", appConfig.Server.Port),
		Handler:      router,
		ReadTimeout:  appConfig.Server.ReadTimeout,
		WriteTimeout: appConfig.Server.WriteTimeout,
		IdleTimeout:  appConfig.Server.ShutdownTimeout,
	}

	server.httpServer = httpServer

	return server
}

// Start initiates the HTTP server
func (s *HttpServer) Start() error {
	s.logger.Infof("HTTP server started on port %s", s.httpConfig.Port)

	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("error starting server: %w", err)
	}

	return nil
}

// Shutdown stops the HTTP server in a controlled manner
func (s *HttpServer) Shutdown(ctx context.Context) error {
	s.logger.Info("Shutting down HTTP server...")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down server: %w", err)
	}

	s.logger.Info("HTTP server shut down successfully")

	return nil
}

func (s *HttpServer) SetupRoutes() {
	routerConfig := &coreHttp.RouterConfig{
		Router:      s.router,
		UserHandler: s.userHandler,
	}

	coreHttp.SetupRoutes(routerConfig)
}

// Run starts the server and handles graceful termination
func (s *HttpServer) Run() error {
	// Create a channel to listen for OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start the server in a goroutine
	go func() {
		if err := s.Start(); err != nil {
			s.logger.Errorf("Error starting server: %v", err)
		}
	}()

	// Block until we receive a signal
	sig := <-sigChan
	s.logger.Infof("Signal received: %s", sig)

	// Create a context with a timeout for the shutdown
	ctx, cancel := context.WithTimeout(context.Background(), s.httpConfig.ReadTimeout)
	defer cancel()

	// Attempt to gracefully shut down the server
	if err := s.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down server: %w", err)
	}

	return nil
}

// StartHTTPServer initializes and runs the server with dependency injection
func StartHTTPServer(logger *logrus.Logger) error {
	// Get the current working directory
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("error getting working directory: %w", err)
	}

	// Load configuration
	appConfig, err := config.LoadConfig(wd)
	if err != nil {
		return fmt.Errorf("error loading configuration: %w", err)
	}

	container, err := core.InitializeContainer(wd)
	if err != nil {
		return fmt.Errorf("error initializing dependencies: %w", err)
	}

	// Create server pasando la configuración completa
	server := NewHttpServer(
		logger,
		appConfig,
		container.UserHandler,
	)

	// Run server
	return server.Run()
}
