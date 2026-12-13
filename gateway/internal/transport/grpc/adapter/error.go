package adapter

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	errs "github.com/Nurlan270/task-tracker-go/gateway/internal/errors"

	errdet "google.golang.org/genproto/googleapis/rpc/errdetails"
)

// FromGRPC converts gRPC error into application level error.
func FromGRPC(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		panic(fmt.Sprintf("incompatible gRPC error: %v", err))
	}

	appErr := errs.New(appCode(st.Code()), st.Message())

	//	Check whether there's violations
	for _, detail := range st.Details() {
		badRequest, ok := detail.(*errdet.BadRequest)
		if !ok {
			continue
		}

		for _, v := range badRequest.FieldViolations {
			//	Append each violation to error
			appErr.Violations = append(
				appErr.Violations,
				errs.Violation{
					Key:         v.Field,
					Description: v.Description,
				},
			)
		}
	}

	return appErr
}

func appCode(code codes.Code) errs.Code {
	switch code {
	case codes.InvalidArgument:
		return errs.CodeInvalidArgument

	case codes.Unauthenticated:
		return errs.CodeUnauthenticated

	case codes.PermissionDenied:
		return errs.CodePermissionDenied

	case codes.NotFound:
		return errs.CodeNotFound

	case codes.AlreadyExists:
		return errs.CodeAlreadyExists

	case codes.ResourceExhausted:
		return errs.CodeResourceExhausted

	default:
		return errs.CodeInternal
	}
}
