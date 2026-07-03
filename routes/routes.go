package routes

import (
	"intern-management-system/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {

	router.GET("/home", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Tacbot AI Intern Management System",
		})
	})

	router.POST("/interns", controllers.CreateIntern)

	router.GET("/interns", controllers.GetInterns)

	router.PUT("/interns/:id", controllers.UpdateIntern)

	router.DELETE("/interns/:id", controllers.DeleteIntern)

}
