package errors

import "errors"

const (
	AUTH_INTERNAL_ERROR   = "AUTH_INTERNAL_ERROR"
	AUTH_BAD_REQUEST      = "AUTH_BAD_REQUEST"
	AUTH_UNAUTHORIZED     = "AUTH_UNAUTHORIZED"
	AUTH_FORBIDDEN        = "AUTH_FORBIDDEN"
	AUTH_VALIDATION_ERROR = "AUTH_VALIDATION_ERROR"
)

var (
	ErrInternalError = errors.New("INTERNAL_ERROR")
)

type AppError struct {
	HTTPStatus int    `json:"-"`
	ErrorCode  string `json:"code"`
	Message    string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(httpStatus int, code string, message string) *AppError {
	return &AppError{
		HTTPStatus: httpStatus,
		ErrorCode:  code,
		Message:    message,
	}
}
