package handler

import (
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/quantran/healthcare/internal/auth/dto"
	authErrors "github.com/quantran/healthcare/internal/auth/errors"
	"github.com/quantran/healthcare/internal/auth/service"
)

type AuthHandler struct {
	authService service.AuthService
	validate    *validator.Validate
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validate:    validator.New(),
	}
}

// RegisterRoutes mounts routes onto an Echo group
func (h *AuthHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/health", h.Health)
	g.POST("/register", h.Register)
}

// Health handles GET /auth/health
func (h *AuthHandler) Health(ctx echo.Context) error {
	return JSONSuccess(ctx, http.StatusOK, map[string]string{
		"status": "ok",
	}, "AUTH_HEALTH_OK")
}

// Register handles POST /auth/register
func (h *AuthHandler) Register(ctx echo.Context) error {
	var req dto.RegisterRequestDTO
	if err := ctx.Bind(&req); err != nil {
		return JSONError(ctx, http.StatusBadRequest, authErrors.AUTH_BAD_REQUEST, err.Error())
	}

	if err := h.validate.Struct(req); err != nil {
		// Map validator field validation errors
		ve, ok := err.(validator.ValidationErrors)
		if ok {
			for _, f := range ve {
				switch f.Field() {
				case "FullName":
					return JSONError(ctx, http.StatusUnprocessableEntity, authErrors.AUTH_REG_004, "INVALID_NAME")
				case "Password", "ConfirmPassword":
					return JSONError(ctx, http.StatusUnprocessableEntity, authErrors.AUTH_REG_003, "INVALID_PASSWORD")
				}
			}
		}
		return JSONError(ctx, http.StatusUnprocessableEntity, authErrors.AUTH_VALIDATION_ERROR, err.Error())
	}

	resp, err := h.authService.Register(ctx.Request().Context(), req)
	if err != nil {
		return mapServiceError(ctx, err)
	}

	return JSONSuccess(ctx, http.StatusCreated, resp, "REGISTER_SUCCESS")
}

func mapServiceError(ctx echo.Context, err error) error {
	switch err {
	case authErrors.ErrEmailExists:
		return JSONError(ctx, http.StatusConflict, authErrors.AUTH_REG_001, "EMAIL_EXISTS")
	case authErrors.ErrPhoneExists:
		return JSONError(ctx, http.StatusConflict, authErrors.AUTH_REG_002, "PHONE_EXISTS")
	default:
		// Map other business errors or database/internal exceptions
		if strings.Contains(err.Error(), "EMAIL_EXISTS") {
			return JSONError(ctx, http.StatusConflict, authErrors.AUTH_REG_001, "EMAIL_EXISTS")
		}
		if strings.Contains(err.Error(), "PHONE_EXISTS") {
			return JSONError(ctx, http.StatusConflict, authErrors.AUTH_REG_002, "PHONE_EXISTS")
		}
		return JSONError(ctx, http.StatusInternalServerError, authErrors.AUTH_REG_005, "INTERNAL_ERROR")
	}
}
