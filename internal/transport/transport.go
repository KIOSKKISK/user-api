package transport

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"user-api/internal/service"
	"user-api/internal/service/dto"
)

type UserTransport struct {
	service *service.UserService
}

func (t *UserTransport) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := t.service.GetAll(r.Context())
	if err != nil {
		writeServerError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	encoder := json.NewEncoder(w)
	err = encoder.Encode(users)

	if err != nil {
		log.Print(err)
	}
}

func (t *UserTransport) createUsers(w http.ResponseWriter, r *http.Request) {
	var u dto.CreateUserRequest

	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	user, err := t.service.Create(r.Context(), u)
	if err != nil {
		if errors.Is(err, service.ErrEmptyName) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			writeServerError(w, err)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, user.Name)
}

func (t *UserTransport) updateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	var req dto.UpdateUserRequest

	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	req.ID = id
	err = t.service.Update(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrEmptyName) || errors.Is(err, service.ErrUserNotFound) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			writeServerError(w, err)
		}
		return
	}

	fmt.Fprintln(w, "Пользователь обновлён")
}

func (t *UserTransport) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	err = t.service.Delete(r.Context(), dto.DeleteUserRequest{ID: id})
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			writeServerError(w, err)
		}
		return
	}

	fmt.Fprintln(w, "Пользователь удалён")
}

func NewUserTransport(srv *service.UserService) *UserTransport {
	return &UserTransport{
		service: srv,
	}
}

func writeServerError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
}

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ОК")
}

func (t *UserTransport) RegisterRoutes() {
	http.HandleFunc("/health", health)
	http.HandleFunc("GET /users", t.listUsers)
	http.HandleFunc("POST /users", t.createUsers)
	http.HandleFunc("PUT /users/{id}", t.updateUser)
	http.HandleFunc("DELETE /users/{id}", t.deleteUser)
}
