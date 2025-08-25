package models

type DeviceModel struct {
	UUID         string  `json:"uuid"`
	VendorUUID   string  `json:"vendor_uuid"`
	CategoryUUID string  `json:"category_uuid"`
	Name         string  `json:"name"`
	Model        string  `json:"model"`
	Description  string  `json:"description,omitempty"`
	Properties   *string `json:"properties,omitempty"`
	IsAdded      bool    `json:"is_added"`

	// Related data
	Vendor   *Vendor         `json:"vendor,omitempty"`
	Category *DeviceCategory `json:"category,omitempty"`
}

type DeviceCategory struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type Vendor struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type Device struct {
	UUID           string       `json:"uuid"`
	Name           string       `json:"name"`
	LocationUUID   string       `json:"location_uuid"`
	ModelUUID      *string      `json:"model_uuid,omitempty"`
	ConnectionType string       `json:"connection_type"`
	Model          *DeviceModel `json:"model,omitempty"`
	Location       *Location    `json:"location,omitempty"`
}

type Line struct {
	UUID         string `json:"uuid"`
	Name         string `json:"name"`
	No           int    `json:"no"`
	LocationUUID string `json:"location_uuid"`
	ParentUUID   string `json:"parent_uuid"`
}

type EventDevice struct {
	UUID        string `json:"uuid"`
	Vendor      string `json:"vendor,omitempty"`
	Model       string `json:"model,omitempty"`
	ConverterSN string `json:"converter_sn,omitempty"`
	// ConverterType  int    `json:"converter_type,omitempty"`
	CanID          byte   `json:"can_id,omitempty"`
	Addr           byte   `json:"addr,omitempty"`
	Operation      string `json:"operation"`
	ConnectionType string `json:"connection_type"`

	Children []*DeviceChild `json:"children,omitempty"`
}

type DeviceChild struct {
	UUID string `json:"uuid"`
	No   int    `json:"no"`
}

type CreateSerialDeviceRequest struct {
	Name         string `json:"name" binding:"required"`
	LocationUUID string `json:"location_uuid" binding:"required,uuid"`
	ModelUUID    string `json:"model_uuid" binding:"required,uuid"`
	NodeUUID     string `json:"node_uuid" binding:"required,uuid"`
	Addr         int    `json:"addr" binding:"required,min=1,max=255"`
}

type CreateConverterDeviceRequest struct {
	Name          string `json:"name" binding:"required"`
	LocationUUID  string `json:"location_uuid" binding:"required,uuid"`
	ModelUUID     string `json:"model_uuid" binding:"required,uuid"`
	ConverterUUID string `json:"converter_uuid" binding:"required,uuid"`

	// NodeUUID      string `json:"node_uuid" binding:"required,uuid"`
	// SN            string `json:"sn" binding:"required"`
	// ConverterType int    `json:"converter_type" binding:"required,min=0,max=6"`
}

type UpdateDeviceRequest struct {
	Name         string `json:"name" binding:"required"`
	LocationUUID string `json:"location_uuid" binding:"required,uuid"`
}

type CreateVendorRequest struct {
	Name string `json:"name" binding:"required"`
	Code string `json:"code" binding:"required"`
}

type UpdateVendorRequest struct {
	Name string `json:"name" binding:"required"`
	Code string `json:"code" binding:"required"`
}

type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
	Code string `json:"code" binding:"required"`
}

type UpdateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
	Code string `json:"code" binding:"required"`
}

type CreateDeviceModelRequest struct {
	Name         string `json:"name" binding:"required"`
	Model        string `json:"model" binding:"required"`
	VendorUUID   string `json:"vendor_uuid" binding:"required"`
	CategoryUUID string `json:"category_uuid" binding:"required"`
	Properties   string `json:"properties" binding:"required"`
	IsAdded      bool   `json:"is_added" binding:"required"`
}

type UpdateDeviceModelRequest struct {
	Name         string `json:"name" binding:"required"`
	Model        string `json:"model" binding:"required"`
	VendorUUID   string `json:"vendor_uuid" binding:"required"`
	CategoryUUID string `json:"category_uuid" binding:"required"`
	Properties   string `json:"properties" binding:"required"`
	IsAdded      bool   `json:"is_added" binding:"required"`
}
