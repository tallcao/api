package handlers

import (
	"api/database"
	"api/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func ListVendors(c *gin.Context) {

	query := `
	SELECT uuid,name,code
	FROM vendors
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var deviceVendors []models.Vendor
	for rows.Next() {
		var v models.Vendor
		if err := rows.Scan(&v.UUID, &v.Name, &v.Code); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		deviceVendors = append(deviceVendors, v)
	}

	c.JSON(http.StatusOK, deviceVendors)
}

func GetVendor(c *gin.Context) {

	uuid := c.Param("uuid")

	var v models.Vendor
	err := database.DB.QueryRow(`
        SELECT uuid, name, code
        FROM vendors
        WHERE uuid = $1
    `, uuid).Scan(&v.UUID, &v.Name, &v.Code)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Vendor not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, v)
}
func CreateVendor(c *gin.Context) {
	var req models.CreateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate UUID
	vendorUUID := uuid.New()

	// Insert new location
	query := `
        INSERT INTO vendors(uuid,name,code)
        VALUES ($1, $2, $3)
        RETURNING uuid, name, code`

	var vendor models.Vendor
	err := database.DB.QueryRow(
		query,
		vendorUUID,
		req.Name,
		req.Code,
	).Scan(&vendor.UUID, &vendor.Name, &vendor.Code)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, vendor)
}

func UpdateVendor(c *gin.Context) {
	uuid := c.Param("uuid")

	var req models.UpdateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var vendor models.Vendor
	err := database.DB.QueryRow(`
        UPDATE vendors
        SET name = $1, code=$2
        WHERE uuid = $3
		RETURNING uuid, name, code
    `, req.Name, req.Code, uuid).Scan(&vendor.UUID, &vendor.Name, &vendor.Code)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "vendor not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, vendor)
}

// DeleteLocation deletes a location
func DeleteVendor(c *gin.Context) {
	vendorUUID := c.Param("uuid")

	_, err := database.DB.Exec(`
        DELETE FROM vendors WHERE uuid = $1
    `, vendorUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "vendor deleted successfully"})
}
