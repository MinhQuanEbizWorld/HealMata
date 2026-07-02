package service

import (
	"context"
	"github.com/quantran/healthcare/internal/auth/dto"
)

type AuthService interface {
	Register(ctx context.Context, req dto.RegisterRequestDTO) (dto.RegisterResponseDTO, error)
}
