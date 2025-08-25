package models

type ZigbeeDevice struct {
	UUID       string  `json:"uuid"`
	Addr       string  `json:"addr"`
	DeviceUUID string  `json:"device_uuid"`
	Device     *Device `json:"device,omitempty"`
}

type ListZigbeeDevicesResponse struct {
	UUID        string          `json:"uuid"`
	Addr        string          `json:"addr"`
	Device      *Device         `json:"device,omitempty"`
	DeviceModel *DeviceModel    `json:"device_model,omitempty"`
	Vendor      *Vendor         `json:"vendor,omitempty"`
	Category    *DeviceCategory `json:"category,omitempty"`
}
