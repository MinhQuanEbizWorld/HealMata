package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/quantran/healthcare/internal/auth/service"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// RegisterRoutes mounts routes onto an Echo group
func (h *AuthHandler) RegisterRoutes(g *echo.Group) {
	g.GET("/health", h.Health)
}

// Health handles GET /auth/health
func (h *AuthHandler) Health(ctx echo.Context) error {
	return JSONSuccess(ctx, http.StatusOK, map[string]string{
		"status": "ok",
	}, "AUTH_HEALTH_OK")
}
