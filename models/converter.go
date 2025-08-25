package models

type Converter struct {
	UUID          string `json:"uuid"`
	SN            string `json:"sn"`
	ConverterType int    `json:"converter_type"`
	CanID         int    `json:"can_id"`

	NodeUUID   string `json:"node_uuid"`
	DeviceUUID string `json:"device_uuid,omitempty"`

	// Related data
	// Node   *Node   `json:"node,omitempty"`
	// Device *Device `json:"device,omitempty"`
}
