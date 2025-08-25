package models

// 定义请求结构
type NatsRequestPayload struct {
	Data []byte `json:"data"`
}

// 定义响应结构
type NatsResponsePayload struct {
	Status  string         `json:"status"`  // "success" 或 "error"
	Message string         `json:"message"` // 成功或错误信息
	Data    map[string]any `json:"data,omitempty"`
}
