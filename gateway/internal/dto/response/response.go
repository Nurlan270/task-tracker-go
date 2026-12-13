package response

import "net/http"

type FieldViolation struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Response struct {
	StatusCode int              `json:"-"`
	Message    string           `json:"message"`
	Errors     []FieldViolation `json:"errors,omitempty"`
}

// New builds response with default http.StatusOK and passed message.
func New(msg string) *Response {
	return &Response{
		StatusCode: http.StatusOK,
		Message:    msg,
	}
}

// SetStatusCode sets custom status code to Response.
func (r *Response) SetStatusCode(code int) *Response {
	r.StatusCode = code
	return r
}

// SetViolations sets passed errors to Response.
func (r *Response) SetViolations(violations ...FieldViolation) *Response {
	r.Errors = violations
	return r
}
