package handlers

import (
	"database/sql"
	"net/http"

	"api/database"
	"api/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateLocation creates a new location
func CreateLocation(c *gin.Context) {
	var req models.CreateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate UUID
	locationUUID := uuid.New()

	// Insert new location
	query := `
        INSERT INTO locations (uuid, name)
        VALUES ($1, $2)
        RETURNING uuid, name`

	var location models.Location
	err := database.DB.QueryRow(
		query,
		locationUUID,
		req.Name,
	).Scan(&location.UUID, &location.Name)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, location)
}

// GetLocation gets a single location by UUID
func GetLocation(c *gin.Context) {
	locationUUID := c.Param("uuid")

	var location models.Location
	err := database.DB.QueryRow(`
        SELECT uuid, name, is_default
        FROM locations
        WHERE uuid = $1
    `, locationUUID).Scan(&location.UUID, &location.Name, &location.IsDefault)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Location not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, location)
}

// ListLocations gets all locations
func ListLocations(c *gin.Context) {
	rows, err := database.DB.Query(`
        SELECT uuid, name, is_default
        FROM locations
        ORDER BY name
    `)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var locations []models.Location
	for rows.Next() {
		var loc models.Location
		if err := rows.Scan(&loc.UUID, &loc.Name, &loc.IsDefault); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		locations = append(locations, loc)
	}

	c.JSON(http.StatusOK, locations)
}

// UpdateLocation updates an existing location
func UpdateLocation(c *gin.Context) {
	locationUUID := c.Param("uuid")

	var req models.UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var location models.Location
	err := database.DB.QueryRow(`
        UPDATE locations
        SET name = $1
        WHERE uuid = $2
        RETURNING uuid, name
    `, req.Name, locationUUID).Scan(&location.UUID, &location.Name)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Location not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, location)
}

// DeleteLocation deletes a location
func DeleteLocation(c *gin.Context) {
	locationUUID := c.Param("uuid")

	defaultLocation, err := getDefaultLocation()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "default location not found"})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec(`UPDATE devices set location_uuid=$1 where location_uuid=$2`, defaultLocation, locationUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	_, err = tx.Exec(`
        DELETE FROM locations WHERE uuid = $1
    `, locationUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err = tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Location deleted successfully"})
}

func getDefaultLocation() (string, error) {
	var uuid string
	err := database.DB.QueryRow(`
        SELECT uuid
        FROM locations
        WHERE is_default = true
    `).Scan(&uuid)

	if err != nil {

		return "", err
	}

	return uuid, nil
}
