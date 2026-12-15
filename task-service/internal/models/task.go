package models

import (
	"time"

	"gorm.io/gorm"

	taskV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/task/v1"
)

type Task struct {
	ID     uint64 `gorm:"primaryKey"`
	UserID uint64 `gorm:"not null;index:idx_tasks_user_id_completed_at"`

	Title       string `gorm:"not null;size:100"`
	Description string `gorm:"size:5000"`

	CompletedAt *time.Time `gorm:"index:idx_tasks_user_id_completed_at"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type TaskType int32

// This list of task types should be in sync with proto representations.
const (
	TaskTypeUnknown TaskType = iota
	TaskTypeUncompleted
	TaskTypeCompleted
	TaskTypeDeleted
	TaskTypeMixed

	_maxType = 5
)

// IsValid check whether TaskType is not of Unknown type and not out of types list.
func (t TaskType) IsValid() bool {
	return t > TaskTypeUnknown && t < _maxType
}

// ToTaskTypes converts proto task type slice to domain task type slice.
func ToTaskTypes(protoTypes []taskV1.TaskType) []TaskType {
	types := make([]TaskType, len(protoTypes))

	for i, pt := range protoTypes {
		types[i] = TaskType(pt)
	}

	return types
}
