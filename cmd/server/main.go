package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
    "github.com/labstack/echo/v4"

	"github.com/quantran/healthcare/internal/auth/controllers"
	"github.com/quantran/healthcare/internal/auth/repositories"
	"github.com/quantran/healthcare/internal/auth/services"
)

type StatusResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

func main() {

	e := echo.New()

	dbURL := "postgres://postgres:123456@localhost:5432/HealthCare"
	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}	
	defer dbPool.Close()
	
	authRepo := repositories.New(dbPool)
	authService := services.NewAuthService(authRepo)
	authController := controllers.NewAuthController(authService)

	e.POST("/auth/register", authController.Register)

	e.Logger.Fatal(e.Start(":8080"))
}
