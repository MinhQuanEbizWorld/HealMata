package controllers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/quantran/healthcare/internal/auth/dto"
	"github.com/quantran/healthcare/internal/auth/services"
)

type AuthController struct {
	authService *services.AuthService
	validate    *validator.Validate
}

func NewAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
		validate:    validator.New(),
	}
}

func (c *AuthController) Register(ctx echo.Context) error {
	var req dto.RegisterRequestDTO
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := c.validate.Struct(req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	resp, err := c.authService.Register(ctx.Request().Context(), req)
	if err != nil {
		return mapRegisterError(ctx, err)
	}

	return ctx.JSON(http.StatusCreated, resp)
}

func mapRegisterError(ctx echo.Context, err error) error {
	var responseCode string
	var httpStatus int

	switch err.Error() {
	case "EMAIL_EXISTS":
		httpStatus = http.StatusConflict
		responseCode = "AUTH_REG_001"
	case "PHONE_EXISTS":
		httpStatus = http.StatusConflict
		responseCode = "AUTH_REG_002"
	default:
		httpStatus = http.StatusInternalServerError
		responseCode = "AUTH_REG_005"
	}
	return ctx.JSON(httpStatus, map[string]interface{}{
		"success": false,
		"message": map[string]string{
			"code":    responseCode,
			"message": err.Error(),
		},
	})
}
