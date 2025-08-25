package handlers

import (
	"api/models"
	"api/services"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	CommandCreated = "commands.created"
)

func CreateCommand(c *gin.Context) {
	var command models.Command
	if err := c.ShouldBindJSON(&command); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	eventData, _ := json.Marshal(command)
	if err := services.NC.Publish(CommandCreated, eventData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, command)
}
