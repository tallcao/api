package models

type Command struct {
	DeviceUUID string `json:"device_uuid" binding:"required,uuid"`
	Command    string `json:"command" binding:"required"`
	Data       string `json:"data,omitempty"`
}
