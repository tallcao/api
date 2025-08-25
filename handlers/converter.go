package handlers

import (
	"net/http"

	"api/database"
	"api/models"

	"github.com/gin-gonic/gin"
)

// ListConverters returns all converters with their associated nodes and devices
func ListConverters(c *gin.Context) {
	query := `
        SELECT 
            c.uuid, c.sn, c.converter_type, c.node_uuid, c.device_uuid
		FROM converters c
        ORDER BY c.sn`

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var converters []models.Converter
	for rows.Next() {
		var converter models.Converter
		var deviceUUID *string // Nullable

		err := rows.Scan(
			&converter.UUID,
			&converter.SN,
			&converter.ConverterType,
			&converter.NodeUUID,
			&deviceUUID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Set related data

		if deviceUUID != nil {
			converter.DeviceUUID = *deviceUUID

		}

		converters = append(converters, converter)
	}

	c.JSON(http.StatusOK, converters)
}
