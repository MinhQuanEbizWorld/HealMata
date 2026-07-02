package errors

import "errors"

const (
	AUTH_INTERNAL_ERROR   = "AUTH_INTERNAL_ERROR"
	AUTH_BAD_REQUEST      = "AUTH_BAD_REQUEST"
	AUTH_UNAUTHORIZED     = "AUTH_UNAUTHORIZED"
	AUTH_FORBIDDEN        = "AUTH_FORBIDDEN"
	AUTH_VALIDATION_ERROR = "AUTH_VALIDATION_ERROR"

	AUTH_REG_001 = "AUTH_REG_001"
	AUTH_REG_002 = "AUTH_REG_002"
	AUTH_REG_003 = "AUTH_REG_003"
	AUTH_REG_004 = "AUTH_REG_004"
	AUTH_REG_005 = "AUTH_REG_005"
)

var (
	ErrEmailExists   = errors.New("EMAIL_EXISTS")
	ErrPhoneExists   = errors.New("PHONE_EXISTS")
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
