package handlers

import (
	"api/database"
	"api/models"
	"api/services"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

func ListScenes(c *gin.Context) {

	query := `
	SELECT uuid, name, actions
	FROM scenes
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var scenes []models.Scene
	for rows.Next() {

		var s models.Scene
		if err := rows.Scan(&s.UUID, &s.Name, &s.Actions); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		scenes = append(scenes, s)
	}

	c.JSON(http.StatusOK, scenes)
}

func GetScene(c *gin.Context) {

	uuid := c.Param("uuid")

	var s models.Scene
	err := database.DB.QueryRow(`
        SELECT uuid, name, actions
        FROM scenes
        WHERE uuid = $1
    `, uuid).Scan(&s.UUID, &s.Name, &s.Actions)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Scene not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, s)
}

func CreateScene(c *gin.Context) {
	var req models.Scene
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate UUID
	uuid := uuid.New()

	// Insert new location
	query := `
        INSERT INTO scenes(uuid,name,actions)
        VALUES ($1, $2, $3)
        RETURNING uuid, name, actions`

	var s models.Scene
	err := database.DB.QueryRow(
		query,
		uuid,
		req.Name,
		req.Actions,
	).Scan(&s.UUID, &s.Name, &s.Actions)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, s)
}

func UpdateScene(c *gin.Context) {
	uuid := c.Param("uuid")

	var req models.Scene
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var s models.Scene
	err := database.DB.QueryRow(`
        UPDATE scenes
        SET name = $1, actions=$2
        WHERE uuid = $3
		RETURNING uuid, name, actions
    `, req.Name, req.Actions, uuid).Scan(&s.UUID, &s.Name, &s.Actions)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Scene not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, s)
}

func DeleteScene(c *gin.Context) {
	uuid := c.Param("uuid")

	_, err := database.DB.Exec(`
        DELETE FROM scenes WHERE uuid = $1
    `, uuid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "scene deleted successfully"})
}

func ExecuteScene(c *gin.Context) {
	var data struct {
		UUID          string `json:"uuid"`
		ActionSetType string `json:"action_set_type"`
	}

	data.UUID = c.Param("uuid")
	data.ActionSetType = "UserDefined"

	jsonData, _ := json.Marshal(data)

	reqPayload := models.NatsRequestPayload{
		Data: jsonData,
	}
	reqBytes, err := json.Marshal(reqPayload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return
	}

	timeout := 1 * time.Second // 请求超时时间

	msg, err := services.NC.Request("automation.execute", reqBytes, timeout)
	if err != nil {
		switch err {
		case nats.ErrNoResponders:
			log.Printf("请求错误: 没有可用的响应者。\n")
		case nats.ErrTimeout:
			log.Printf("请求错误: **请求超时**，未收到响应。这通常意味着响应者处理太慢或崩溃。\n")
		default:
			log.Printf("请求错误: 发送请求失败: %v\n", err)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return
	}

	var resp models.NatsResponsePayload
	err = json.Unmarshal(msg.Data, &resp)
	if err != nil {
		log.Printf("解析响应数据失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return
	}

	c.JSON(http.StatusOK, resp)
}
