package handlers

import (
	"api/database"
	"api/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ListLocations gets all locations
func ListCategories(c *gin.Context) {

	query := `
	SELECT uuid, name, code
	FROM device_categories
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var deviceCategories []models.DeviceCategory
	for rows.Next() {

		var dc models.DeviceCategory
		if err := rows.Scan(&dc.UUID, &dc.Name, &dc.Code); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		deviceCategories = append(deviceCategories, dc)
	}

	c.JSON(http.StatusOK, deviceCategories)
}

func GetCategory(c *gin.Context) {

	uuid := c.Param("uuid")

	var dc models.DeviceCategory
	err := database.DB.QueryRow(`
        SELECT uuid, name, code
        FROM device_categories
        WHERE uuid = $1
    `, uuid).Scan(&dc.UUID, &dc.Name, &dc.Code)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dc)
}

func CreateCategory(c *gin.Context) {
	var req models.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate UUID
	categoryUUID := uuid.New()

	// Insert new location
	query := `
        INSERT INTO device_categories(uuid,name,code)
        VALUES ($1, $2, $3)
        RETURNING uuid, name, code`

	var dc models.DeviceCategory
	err := database.DB.QueryRow(
		query,
		categoryUUID,
		req.Name,
		req.Code,
	).Scan(&dc.UUID, &dc.Name, &dc.Code)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dc)
}

func UpdateCategory(c *gin.Context) {
	uuid := c.Param("uuid")

	var req models.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var dc models.DeviceCategory
	err := database.DB.QueryRow(`
        UPDATE device_categories
        SET name = $1, code=$2
        WHERE uuid = $3
		RETURNING uuid, name, code
    `, req.Name, req.Code, uuid).Scan(&dc.UUID, &dc.Name, &dc.Code)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dc)
}

func DeleteCategory(c *gin.Context) {
	categoryUUID := c.Param("uuid")

	_, err := database.DB.Exec(`
        DELETE FROM device_categories WHERE uuid = $1
    `, categoryUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "category deleted successfully"})
}
