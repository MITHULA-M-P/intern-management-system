package main

import (
	"intern-management-system/config"
	"intern-management-system/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	router := gin.Default()

	routes.RegisterRoutes(router)

	router.Run(":8080")
}
