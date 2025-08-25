package models

type Node struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type NodeInfo struct {
	IP string `json:"ip"`
}
type NodeWithDevices struct {
	Node       *Node       `json:"node"`
	Converters []Converter `json:"converters,omitempty"`
	Serials    []Serial    `json:"serials,omitempty"`
}
