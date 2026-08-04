package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError is a structured application error with HTTP status.
type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

// Predefined errors
var (
	ErrNotFound         = &AppError{Code: http.StatusNotFound, Message: "resource not found"}
	ErrInvalidInput     = &AppError{Code: http.StatusBadRequest, Message: "invalid input"}
	ErrInternal         = &AppError{Code: http.StatusInternalServerError, Message: "internal server error"}
	ErrConflict         = &AppError{Code: http.StatusConflict, Message: "resource already exists"}
	ErrUnprocessable    = &AppError{Code: http.StatusUnprocessableEntity, Message: "unprocessable entity"}
)

// New creates a new AppError.
func New(code int, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, Err: cause}
}

func NotFound(resource string) *AppError {
	return &AppError{Code: http.StatusNotFound, Message: fmt.Sprintf("%s not found", resource)}
}

func BadRequest(message string) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: message}
}

func Internal(cause error) *AppError {
	return &AppError{Code: http.StatusInternalServerError, Message: "internal server error", Err: cause}
}

// IsAppError checks if an error is an AppError.
func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	ok := errors.As(err, &appErr)
	return appErr, ok
}
