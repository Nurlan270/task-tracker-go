package validator

import (
	"strings"

	"github.com/Nurlan270/task-tracker-go/common/validator"

	taskV1 "github.com/Nurlan270/task-tracker-go/protos/gen/proto/task/v1"
	gpv "github.com/go-playground/validator/v10"
)

func TaskTypeCustomRule() validator.CustomRule {
	return validator.CustomRule{
		Tag: tagTaskType,
		Fn:  validateTaskType,
	}
}

func validateTaskType(fl gpv.FieldLevel) bool {
	value := fl.Field().String()

	if _, ok := taskV1.TaskType_value[strings.ToUpper(value)]; !ok {
		return false
	}

	return true
}
