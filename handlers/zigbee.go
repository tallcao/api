package handlers

import (
	"api/database"
	"api/models"
	"api/services"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
)

// ListZigbeeDevices returns all zigbee devices with their associated information
func ListZigbeeDevices(c *gin.Context) {
	query := `
        SELECT 
            z.uuid, z.addr, z.device_uuid,
            d.name as device_name, d.location_uuid, d.model_uuid,
            dm.name as model_name, dm.model, dm.properties,
            v.name as vendor_name, v.code as vendor_code,
            dc.name as category_name, dc.code as category_code
        FROM zigbee_devices z
        LEFT JOIN devices d ON z.device_uuid = d.uuid
        LEFT JOIN device_models dm ON d.model_uuid = dm.uuid
        LEFT JOIN vendors v ON dm.vendor_uuid = v.uuid
        LEFT JOIN device_categories dc ON dm.category_uuid = dc.uuid
        ORDER BY z.addr
    `

	rows, err := database.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var devices []models.ListZigbeeDevicesResponse
	for rows.Next() {
		var device models.ListZigbeeDevicesResponse
		var d models.Device
		var dm models.DeviceModel
		var v models.Vendor
		var dc models.DeviceCategory

		err := rows.Scan(
			&device.UUID,
			&device.Addr,
			&d.UUID,
			&d.Name,
			&d.LocationUUID,
			&d.ModelUUID,
			&dm.Name,
			&dm.Model,
			&dm.Properties,
			&v.Name,
			&v.Code,
			&dc.Name,
			&dc.Code,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		device.Device = &d
		device.DeviceModel = &dm
		device.Vendor = &v
		device.Category = &dc
		devices = append(devices, device)
	}

	c.JSON(http.StatusOK, devices)
}

func ZigbeePairing(c *gin.Context) {

	var data struct {
		Time int `json:"time"`
	}

	data.Time = 254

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

	msg, err := services.NC.Request("request.zigbee.permit-join", reqBytes, timeout)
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
