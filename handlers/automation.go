package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"api/database"
	"api/models"
	"api/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Event types
const (
	AutomationCreated = "automation.created"
	AutomationUpdated = "automation.updated"
	AutomationDeleted = "automation.deleted"
)

// CreateAutomation 创建自动化
func CreateAutomation(c *gin.Context) {
	var automation models.Automation
	if err := c.ShouldBindJSON(&automation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	automation.UUID = uuid.New().String()
	query := `
        INSERT INTO automations (uuid, name, enabled, trigger, action_sets)
        VALUES ($1, $2, $3, $4, $5)
    `

	_, err := database.DB.Exec(
		query,
		automation.UUID,
		automation.Name,
		automation.Enabled,
		automation.Trigger,
		automation.ActionSets,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish event to NATS
	eventData, _ := json.Marshal(automation)
	if err := services.NC.Publish(AutomationCreated, eventData); err != nil {
		log.Printf("Failed to publish automation created event: %v", err)
	}

	c.JSON(http.StatusCreated, automation)
}

// GetAutomation 获取单个自动化
func GetAutomation(c *gin.Context) {
	uuidStr := c.Param("uuid")
	automationUUID, err := uuid.Parse(uuidStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID"})
		return
	}

	var automation models.Automation
	query := `
        SELECT uuid, name, enabled, trigger, action_sets, created_at, updated_at
        FROM automations
        WHERE uuid = $1`

	err = database.DB.QueryRow(query, automationUUID).Scan(
		&automation.UUID,
		&automation.Name,
		&automation.Enabled,
		&automation.Trigger,
		&automation.ActionSets,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Automation not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, automation)
}

// ListAutomations 获取所有自动化
func ListAutomations(c *gin.Context) {
	query := `
        SELECT uuid, name, enabled, trigger, action_sets
        FROM automations`

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var automations []models.Automation
	for rows.Next() {
		var automation models.Automation
		err := rows.Scan(
			&automation.UUID,
			&automation.Name,
			&automation.Enabled,
			&automation.Trigger,
			&automation.ActionSets,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		automations = append(automations, automation)
	}

	c.JSON(http.StatusOK, automations)
}

// UpdateAutomation 更新自动化
func UpdateAutomation(c *gin.Context) {
	automationUUID := c.Param("uuid")

	var req models.Automation
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
        UPDATE automations
        SET name = $1, enabled = $2, trigger = $3, action_sets = $4
        WHERE uuid = $5
		RETURNING uuid,name,enabled,trigger, action_sets
	`

	var auto models.Automation
	err := database.DB.QueryRow(
		query,
		req.Name,
		req.Enabled,
		req.Trigger,
		req.ActionSets,
		automationUUID).Scan(&auto.UUID, &auto.Name, &auto.Enabled, &auto.Trigger, &auto.ActionSets)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Automation not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Publish event to NATS

	eventData, _ := json.Marshal(auto)
	if err := services.NC.Publish(AutomationUpdated, eventData); err != nil {
		log.Printf("Failed to publish automation updated event: %v", err)
	}

	c.JSON(http.StatusOK, auto)
}

// DeleteAutomation 删除自动化
func DeleteAutomation(c *gin.Context) {
	automationUUID := c.Param("uuid")

	query := `DELETE FROM automations WHERE uuid = $1`
	result, err := database.DB.Exec(query, automationUUID)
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
		c.JSON(http.StatusNotFound, gin.H{"error": "Automation not found"})
		return
	}

	// Publish event to NATS
	eventData := map[string]any{
		"uuid": automationUUID,
	}
	jsonData, _ := json.Marshal(eventData)
	if err := services.NC.Publish(AutomationDeleted, jsonData); err != nil {
		log.Printf("Failed to publish automation deleted event: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Automation deleted successfully"})
}
