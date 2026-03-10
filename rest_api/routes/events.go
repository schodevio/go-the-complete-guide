package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"schodev.it/rest-api/models"
)

func IndexEvents(c *gin.Context) {
	events, err := models.GetAllEvents()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"events": events})
}

func ShowEvent(c *gin.Context) {
	id := c.Param("id")
	event, err := models.GetEventByID(id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event with ID " + id})
		return
	}

	c.JSON(http.StatusOK, gin.H{"event": event})
}

func CreateEvent(c *gin.Context) {
	var event models.Event

	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId := c.GetInt64("userId")
	event.UserID = userId

	if err := event.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"event": event})
}

func UpdateEvent(c *gin.Context) {
	authUserId := c.GetInt64("userId")
	id := c.Param("id")

	event, err := models.GetEventByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event with ID " + id})
		return
	}

	if event.UserID != authUserId {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not allowed to update this event"})
		return
	}

	var updatedEvent models.Event

	if err := c.ShouldBindJSON(&updatedEvent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedEvent.ID = event.ID
	updatedEvent.UserID = event.UserID

	if err := updatedEvent.Update(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event with ID " + id})
		return
	}

	c.JSON(http.StatusOK, gin.H{"event": updatedEvent})
}

func DeleteEvent(c *gin.Context) {
	authUserId := c.GetInt64("userId")
	id := c.Param("id")

	event, err := models.GetEventByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch event with ID " + id})
		return
	}

	if event.UserID != authUserId {
		c.JSON(http.StatusForbidden, gin.H{"error": "You are not allowed to delete this event"})
		return
	}

	if err := event.Destroy(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete event with ID " + id})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
