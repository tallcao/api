package models

type Serial struct {
	UUID       string  `json:"uuid"`
	Addr       int     `json:"addr"`
	NodeUUID   string  `json:"node_uuid"`
	DeviceUUID *string `json:"device_uuid,omitempty"`
	Device     *Device `json:"device,omitempty"`
}
