package entity

import (
	"strings"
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

// ToProtoTaskTypes converts slice of task types from string to proto representation.
func ToProtoTaskTypes(types []string) []taskV1.TaskType {
	pts := make([]taskV1.TaskType, len(types))

	for i, t := range types {
		var pt taskV1.TaskType

		ptInt32, ok := taskV1.TaskType_value[strings.ToUpper(t)]
		if ok {
			pt = taskV1.TaskType(ptInt32)
		} else {
			pt = taskV1.TaskType_UNKNOWN
		}

		pts[i] = pt
	}

	return pts
}
