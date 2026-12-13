package message

var (
	ErrInternal         = "Something went wrong, please try again later."
	ErrBadRequest       = "Request is invalid."
	ErrNotFound         = "Requested resource not found."
	ErrMethodNotAllowed = "Method not allowed."
	ErrUnauthorized     = "You are not authorized to perform this action."
	ErrForbidden        = "You are not allowed to perform this action."
	ErrTooManyRequest   = "Too many requests. Please try again later."

	ErrHostMalformed = "Request host is malformed."
)
