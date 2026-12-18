package postgres

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/Nurlan270/task-tracker-go/user-service/internal/models"

	ctxlib "github.com/Nurlan270/task-tracker-go/common/context"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) GetPending(ctx context.Context) ([]models.Event, error) {
	const op = "repository.postgres.event.GetPending"

	db := ctxlib.GetDB(ctx, r.db)

	events, err := gorm.G[models.Event](db).
		Where("status = ?", models.EventStatusPending).
		Find(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: error getting pending events: %w", op, err)
	}

	return events, nil
}

func (r *EventRepository) Create(ctx context.Context, event *models.Event) error {
	const op = "repository.postgres.event.Create"

	db := ctxlib.GetDB(ctx, r.db)

	err := gorm.G[models.Event](db).Create(ctx, event)
	if err != nil {
		return fmt.Errorf("%s; error creating event: %w", op, err)
	}

	return nil
}

func (r *EventRepository) MarkAsPublished(ctx context.Context, id uint64) error {
	const op = "repository.postgres.event.MarkAsPublished"

	db := ctxlib.GetDB(ctx, r.db)

	_, err := gorm.G[models.Event](db).
		Where("id = ?", id).
		Update(ctx, "status", models.EventStatusPublished)
	if err != nil {
		return fmt.Errorf("%s: error marking event as published: %w", op, err)
	}

	return nil
}
