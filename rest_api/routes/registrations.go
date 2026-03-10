package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"schodev.it/rest-api/models"
)

func CreateEventRegistration(c *gin.Context) {
	authUserId := c.GetInt64("userId")
	id := c.Param("id")

	event, err := models.GetEventByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event with ID " + id})
		return
	}

	if err := event.RegisterUser(authUserId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register for event with ID " + id})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully registered for event with ID " + id})
}

func DeleteEventRegistration(c *gin.Context) {
	authUserId := c.GetInt64("userId")
	id := c.Param("id")

	event, err := models.GetEventByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event with ID " + id})
		return
	}

	if err := event.UnregisterUser(authUserId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unregister from event with ID " + id})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully unregistered from event with ID " + id})
}
