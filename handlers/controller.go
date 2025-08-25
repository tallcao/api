package handlers

import (
	"api/database"
	"api/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ListControllers returns all controller devices
func ListControllers(c *gin.Context) {
	query := `
        SELECT d.uuid, d.name, d.location_uuid, d.model_uuid,
               l.name as location_name,
               dm.name as model_name, dm.model
        FROM devices d
        LEFT JOIN locations l ON d.location_uuid = l.uuid
        LEFT JOIN device_models dm ON d.model_uuid = dm.uuid
        LEFT JOIN device_categories dc ON dm.category_uuid = dc.uuid
        WHERE dc.code = 'controller'
        ORDER BY d.name
    `

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var controllers []models.Controller
	for rows.Next() {
		var ctrl models.Controller
		var loc models.Location
		var model models.DeviceModel

		err := rows.Scan(
			&ctrl.UUID, &ctrl.Name, &ctrl.LocationUUID, &ctrl.ModelUUID,
			&loc.Name,
			&model.Name, &model.Model,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		ctrl.Location = &loc
		ctrl.Model = &model
		controllers = append(controllers, ctrl)
	}

	c.JSON(http.StatusOK, controllers)
}

// GetController returns a single controller with its keys
func GetController(c *gin.Context) {
	controllerUUID := c.Param("uuid")

	// First get controller details
	var ctrl models.Controller
	err := database.DB.QueryRow(`
        SELECT d.uuid, d.name, d.location_uuid, d.model_uuid
        FROM devices d
        JOIN device_models dm ON d.model_uuid = dm.uuid
        JOIN device_categories dc ON dm.category_uuid = dc.uuid
        WHERE d.uuid = $1 AND dc.code = 'controller'
    `, controllerUUID).Scan(&ctrl.UUID, &ctrl.Name, &ctrl.LocationUUID, &ctrl.ModelUUID)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Controller not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get keys and actions
	keysQuery := `
        SELECT kt.uuid, kt.key_value, kt.name, kt.seq
        FROM key_types kt
        WHERE kt.model_uuid = $1
        ORDER BY kt.seq
    `

	keyRows, err := database.DB.Query(keysQuery, ctrl.ModelUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer keyRows.Close()

	for keyRows.Next() {
		var key models.ControllerKey
		err := keyRows.Scan(&key.UUID, &key.KeyValue, &key.Name, &key.Seq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctrl.Keys = append(ctrl.Keys, key)
	}

	c.JSON(http.StatusOK, ctrl)
}

// ListKeyActions returns all actions for a specific key
func ListKeyActions(c *gin.Context) {
	keyUUID := c.Param("key_uuid")

	query := `
        SELECT ka.uuid, ka.device_uuid, ka.name, ka.commands,
               d.name as device_name, d.location_uuid, d.model_uuid
        FROM key_actions ka
        LEFT JOIN devices d ON ka.device_uuid = d.uuid
        WHERE ka.key_type_uuid = $1
        ORDER BY ka.name
    `

	rows, err := database.DB.Query(query, keyUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var actions []models.KeyAction
	for rows.Next() {
		var action models.KeyAction
		var device models.Device
		err := rows.Scan(
			&action.UUID, &action.DeviceUUID, &action.Name, &action.Commands,
			&device.Name, &device.LocationUUID, &device.ModelUUID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		action.Device = &device
		actions = append(actions, action)
	}

	c.JSON(http.StatusOK, actions)
}

// UpdateKeyAction updates an existing key action
func UpdateKeyAction(c *gin.Context) {
	actionUUID := c.Param("action_uuid")

	var req models.UpdateKeyActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := database.DB.Exec(`
        UPDATE key_actions 
        SET name = $1, commands = $2
        WHERE uuid = $3
    `, req.Name, req.Commands, actionUUID)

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
		c.JSON(http.StatusNotFound, gin.H{"error": "Key action not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Key action updated successfully"})
}
