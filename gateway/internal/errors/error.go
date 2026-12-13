package errors

import "github.com/Nurlan270/task-tracker-go/gateway/internal/transport/http/message"

// Code is an application level error code.
type Code string

// List of all error codes.
const (
	CodeInvalidArgument   Code = "INVALID_ARGUMENT"
	CodeUnauthenticated   Code = "UNAUTHENTICATED"
	CodePermissionDenied  Code = "PERMISSION_DENIED"
	CodeNotFound          Code = "NOT_FOUND"
	CodeAlreadyExists     Code = "ALREADY_EXISTS"
	CodeResourceExhausted Code = "RESOURCE_EXHAUSTED"
	CodeInternal          Code = "INTERNAL"
)

// Violation is an individual error with its description.
type Violation struct {
	//	Identifier of violation
	Key string

	//	Description of why this violation happened
	Description string
}

// Error carries application level error.
type Error struct {
	Code       Code
	Message    string
	Cause      error
	Violations []Violation
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}

	return string(e.Code)
}

func (e *Error) Unwrap() error {
	return e.Cause
}

// New builds error with code and message.
func New(code Code, msg string) *Error {
	return &Error{
		Code:    code,
		Message: msg,
	}
}

// Wrap is similar to New, but it also adds cause of error.
func Wrap(code Code, msg string, cause error) *Error {
	return &Error{
		Code:    code,
		Message: msg,
		Cause:   cause,
	}
}

// NewValidation builds error with CodeInvalidArgument and passed violations.
func NewValidation(violations ...Violation) *Error {
	return &Error{
		Code:       CodeInvalidArgument,
		Message:    "Validation failed",
		Violations: violations,
	}
}

////////////////////////
//	Predefined Errors //
////////////////////////

func NewInvalidArgument() *Error {
	return New(
		CodeInvalidArgument,
		message.ErrBadRequest,
	)
}

func NewResourceExhausted() *Error {
	return New(
		CodeResourceExhausted,
		message.ErrTooManyRequest,
	)
}

func NewPermissionDenied() *Error {
	return New(
		CodePermissionDenied,
		message.ErrForbidden,
	)
}

func NewNotFound() *Error {
	return New(
		CodeNotFound,
		message.ErrNotFound,
	)
}

func NewUnauthenticated() *Error {
	return New(
		CodeUnauthenticated,
		message.ErrUnauthorized,
	)
}

func NewInternal(err error) *Error {
	return Wrap(
		CodeInternal,
		message.ErrInternal,
		err,
	)
}
