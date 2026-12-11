package models

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type EventStatus uint8

const (
	EventStatusPending EventStatus = iota
	EventStatusPublished
)

type Event struct {
	ID      uint64       `gorm:"primaryKey"`
	Topic   string       `gorm:"not null"`
	Key     string       `gorm:"not null"`
	Payload EventPayload `gorm:"serializer:json;type:jsonb;not null"`
	Status  EventStatus  `gorm:"not null,default:0"`
}

// EventData is map[string]any alias, which represents event's custom data.
type EventData = map[string]any

type EventPayload struct {
	//	EventID used to deduplicate events on the consumer side.
	EventID   string    `json:"event_id"`
	EventType string    `json:"event_type"`
	Data      EventData `json:"data"`
}

// ToJSONBytes serializes EventPayload into slice of bytes using JSON serializer.
func (ev *EventPayload) ToJSONBytes() ([]byte, error) {
	b, err := json.Marshal(ev)
	if err != nil {
		return nil, fmt.Errorf("failed to convert event payload into bytes: %w", err)
	}

	return b, nil
}

// NewEvent builds new event with provided key, topic, event type and payload data.
// It will also set its event id as UUID v4 and status to EventStatusPending.
func NewEvent(key, topic, evType string, data EventData) *Event {
	return &Event{
		Topic: topic,
		Key:   key,
		Payload: EventPayload{
			EventID:   uuid.NewString(), // UUID v4
			EventType: evType,
			Data:      data,
		},
		Status: EventStatusPending,
	}
}
