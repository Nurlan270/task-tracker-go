package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Nurlan270/task-tracker-go/email-service/internal/models"

	ctxlib "github.com/Nurlan270/task-tracker-go/common/context"
)

type ProcessedEventRepository struct {
	db *gorm.DB
}

func NewProcessedEventRepository(db *gorm.DB) *ProcessedEventRepository {
	return &ProcessedEventRepository{db: db}
}

func (p ProcessedEventRepository) CreateIfNotExists(ctx context.Context, id uuid.UUID) (bool, error) {
	const op = "repository.postgres.processed_event.CreateIfNotExists"

	db := ctxlib.GetDB(ctx, p.db)

	result := db.Clauses(clause.OnConflict{
		DoNothing: true,
	}).Create(&models.ProcessedEvent{ID: id})

	if result.Error != nil {
		return false, fmt.Errorf("%s: %w", op, result.Error)
	}

	return result.RowsAffected == 1, nil
}
