package models

import "github.com/google/uuid"

type ProcessedEvent struct {
	ID uuid.UUID `gorm:"primaryKey;type:uuid"`
}
