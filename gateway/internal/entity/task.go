package entity

import (
	"time"

	taskV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/task/v1"
)

type Task struct {
	ID          uint64     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type TaskType string

const (
	TaskTypeUncompleted TaskType = "uncompleted"
	TaskTypeCompleted   TaskType = "completed"
	TaskTypeDeleted     TaskType = "deleted"
)

// ToProtoTaskTypes converts slice of TaskType from string to proto representation.
func ToProtoTaskTypes(types []TaskType) []taskV1.TaskType {
	protoTypes := make([]taskV1.TaskType, 0, len(types))

	for _, t := range types {
		var pt taskV1.TaskType

		switch t {
		case TaskTypeUncompleted:
			pt = taskV1.TaskType_UNCOMPLETED
		case TaskTypeCompleted:
			pt = taskV1.TaskType_COMPLETED
		case TaskTypeDeleted:
			pt = taskV1.TaskType_DELETED
		default:
			pt = taskV1.TaskType_UNKNOWN
		}

		protoTypes = append(protoTypes, pt)
	}

	return protoTypes
}
