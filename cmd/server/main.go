package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"github.com/quantran/healthcare/internal/auth/handler"
	"github.com/quantran/healthcare/internal/auth/repository"
	"github.com/quantran/healthcare/internal/auth/service"
)

func main() {

	e := echo.New()

	dbURL := "postgres://postgres:123456@localhost:5432/HealthCare"
	dbPool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbPool.Close()

	authRepo := repository.New(dbPool)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	authGroup := e.Group("/auth")
	authHandler.RegisterRoutes(authGroup)

	e.Logger.Fatal(e.Start(":8080"))
}
