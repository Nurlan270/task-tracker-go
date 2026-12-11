package repository

import (
	"context"

	"github.com/google/uuid"
)

type ProcessedEventRepository interface {
	CreateIfNotExists(ctx context.Context, id uuid.UUID) (bool, error)
}
