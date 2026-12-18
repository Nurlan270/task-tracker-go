package request

type CreateTask struct {
	UserID      uint64 `validate:"required" json:"-"`
	Title       string `validate:"required" json:"title"`
	Description string `                    json:"description"`
}

type UpdateTask struct {
	UserID      uint64 `validate:"required" json:"-"`
	TaskID      uint64 `validate:"required" json:"task_id"     uri:"id"`
	Title       string `validate:"required" json:"title"`
	Description string `                    json:"description"`
}

type SoftDeleteTask struct {
	UserID uint64 `validate:"required" json:"-"`
	TaskID uint64 `validate:"required" json:"task_id" uri:"id"`
}

type BatchDeleteTask struct {
	UserID uint64   `validate:"required" json:"-"`
	IDs    []uint64 `validate:"required" json:"ids"`
}

type RestoreTask struct {
	UserID uint64 `validate:"required" json:"-"`
	TaskID uint64 `validate:"required" json:"task_id" uri:"id"`
}

type ListTask struct {
	UserID uint64   `validate:"required" json:"-"`
	Types  []string `validate:"required,dive,taskType" json:"type" collection_format:"csv" form:"type"`
}

type ToggleCompletion struct {
	UserID uint64 `validate:"required" json:"-"`
	TaskID uint64 `validate:"required" json:"task_id" uri:"id"`
}
