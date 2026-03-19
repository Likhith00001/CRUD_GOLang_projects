package main

import (
	"User_Auth/config"
	"User_Auth/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	config.ConnectDB()
	config.Migrate()
	routes.AuthRoutes(router)
	router.Run(":8080")
}
