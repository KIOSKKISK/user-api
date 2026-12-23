package service

import (
	"errors"
	"user-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) GetAll() []repository.User {
	return s.repo.GetAll()
}

func (s *UserService) Create(u repository.User) (repository.User, error) {
	if u.Name != "" {
		return s.repo.Create(u), nil
	}

	return repository.User{}, errors.New("Имя не может быть пустым")
}

func (s *UserService) Update(id int, name string) error {
	if name == "" {
		return errors.New("Имя не может быть пустым")
	}

	updated := s.repo.Update(id, name)
	if !updated {
		return errors.New("Пользователь не найден")
	}
	return nil
}

func (s *UserService) Delete(id int) error {
	deleted := s.repo.Delete(id)

	if deleted == false {
		return errors.New("Пользователь не найден")
	}

	return nil
}
