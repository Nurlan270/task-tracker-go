package adapter

import (
	"errors"
	"net/http"

	"github.com/Nurlan270/task-tracker-go/gateway/internal/dto/response"
	errs "github.com/Nurlan270/task-tracker-go/gateway/internal/errors"
)

// ToHTTP converts application level error into HTTP response.
func ToHTTP(err error) *response.Response {
	var appErr *errs.Error

	if !errors.As(err, &appErr) {
		appErr = errs.Wrap(
			errs.CodeInternal,
			"Internal server error",
			err,
		)
	}

	statusCode := httpStatus(appErr.Code)

	violations := make([]response.FieldViolation, 0, len(appErr.Violations))
	if len(appErr.Violations) > 0 {
		for _, v := range appErr.Violations {
			violations = append(violations, response.FieldViolation{
				Field:   v.Key,
				Message: v.Description,
			})
		}
	}

	return response.New(appErr.Message).
		SetStatusCode(statusCode).
		SetViolations(violations...)
}

func httpStatus(code errs.Code) int {
	switch code {
	case errs.CodeInvalidArgument:
		return http.StatusBadRequest

	case errs.CodeUnauthenticated:
		return http.StatusUnauthorized

	case errs.CodePermissionDenied:
		return http.StatusForbidden

	case errs.CodeNotFound:
		return http.StatusNotFound

	case errs.CodeAlreadyExists:
		return http.StatusConflict

	case errs.CodeResourceExhausted:
		return http.StatusTooManyRequests

	default:
		return http.StatusInternalServerError
	}
}
