package handler

import (
	"github.com/labstack/echo/v4"
)

type successResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

type errorResponse struct {
	Success bool           `json:"success"`
	Error   errorDetails   `json:"error"`
}

type errorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSONSuccess sends a standardized success response.
func JSONSuccess(ctx echo.Context, status int, data interface{}, message string) error {
	if data == nil {
		data = map[string]interface{}{}
	}
	return ctx.JSON(status, successResponse{
		Success: true,
		Data:    data,
		Message: message,
	})
}

// JSONError sends a standardized error response.
func JSONError(ctx echo.Context, httpStatus int, errCode string, errMsg string) error {
	return ctx.JSON(httpStatus, errorResponse{
		Success: false,
		Error: errorDetails{
			Code:    errCode,
			Message: errMsg,
		},
	})
}
