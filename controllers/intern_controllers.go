package controllers

import (
	"net/http"

	"intern-management-system/models"
	"intern-management-system/services"

	"github.com/gin-gonic/gin"
)

func CreateIntern(c *gin.Context) {

	var intern models.Intern

	if err := c.ShouldBindJSON(&intern); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
		})
		return
	}

	err := services.CreateIntern(intern)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Intern added successfully",
	})
}
func GetInterns(c *gin.Context) {

	interns, err := services.GetInterns()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, interns)
}
func UpdateIntern(c *gin.Context) {

	id := c.Param("id")

	var intern models.Intern

	if err := c.ShouldBindJSON(&intern); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
		})

		return
	}

	err := services.UpdateIntern(id, intern)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Intern updated successfully",
	})
}
func DeleteIntern(c *gin.Context) {

	id := c.Param("id")

	err := services.DeleteIntern(id)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Intern deleted successfully",
	})
}
