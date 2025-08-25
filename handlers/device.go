package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"api/database"
	"api/models"
	"api/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	EventDevicesChanged = "event.devices.changed"
)

func CreateSerialDevice(c *gin.Context) {
	var req models.CreateSerialDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	model := getModel(req.ModelUUID)
	if model == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "device model not found"})
		return
	}

	// Create device
	deviceUUID := uuid.New()
	_, err = tx.Exec(`
        INSERT INTO devices (uuid, name, location_uuid, model_uuid, connection_type)
        VALUES ($1, $2, $3, $4, 'serial')
    `, deviceUUID, req.Name, req.LocationUUID, req.ModelUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create device child
	num := getChildNum(*model)
	children := make([]*models.DeviceChild, 0)

	if num > 0 {

		lineModelUUID := getModelUUID("ztnet", "line")

		if lineModelUUID == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "model line not found"})
			return
		}

		for i := range num {

			lineUUID := uuid.New()
			lineName := fmt.Sprintf("%v:线路%v", req.Name, i+1)

			child := &models.DeviceChild{
				UUID: lineUUID.String(),
				No:   i,
			}

			children = append(children, child)

			// create line device
			_, err = tx.Exec(`
			INSERT INTO devices (uuid, name, location_uuid, model_uuid, connection_type)
			VALUES ($1, $2, $3, $4, $5)
			`, lineUUID, lineName, req.LocationUUID, lineModelUUID, "serial")
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			// create line
			_, err = tx.Exec(`
			INSERT INTO lines (device_uuid,no,parent_uuid)
			VALUES ($1, $2, $3)
			`, lineUUID, i, deviceUUID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
	}

	// Create serial
	serialUUID := uuid.New()
	_, err = tx.Exec(`
        INSERT INTO serials (uuid, addr, node_uuid, device_uuid)
        VALUES ($1, $2, $3, $4)
    `, serialUUID, req.Addr, req.NodeUUID, deviceUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish event to NATS
	newDevice := models.EventDevice{
		UUID:           deviceUUID.String(),
		Vendor:         model.Vendor.Code,
		Model:          model.Model,
		ConnectionType: "serial",
		Operation:      "add",
		Addr:           byte(req.Addr),

		Children: children,
	}

	eventData := map[string]any{
		"node_uuid": req.NodeUUID,
		"devices":   []models.EventDevice{newDevice},
		"version":   time.Now().UnixMicro(),
	}

	jsonData, _ := json.Marshal(eventData)

	if err := services.NC.Publish(EventDevicesChanged, jsonData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err = tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"uuid": deviceUUID})
}

func CreateConverterDevice(c *gin.Context) {
	var req models.CreateConverterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	converter := getConverter(req.ConverterUUID)

	if converter == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "converter not found"})
		return
	}

	connection := getConnectionType(converter.ConverterType)

	model := getModel(req.ModelUUID)
	if model == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "device model not found"})
		return
	}

	// Create device
	deviceUUID := uuid.New()
	_, err = tx.Exec(`
        INSERT INTO devices (uuid, name, location_uuid, model_uuid, connection_type)
        VALUES ($1, $2, $3, $4, $5)
    `, deviceUUID, req.Name, req.LocationUUID, req.ModelUUID, connection)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create device child
	num := getChildNum(*model)
	children := make([]*models.DeviceChild, 0)

	if num > 0 {

		lineModelUUID := getModelUUID("ztnet", "line")

		if lineModelUUID == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "model line not found"})
			return
		}

		for i := range num {

			lineUUID := uuid.New()
			lineName := fmt.Sprintf("%v:线路%v", req.Name, i+1)

			child := &models.DeviceChild{
				UUID: lineUUID.String(),
				No:   i,
			}

			children = append(children, child)

			// create line device
			_, err = tx.Exec(`
			INSERT INTO devices (uuid, name, location_uuid, model_uuid, connection_type)
			VALUES ($1, $2, $3, $4, $5)
			`, lineUUID, lineName, req.LocationUUID, lineModelUUID, connection)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			// create line
			_, err = tx.Exec(`
			INSERT INTO lines (device_uuid,no,parent_uuid)
			VALUES ($1, $2, $3)
			`, lineUUID, i, deviceUUID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
	}

	// Update converter
	_, err = tx.Exec(`
        UPDATE converters SET device_uuid=$1 
        WHERE uuid=$2
    `, deviceUUID, req.ConverterUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Publish event to NATS

	newDevice := models.EventDevice{
		UUID:           deviceUUID.String(),
		Vendor:         model.Vendor.Code,
		Model:          model.Model,
		ConnectionType: connection,
		Operation:      "add",
		ConverterSN:    converter.SN,
		CanID:          byte(converter.CanID),

		Children: children,
	}

	eventData := map[string]any{
		"node_uuid": converter.NodeUUID,
		"devices":   []models.EventDevice{newDevice},
		"version":   time.Now().UnixMicro(),
	}

	jsonData, _ := json.Marshal(eventData)

	if err := services.NC.Publish(EventDevicesChanged, jsonData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err = tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"uuid": deviceUUID})
}

func ListDevices(c *gin.Context) {

	query := `
        SELECT d.uuid, d.name, d.location_uuid, d.model_uuid, d.connection_type,
               l.name as location_name,
               dm.name as model_name, dm.model
        FROM devices d
        LEFT JOIN locations l ON d.location_uuid = l.uuid
        LEFT JOIN device_models dm ON d.model_uuid = dm.uuid
        ORDER BY d.name
    `

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var devices []models.Device
	for rows.Next() {
		var d models.Device
		var location models.Location
		var model models.DeviceModel
		if err := rows.Scan(
			&d.UUID, &d.Name, &d.LocationUUID, &d.ModelUUID, &d.ConnectionType,
			&location.Name,
			&model.Name, &model.Model,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		d.Location = &location
		d.Model = &model
		devices = append(devices, d)
	}

	c.JSON(http.StatusOK, devices)
}

// ListDevicesInLocation lists all devices in a location
func ListDevicesInLocation(c *gin.Context) {
	locationUUID := c.Param("uuid")

	query := `
        SELECT d.uuid, d.name, d.location_uuid, d.model_uuid, d.connection_type,
               l.name as location_name,
               dm.name as model_name, dm.model, dm.properties
        FROM devices d
        LEFT JOIN locations l ON d.location_uuid = l.uuid
        LEFT JOIN device_models dm ON d.model_uuid = dm.uuid
        WHERE d.location_uuid = $1
        ORDER BY d.name
    `

	rows, err := database.DB.Query(query, locationUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var devices []models.Device
	for rows.Next() {
		var d models.Device
		var location models.Location
		var model models.DeviceModel
		if err := rows.Scan(
			&d.UUID, &d.Name, &d.LocationUUID, &d.ModelUUID, &d.ConnectionType,
			&location.Name,
			&model.Name, &model.Model, &model.Properties,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		d.Location = &location
		d.Model = &model
		devices = append(devices, d)
	}

	c.JSON(http.StatusOK, devices)
}

// GetDevice gets a single device by UUID
func GetDevice(c *gin.Context) {
	deviceUUID := c.Param("uuid")

	query := `
        SELECT d.uuid, d.name, d.location_uuid, d.model_uuid, d.connection_type,
               l.name as location_name,
               dm.name as model_name, dm.model,dm.properties
        FROM devices d
        LEFT JOIN locations l ON d.location_uuid = l.uuid
        LEFT JOIN device_models dm ON d.model_uuid = dm.uuid
        WHERE d.uuid = $1
    `

	var d models.Device
	var location models.Location
	var model models.DeviceModel
	err := database.DB.QueryRow(query, deviceUUID).Scan(
		&d.UUID, &d.Name, &d.LocationUUID, &d.ModelUUID, &d.ConnectionType,
		&location.Name,
		&model.Name, &model.Model, &model.Properties,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	d.Location = &location
	d.Model = &model
	c.JSON(http.StatusOK, d)
}

// UpdateDevice updates an existing device
func UpdateDevice(c *gin.Context) {
	deviceUUID := c.Param("uuid")

	var req models.UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := database.DB.Exec(`
        UPDATE devices
        SET name = $1, location_uuid = $2
        WHERE uuid = $3
    `, req.Name, req.LocationUUID, deviceUUID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Device updated successfully"})
}

// DeleteDevice deletes a device and its associated connections
func DeleteDevice(c *gin.Context) {
	deviceUUID := c.Param("uuid")

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	// 子设备不能删除
	m := getDeviceModel(deviceUUID)

	if m == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Device: model not found"})
		return
	}

	if m.Vendor.Code == "ztnet" && m.Model == "line" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Device: not allowed to be deleted"})
		return
	}

	d := models.EventDevice{
		UUID:      deviceUUID,
		Operation: "delete",
	}

	// Get connection type
	err = tx.QueryRow(`SELECT connection_type 
	FROM devices
	WHERE uuid=$1
	`, deviceUUID).Scan(&d.ConnectionType)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var nodeUUID string

	// Delete associated records first

	switch d.ConnectionType {

	case "zigbee":
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Device: zigbee device not allowed to be deleted"})
		return
	case "can", "lora":
		err = tx.QueryRow(`SELECT node_uuid,sn,can_id
		FROM converters
		WHERE device_uuid=$1
		`, deviceUUID).Scan(&nodeUUID, &d.ConverterSN, &d.CanID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err = tx.Exec(`UPDATE converters SET device_uuid=NULL WHERE device_uuid = $1`, deviceUUID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	case "serial":

		err = tx.QueryRow(`SELECT node_uuid,addr
		FROM serials
		WHERE device_uuid=$1
		`, deviceUUID).Scan(&nodeUUID, &d.Addr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		_, err := tx.Exec(`UPDATE serials SET device_uuid=NULL WHERE device_uuid = $1`, deviceUUID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// Delete the device

	children, err := getChildenUUID(deviceUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(children) > 0 {
		_, err = tx.Exec(`DELETE FROM lines WHERE parent_uuid = $1`, deviceUUID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		for _, child := range children {
			_, err = tx.Exec(`DELETE FROM devices WHERE uuid = $1`, child)

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
	}

	_, err = tx.Exec(`DELETE FROM devices WHERE uuid = $1`, deviceUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// publish NATS

	eventData := map[string]any{
		"node_uuid": nodeUUID,
		"devices":   []models.EventDevice{d},
		"version":   time.Now().UnixMicro(),
	}

	jsonData, _ := json.Marshal(eventData)

	if err := services.NC.Publish(EventDevicesChanged, jsonData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err = tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Device deleted successfully"})
}

func ListDeviceLines(c *gin.Context) {
	deviceUUID := c.Param("uuid")

	query := `
	SELECT l.no,l.device_uuid,
		d.name,d.location_uuid
	FROM lines l
	JOIN devices d on l.device_uuid=d.uuid
	WHERE l.parent_uuid=$1
	ORDER BY l.no
	`

	rows, err := database.DB.Query(query, deviceUUID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var lines []models.Line
	for rows.Next() {
		var l models.Line
		l.ParentUUID = deviceUUID
		if err := rows.Scan(&l.No, &l.UUID, &l.Name, &l.LocationUUID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		lines = append(lines, l)
	}

	c.JSON(http.StatusOK, lines)
}

func getModel(uuid string) *models.DeviceModel {
	query := `
	SELECT dm.model,v.code
	FROM device_models dm
	JOIN vendors v on v.uuid=dm.vendor_uuid
	WHERE dm.uuid = $1
`

	var model models.DeviceModel
	var v models.Vendor

	err := database.DB.QueryRow(query, uuid).Scan(
		&model.Model, &v.Code,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	model.Vendor = &v
	return &model

}

func getDeviceModel(uuid string) *models.DeviceModel {
	query := `
	SELECT dm.model,v.code
	FROM devices d
	LEFT JOIN device_models dm on d.model_uuid=d.uuid
	LEFT JOIN vendors v on v.uuid=dm.vendor_uuid
	WHERE d.uuid = $1
`

	var model models.DeviceModel
	var v models.Vendor

	err := database.DB.QueryRow(query, uuid).Scan(
		&model.Model, &v.Code,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	model.Vendor = &v
	return &model

}

func getConverter(uuid string) *models.Converter {
	query := `
	SELECT sn, converter_type, can_id, node_uuid
	FROM converters
	WHERE uuid = $1
`
	var result models.Converter

	err := database.DB.QueryRow(query, uuid).Scan(
		&result.SN, &result.ConverterType, &result.CanID, &result.NodeUUID,
	)

	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return nil
	}

	return &result

}
func getModelUUID(vendor, model string) string {
	query := `
	SELECT m.uuid
	FROM device_models m
	JOIN vendors v on v.uuid = m.vendor_uuid
	WHERE m.model=$1 and v.code=$2
`
	var result string

	err := database.DB.QueryRow(query, model, vendor).Scan(
		&result)

	if err == sql.ErrNoRows {
		return ""
	}
	if err != nil {
		return ""
	}

	return result
}

// converter type to connection type
func getConnectionType(t int) string {
	switch t {
	case 1, 2, 3:
		return "can"
	case 0, 4, 5, 6:
		return "lora"
	default:
		return ""
	}
}

func getChildNum(m models.DeviceModel) int {
	if m.Vendor.Code == "ztnet" {

		switch m.Model {
		case "light_module_4":
			return 4
		case "light_module_8":
			return 8
		case "light_module_16", "r1016":
			return 16
		}

	}

	return 0
}

func getChildenUUID(uuid string) ([]string, error) {

	var result []string

	query := `
	SELECT device_uuid
	FROM lines 
	WHERE l.parent_uuid=$1
	`
	rows, err := database.DB.Query(query, uuid)

	if err != nil {

		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var uuid string

		if err := rows.Scan(&uuid); err != nil {
			return []string{}, err
		}
		result = append(result, uuid)
	}

	return result, nil
}
