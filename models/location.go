package models

type Location struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	IsDefault bool   `json:"is_default"`
}

type CreateLocationRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateLocationRequest struct {
	Name string `json:"name" binding:"required"`
}
