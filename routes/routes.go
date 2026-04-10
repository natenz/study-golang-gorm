package routes

import (
	"go-gin-postgres/handlers"

	"go-gin-postgres/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
// public
	r.POST("/login", handlers.Login)
	r.POST("/users", handlers.CreateUser)

	// protected
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())

	auth.GET("/users", handlers.GetUsers)
	auth.PUT("/users/:id", handlers.UpdateUser)
	auth.DELETE("/users/:id", handlers.DeleteUser)
}