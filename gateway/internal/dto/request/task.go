package request

type CreateTask struct {
	UserID      uint64 `json:"-"           validate:"required"`
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description"`
}

type UpdateTask struct {
	UserID      uint64 `json:"-"           validate:"required"`
	TaskID      uint64 `json:"task_id"     validate:"required" uri:"id"`
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description"`
}

type SoftDeleteTask struct {
	UserID uint64 `json:"-"       validate:"required"`
	TaskID uint64 `json:"task_id" validate:"required" uri:"id"`
}

type BatchDeleteTask struct {
	UserID uint64   `json:"-"   validate:"required"`
	IDs    []uint64 `json:"ids" validate:"required"`
}

type RestoreTask struct {
	UserID uint64 `json:"-"       validate:"required"`
	TaskID uint64 `json:"task_id" validate:"required" uri:"id"`
}

type ListTask struct {
	UserID uint64   `json:"-"    validate:"required"`
	Types  []string `json:"type" validate:"required,dive,taskType" collection_format:"csv" form:"type"`
}

type ToggleCompletion struct {
	UserID uint64 `json:"-"       validate:"required"`
	TaskID uint64 `json:"task_id" validate:"required" uri:"id"`
}
