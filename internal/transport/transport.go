package transport

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"user-api/internal/repository"
	"user-api/internal/service"
)

type UserTransport struct {
	service *service.UserService
}

func (t *UserTransport) listUsers(w http.ResponseWriter, r *http.Request) {
	users := t.service.GetAll()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	encoder := json.NewEncoder(w)
	err := encoder.Encode(users)

	if err != nil {
		log.Print(err)
	}
}

func (t *UserTransport) createUsers(w http.ResponseWriter, r *http.Request) {
	var u repository.User

	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	user, err := t.service.Create(u)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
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

	var u repository.User

	err = json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	err = t.service.Update(id, u.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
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

	err = t.service.Delete(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	fmt.Fprintln(w, "Пользователь удалён")
}

func NewUserTransport(srv *service.UserService) *UserTransport {
	return &UserTransport{
		service: srv,
	}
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
