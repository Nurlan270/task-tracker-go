package kafka

import "github.com/google/uuid"

type EventData = map[string]any

type EventEnvelope struct {
	ID   uuid.UUID `json:"event_id"`
	Type string    `json:"event_type"`
	Data EventData `json:"data"`
}
