package http

import (
	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/http/handlers"
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all HTTP routes and global middlewares
func SetupRoutes(router *gin.Engine, userHandler *handlers.UserHandler) {
	api := router.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.GET("/", userHandler.ListUsers)
			users.POST("/", userHandler.Register)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}
}
