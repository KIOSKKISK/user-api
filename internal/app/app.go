package app

import (
	"log"
	"net/http"
	"user-api/internal/repository"
	"user-api/internal/service"
	"user-api/internal/transport"
)

func Run() {
	repo := repository.NewUserRepository()

	srv := service.NewUserService(repo)

	tr := transport.NewUserTransport(srv)

	tr.RegisterRoutes()

	log.Fatal(http.ListenAndServe(":8081", nil))
}
