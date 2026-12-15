package todo

import (
	"errors"
	"net/http"
)

const (
	// CodeOK is the success business code.
	CodeOK = "OK"
	// CodeMsgOK is the success message.
	CodeMsgOK = "SUCCESS"

	// CodeParamInvalid means title validation failed.
	CodeParamInvalid = "TODO_001"
	// CodeDescTooLong means description validation failed.
	CodeDescTooLong = "TODO_002"
	// CodeUnauthorized means the login state is missing or expired.
	CodeUnauthorized = "TODO_003"
	// CodeCreateFailed means the persistence failed unexpectedly.
	CodeCreateFailed = "TODO_004"
	// CodeFeatureClosed means the emergency switch is off.
	CodeFeatureClosed = "TODO_005"
)

// TodoError is a business error carrying a stable error code and user message.
type TodoError struct {
	Code    string
	Message string
	cause   error
}

// Error implements the error interface.
func (e *TodoError) Error() string {
	if e.cause != nil {
		return e.Code + ": " + e.Message + ": " + e.cause.Error()
	}
	return e.Code + ": " + e.Message
}

// Unwrap exposes the underlying cause for errors.Is/As.
func (e *TodoError) Unwrap() error {
	return e.cause
}

// NewTodoError builds a business error without a cause.
func NewTodoError(code, message string) *TodoError {
	return &TodoError{Code: code, Message: message}
}

// WrapTodoError builds a business error keeping the underlying cause.
func WrapTodoError(code, message string, cause error) *TodoError {
	return &TodoError{Code: code, Message: message, cause: cause}
}

// AsTodoError extracts a *TodoError from err, if present.
func AsTodoError(err error) (*TodoError, bool) {
	var todoErr *TodoError
	if errors.As(err, &todoErr) {
		return todoErr, true
	}
	return nil, false
}

// httpStatusFor returns the HTTP status paired with a business code.
// oneapi keeps HTTP 200 for all business envelopes (design global convention).
func httpStatusFor(code string) int {
	switch code {
	case CodeOK, CodeParamInvalid, CodeDescTooLong, CodeUnauthorized, CodeCreateFailed, CodeFeatureClosed:
		return http.StatusOK
	default:
		return http.StatusOK
	}
}
