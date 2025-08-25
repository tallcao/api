package models

import (
	"github.com/google/uuid"
)

type Automation struct {
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	Enabled    bool   `json:"enabled"`
	Trigger    string `json:"trigger"`
	ActionSets string `json:"action_sets"`
	// CreatedAt  time.Time `json:"created_at"`
	// UpdatedAt  time.Time `json:"updated_at"`
}

type ActionSet struct {
	UUID           string    `json:"uuid"`
	Name           string    `json:"name"`
	ActionSetType  string    `json:"action_set_type"`
	AutomationUUID uuid.UUID `json:"automation_uuid"`
	// CreatedAt      time.Time `json:"created_at"`
	// UpdatedAt      time.Time `json:"updated_at"`
}

type Action struct {
	UUID          string `json:"uuid"`
	ActionSetUUID string `json:"action_set_uuid"`
	Type          string `json:"type"`
	ActionData    string `json:"action_data"`
	// CreatedAt     time.Time `json:"created_at"`
	// UpdatedAt     time.Time `json:"updated_at"`
}
