package handlers

import (
	"api/database"
	"api/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetDeviceState(c *gin.Context) {

	deviceUUID := c.Param("uuid")

	var shadow models.Shadow
	err := database.DB.QueryRow(`
        SELECT device_uuid, reported 
        FROM shadows 
        WHERE device_uuid = $1
    `, deviceUUID).Scan(&shadow.DeviceUUID, &shadow.Reported)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "state not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, shadow)
}

func ListDeviceState(c *gin.Context) {
	rows, err := database.DB.Query(`
        SELECT device_uuid, reported 
        FROM shadows 
    `)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var shadows []models.Shadow
	for rows.Next() {
		var shadow models.Shadow
		if err := rows.Scan(&shadow.DeviceUUID, &shadow.Reported); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		shadows = append(shadows, shadow)
	}

	c.JSON(http.StatusOK, shadows)
}
