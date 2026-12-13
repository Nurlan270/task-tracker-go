package validator

import "fmt"

type FieldViolation struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrValidation struct {
	errors []FieldViolation
}

func (e *ErrValidation) Error() string {
	return fmt.Sprintf("validation errors: %s", e.errors)
}

func (e *ErrValidation) GetErrors() []FieldViolation {
	return e.errors
}
