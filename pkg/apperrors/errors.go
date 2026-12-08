package apperrors

import "fmt"

type Type string

const (
	TypeValidation       Type = "Validation"
	TypeNotFound         Type = "NotFound"
	TypeConflict         Type = "Conflict"
	TypeInternal         Type = "Internal"
	TypeUnauthorized     Type = "Unauthorized"
	TypePermissionDenied Type = "PermissionDenied"
	TypePluginExecution  Type = "PluginExecutionError"
	TypeTimeout          Type = "Timeout"
)

type AppError struct {
	Type    Type     `json:"type"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
	err     error    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.err
}

func New(errType Type, message string) *AppError {
	return &AppError{Type: errType, Message: message}
}

func Newf(errType Type, format string, args ...interface{}) *AppError {
	return &AppError{Type: errType, Message: fmt.Sprintf(format, args...)}
}

func Wrap(err error, errType Type, message string) *AppError {
	return &AppError{Type: errType, Message: message, err: err}
}

func Wrapf(err error, errType Type, format string, args ...interface{}) *AppError {
	return &AppError{Type: errType, Message: fmt.Sprintf(format, args...), err: err}
}

func (e *AppError) WithDetails(details []string) *AppError {
	e.Details = details
	return e
}
