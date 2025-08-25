package models

import "encoding/json"

type Controller struct {
	UUID         string          `json:"uuid"`
	Name         string          `json:"name"`
	LocationUUID string          `json:"location_uuid"`
	ModelUUID    string          `json:"model_uuid"`
	Keys         []ControllerKey `json:"keys,omitempty"`
	Location     *Location       `json:"location,omitempty"`
	Model        *DeviceModel    `json:"model,omitempty"`
}

type ControllerKey struct {
	UUID     string      `json:"uuid"`
	KeyValue string      `json:"key_value"`
	Name     string      `json:"name"`
	Seq      int         `json:"seq"`
	Actions  []KeyAction `json:"actions,omitempty"`
}

type KeyAction struct {
	UUID       string          `json:"uuid"`
	DeviceUUID string          `json:"device_uuid"`
	Name       string          `json:"name"`
	Commands   json.RawMessage `json:"commands"`
	Device     *Device         `json:"device,omitempty"`
}

type UpdateKeyActionRequest struct {
	Name     string          `json:"name"`
	Commands json.RawMessage `json:"commands" binding:"required"`
}
