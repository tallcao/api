package models

type User struct {
	UUID     string `json:"uuid"`
	Username string `json:"username"`
	Password string `json:"-"` // "-" prevents password from being included in JSON
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
