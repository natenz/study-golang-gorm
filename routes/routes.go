package routes

import (
	"go-gin-postgres/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
    r.GET("/users", handlers.GetUsers)
    r.POST("/users", handlers.CreateUser)
		r.PUT("/users/:id", handlers.UpdateUser)
		r.DELETE("/users/:id", handlers.DeleteUser)
		//r.GET("/products", handlers.GetProducts)

		r.POST("/login", handlers.Login)
}