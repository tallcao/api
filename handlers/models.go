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
func ListDeviceModels(c *gin.Context) {

	query := `
	SELECT dm.uuid, dm.name, dm.model, dm.is_added,dm.vendor_uuid,dm.category_uuid,dm.properties,
		v.uuid as vendor_uuid,v.name as vendor_name, v.code as vendor_code,
		c.uuid as category_uuid,c.name as category_name, c.code as category_code
	FROM device_models dm 
	JOIN vendors v on dm.vendor_uuid=v.uuid
	JOIN device_categories c on dm.category_uuid = c.uuid
	ORDER BY dm.name
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var deviceModels []models.DeviceModel
	for rows.Next() {
		var dm models.DeviceModel
		var v models.Vendor
		var dc models.DeviceCategory
		if err := rows.Scan(&dm.UUID, &dm.Name, &dm.Model, &dm.IsAdded, &dm.VendorUUID, &dm.CategoryUUID, &dm.Properties, &v.UUID, &v.Name, &v.Code, &dc.UUID, &dc.Name, &dc.Code); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		dm.Vendor = &v
		dm.Category = &dc
		deviceModels = append(deviceModels, dm)
	}

	c.JSON(http.StatusOK, deviceModels)
}

func GetDeviceModel(c *gin.Context) {
	uuid := c.Param("uuid")

	var dm models.DeviceModel
	var v models.Vendor
	var dc models.DeviceCategory
	err := database.DB.QueryRow(`
    SELECT dm.uuid, dm.name, dm.model, dm.is_added,dm.vendor_uuid,dm.category_uuid,dm.properties,
		v.uuid as vendor_uuid,v.name as vendor_name, v.code as vendor_code,
		c.uuid as category_uuid,c.name as category_name, c.code as category_code
	FROM device_models dm 
	JOIN vendors v on dm.vendor_uuid=v.uuid
	JOIN device_categories c on dm.category_uuid = c.uuid
    WHERE dm.uuid = $1
    `, uuid).Scan(&dm.UUID, &dm.Name, &dm.Model, &dm.IsAdded, &dm.VendorUUID, &dm.CategoryUUID, &dm.Properties, &v.UUID, &v.Name, &v.Code, &dc.UUID, &dc.Name, &dc.Code)
	dm.Vendor = &v
	dm.Category = &dc
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device model not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dm)
}

func CreateDeviceModel(c *gin.Context) {
	var req models.CreateDeviceModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate UUID
	modelUUID := uuid.New()

	query := `
        INSERT INTO device_models(uuid,vendor_uuid,category_uuid,name,model,properties,is_added)
        VALUES ($1, $2, $3,$4,$5,$6,$7)
        RETURNING uuid,vendor_uuid,category_uuid,name,model,properties,is_added`

	var dm models.DeviceModel
	err := database.DB.QueryRow(
		query,
		modelUUID,
		req.VendorUUID,
		req.CategoryUUID,
		req.Name,
		req.Model,
		req.Properties,
		req.IsAdded,
	).Scan(&dm.UUID, &dm.VendorUUID, &dm.CategoryUUID, &dm.Name, &dm.Model, &dm.Properties, &dm.IsAdded)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dm)
}

func UpdateDeviceModel(c *gin.Context) {
	uuid := c.Param("uuid")

	var req models.UpdateDeviceModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var dm models.DeviceModel
	err := database.DB.QueryRow(`
        UPDATE device_models
        SET vendor_uuid=$1,category_uuid=$2,name=$3,model=$4,properties=$5,is_added=$6 
        WHERE uuid = $7
		RETURNING uuid,vendor_uuid,category_uuid,name,model,properties,is_added
    `, req.VendorUUID, req.CategoryUUID, req.Name, req.Model, req.Properties, req.IsAdded, uuid).Scan(&dm.UUID, &dm.VendorUUID, &dm.CategoryUUID, &dm.Name, &dm.Model, &dm.Properties, &dm.IsAdded)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device model not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dm)
}

func DeleteDeviceModel(c *gin.Context) {
	modelUUID := c.Param("uuid")

	_, err := database.DB.Exec(`
        DELETE FROM device_models WHERE uuid = $1
    `, modelUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "device model deleted successfully"})
}
