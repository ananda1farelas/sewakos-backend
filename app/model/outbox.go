package model

import (
	"encoding/json"
	"time"
)

type Outbox struct {
	ID        int             `json:"id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
	RelayedAt *time.Time      `json:"relayed_at,omitempty"`
}