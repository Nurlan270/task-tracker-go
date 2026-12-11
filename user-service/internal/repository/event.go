package repository

import (
	"context"

	"github.com/Nurlan270/task-tracker-go/user-service/internal/models"
)

type EventRepository interface {
	GetPending(ctx context.Context) ([]models.Event, error)
	Create(ctx context.Context, event *models.Event) error
	MarkAsPublished(ctx context.Context, id uint64) error
}
