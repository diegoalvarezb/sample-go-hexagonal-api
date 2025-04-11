package kernel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core"
	coreHttp "bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/http"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/http/middleware"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/infrastructure/config"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// HttpServer encapsulates an HTTP server based on Gin
type HttpServer struct {
	router     *gin.Engine
	httpServer *http.Server
	httpConfig *config.HTTPServerConfig
	container  *core.Container
}

// NewHttpServer creates a new instance of the HTTP server
func NewHttpServer(container *core.Container) *HttpServer {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	server := &HttpServer{
		router:     router,
		httpConfig: &container.Config.Server,
		container:  container,
	}

	server.SetupRoutes()

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", container.Config.Server.Port),
		Handler:      router,
		ReadTimeout:  container.Config.Server.ReadTimeout,
		WriteTimeout: container.Config.Server.WriteTimeout,
		IdleTimeout:  container.Config.Server.ShutdownTimeout,
	}

	server.httpServer = httpServer

	return server
}

// Start initiates the HTTP server
func (s *HttpServer) Start() error {
	s.container.Logger.Infof("HTTP server started on port %s", s.httpConfig.Port)

	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("error starting server: %w", err)
	}

	return nil
}

// Shutdown stops the HTTP server in a controlled manner
func (s *HttpServer) Shutdown(ctx context.Context) error {
	s.container.Logger.Infof("Shutting down HTTP server...")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down server: %w", err)
	}

	s.container.Logger.Infof("HTTP server shut down successfully")

	return nil
}

func (s *HttpServer) SetupRoutes() {
	// Middleware global para logging
	s.router.Use(gin.Logger())
	s.router.Use(gin.Recovery())

	// Configuración de CORS
	s.router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Middleware para limitar peticiones por IP
	limiter := middleware.TokenBucketRateLimiter(10, 20)
	s.router.Use(limiter)

	// Health check
	s.router.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// Configure bounded context routes
	coreHttp.SetupRoutes(s.router, s.container.UserHandler)
}

// Run starts the server and handles graceful termination
func (s *HttpServer) Run() error {
	// Create a channel to listen for OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start the server in a goroutine
	go func() {
		if err := s.Start(); err != nil {
			s.container.Logger.Errorf("Error starting server: %v", err)
		}
	}()

	// Block until we receive a signal
	sig := <-sigChan
	s.container.Logger.Infof("Signal received: %s", sig)

	// Create a context with a timeout for the shutdown
	ctx, cancel := context.WithTimeout(context.Background(), s.httpConfig.ReadTimeout)
	defer cancel()

	// Attempt to gracefully shut down the server
	if err := s.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down server: %w", err)
	}

	return nil
}

// RunHTTPServer initializes and runs the server with dependency injection
func RunHTTPServer() error {
	// Get the current working directory
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("error getting working directory: %w", err)
	}

	// Initialize dependencies
	container, err := core.InitializeContainer(wd)
	if err != nil {
		return fmt.Errorf("error initializing dependencies: %w", err)
	}

	// Create server pasando la configuración completa
	server := NewHttpServer(container)

	// Run server
	return server.Run()
}
