package service

import (
	"github.com/quantran/healthcare/internal/auth/repository"
)

type authService struct {
	repo repository.Querier
}

func NewAuthService(repo repository.Querier) AuthService {
	return &authService{repo: repo}
}
