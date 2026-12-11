package request

import "github.com/Nurlan270/task-tracker-go/gateway/internal/entity"

type CreateTask struct {
	UserID      uint64 `validate:"required"`
	Title       string `validate:"required" json:"title"`
	Description string `                    json:"description"`
}

type UpdateTask struct {
	UserID      uint64 `validate:"required"`
	TaskID      uint64 `validate:"required" json:"task_id"     uri:"id"`
	Title       string `validate:"required" json:"title"`
	Description string `                    json:"description"`
}

type SoftDeleteTask struct {
	UserID uint64 `validate:"required"`
	TaskID uint64 `validate:"required" json:"task_id" uri:"id"`
}

type BatchDeleteTask struct {
	UserID uint64   `validate:"required"`
	IDs    []uint64 `validate:"required" json:"ids"`
}

type RestoreTask struct {
	UserID uint64 `validate:"required"`
	TaskID uint64 `validate:"required" json:"task_id" uri:"id"`
}

type ListTask struct {
	UserID uint64            `validate:"required"`
	Types  []entity.TaskType `validate:"required,dive,taskType" collection_format:"csv" form:"type"`
}

type ToggleCompletion struct {
	UserID uint64 `validate:"required"`
	TaskID uint64 `validate:"required" json:"task_id" uri:"id"`
}
