package http

import (
	"net/http"
	"time"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/http/handlers"
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/http/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// RouterConfig contiene todas las dependencias necesarias para configurar las rutas
type RouterConfig struct {
	Router      *gin.Engine
	UserHandler *handlers.UserHandler
}

// SetupRoutes configura todas las rutas y middlewares globales del servidor HTTP
func SetupRoutes(cfg *RouterConfig) {
	// Middleware global para logging
	cfg.Router.Use(gin.Logger())
	cfg.Router.Use(gin.Recovery())

	// Configuración de CORS
	cfg.Router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Middleware para limitar peticiones por IP
	limiter := middleware.TokenBucketRateLimiter(10, 20)
	cfg.Router.Use(limiter)

	// Health check
	cfg.Router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// Rutas de la API
	api := cfg.Router.Group("/api/v1")
	{
		// Rutas públicas para autenticación
		// auth := api.Group("/auth")
		// {
		// 	//
		// }

		// Rutas protegidas para gestión de usuarios
		users := api.Group("/users")
		// users.Use(cfg.AuthMiddleware.RequireAuth())
		{
			users.GET("/", cfg.UserHandler.ListUsers)
			users.POST("/", cfg.UserHandler.Register)
			users.GET("/:id", cfg.UserHandler.GetUser)
			users.PUT("/:id", cfg.UserHandler.UpdateUser)
			users.DELETE("/:id", cfg.UserHandler.DeleteUser)
		}
	}
}
