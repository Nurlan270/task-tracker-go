package validator

import (
	"github.com/Nurlan270/task-tracker-go/common/validator"

	"github.com/Nurlan270/task-tracker-go/task-service/internal/models"

	gpv "github.com/go-playground/validator/v10"
)

func TaskTypeCustomRule() validator.CustomRule {
	return validator.CustomRule{
		Tag: tagTaskType,
		Fn:  validateTaskType,
	}
}

func validateTaskType(fl gpv.FieldLevel) bool {
	value := fl.Field().Interface()

	t, ok := value.(models.TaskType)
	if !ok || !t.IsValid() {
		return false
	}

	return true
}
