// package main

// import (
// 	"go-gin-postgres/config"
// 	"go-gin-postgres/routes"

// 	"github.com/gin-gonic/gin"
// )

// func main() {
//     config.ConnectDB()

//     r := gin.Default()
//     routes.SetupRoutes(r)

//     r.Run(":8080")
// }

package main

import (
	"go-gin-postgres/config"
	"go-gin-postgres/models"
	"go-gin-postgres/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	config.LoadEnv()

	config.DB.AutoMigrate(
		&models.User{},
		&models.UserData{},
	)

	r := gin.Default()
	routes.SetupRoutes(r)

	r.Run(":8080")
}