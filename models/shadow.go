package models

type Shadow struct {
	DeviceUUID string  `json:"device_uuid"`
	Reported   *string `json:"reported"`
}
