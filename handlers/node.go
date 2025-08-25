package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"api/database"
	"api/models"
	"api/services"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
)

// ListNodes returns all nodes
func ListNodes(c *gin.Context) {
	query := `SELECT uuid, name, type FROM nodes ORDER BY name`

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var nodes []models.Node
	for rows.Next() {
		var node models.Node
		if err := rows.Scan(&node.UUID, &node.Name, &node.Type); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		nodes = append(nodes, node)
	}

	c.JSON(http.StatusOK, nodes)
}

// GetNode returns a single node with its connected devices
func GetNode(c *gin.Context) {
	nodeUUID := c.Param("uuid")

	// Get node details
	var node models.Node
	err := database.DB.QueryRow(`
        SELECT uuid, name, type 
        FROM nodes 
        WHERE uuid = $1
    `, nodeUUID).Scan(&node.UUID, &node.Name, &node.Type)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Node not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, node)
}

// ListNodeSerials returns all serials for a specific node
func ListNodeSerials(c *gin.Context) {
	nodeUUID := c.Param("uuid")

	query := `
        SELECT uuid, addr, device_uuid
        FROM serials 
        WHERE node_uuid = $1
        ORDER BY addr
    `

	rows, err := database.DB.Query(query, nodeUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var serials []models.Serial
	for rows.Next() {
		var serial models.Serial
		var deviceUUID *string

		err := rows.Scan(
			&serial.UUID,
			&serial.Addr,
			&deviceUUID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if deviceUUID != nil {
			serial.DeviceUUID = deviceUUID

		}

		serials = append(serials, serial)
	}

	c.JSON(http.StatusOK, serials)
}

// ListNodeConverters returns all converters for a specific node
func ListNodeConverters(c *gin.Context) {
	nodeUUID := c.Param("uuid")

	query := `
        SELECT uuid, sn, converter_type, device_uuid
        FROM converters 
        WHERE node_uuid = $1
        ORDER BY sn
    `

	rows, err := database.DB.Query(query, nodeUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var converters []models.Converter
	for rows.Next() {
		var converter models.Converter
		var deviceUUID *string

		err := rows.Scan(
			&converter.UUID,
			&converter.SN,
			&converter.ConverterType,
			&deviceUUID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if deviceUUID != nil {
			converter.DeviceUUID = *deviceUUID
		}

		converters = append(converters, converter)
	}

	c.JSON(http.StatusOK, converters)
}

func NodeLoraPairing(c *gin.Context) {

	uuid := c.Param("uuid")

	var data struct {
		NodeUUID string `json:"node_uuid"`
		Time     int    `json:"time"`
	}

	data.Time = 300
	data.NodeUUID = uuid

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

	msg, err := services.NC.Request("request.lora.permit-join", reqBytes, timeout)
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
