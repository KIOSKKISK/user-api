package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"user-api/internal/repository"
	"user-api/internal/service"
	"user-api/internal/transport"
)

func Run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("укажи DATABASE_URL для подключения к PostgreSQL")
	}

	connectContext, cancelConnect := context.WithTimeout(context.Background(), 5*time.Second)
	pool, err := pgxpool.New(connectContext, databaseURL)
	if err != nil {
		cancelConnect()
		return fmt.Errorf("configure PostgreSQL: %w", err)
	}
	defer pool.Close()

	err = pool.Ping(connectContext)
	cancelConnect()
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	repo := repository.NewUserRepository(pool)
	srv := service.NewUserService(repo)
	tr := transport.NewUserTransport(srv)
	tr.RegisterRoutes()

	log.Print("HTTP: http://localhost:8081")
	return http.ListenAndServe(":8081", nil)
}
