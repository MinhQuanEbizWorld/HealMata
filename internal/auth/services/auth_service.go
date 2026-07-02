package services

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/quantran/healthcare/internal/auth/dto"
	"github.com/quantran/healthcare/internal/auth/repositories"
	"github.com/quantran/healthcare/internal/auth/validators"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo repositories.Querier
}

func NewAuthService(repo repositories.Querier) *AuthService {
	return &AuthService{repo: repo}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequestDTO) (dto.RegisterResponseDTO, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.RegisterResponseDTO{}, err
	}

	var email pgtype.Text
	var phone pgtype.Text
	if validators.IsEmail(req.Identifier) {
		email = pgtype.Text{String: req.Identifier, Valid: true}
	} else {
		phone = pgtype.Text{String: req.Identifier, Valid: true}
	}

	_, err = s.repo.RegisterUser(ctx, repositories.RegisterUserParams{
		Fullname:            req.FullName,
		Email:               email,
		Phone:               phone,
		Avatarurl:           pgtype.Text{Valid: false},
		Status:              pgtype.Text{String: "active", Valid: true},
		Firstsetupcompleted: pgtype.Bool{Bool: false, Valid: true},
		Password:            string(hashedPassword),
		Createdat:           pgtype.Timestamp{Time: time.Now(), Valid: true},
		Updatedat:           pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "users_email_key":
				return dto.RegisterResponseDTO{}, errors.New("EMAIL_EXISTS")
			case "users_phone_key":
				return dto.RegisterResponseDTO{}, errors.New("PHONE_EXISTS")
			}
		}
		return dto.RegisterResponseDTO{}, err
	}

	return dto.RegisterResponseDTO{
		AccessToken:  "mock-access-token",
		RefreshToken: "mock-refresh-token",
		ExpiresIn:    3600,
	}, nil
}
