package types

import "time"

type AppRecord struct {
	Data      map[string]interface{} `json:"custom,omitempty"`
	CreatedAt time.Time              `json:"created_at,omitempty"`
	UpdatedAt time.Time              `json:"updated_at,omitempty"`
}

type AppRecordResponse struct {
	Status string                 `json:"status"`
	Token  string                 `json:"token"`
	Data   map[string]interface{} `json:"data,omitempty"`
}
