package service

import (
	"context"
	"errors"

	"user-api/internal/domain"
	"user-api/internal/service/dto"
)

var (
	ErrEmptyName    = errors.New("Имя не может быть пустым")
	ErrUserNotFound = errors.New("Пользователь не найден")
)

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetAll(ctx context.Context) ([]dto.UserListItem, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]dto.UserListItem, len(users))
	for i, user := range users {
		items[i] = dto.UserListItem{
			ID:   user.ID,
			Name: user.Name,
		}
	}
	return items, nil
}

func (s *UserService) Create(ctx context.Context, req dto.CreateUserRequest) (dto.CreateUserResponse, error) {
	if req.Name == "" {
		return dto.CreateUserResponse{}, ErrEmptyName
	}

	user, err := s.repo.Create(ctx, domain.User{Name: req.Name})
	if err != nil {
		return dto.CreateUserResponse{}, err
	}
	return dto.CreateUserResponse{
		ID:   user.ID,
		Name: user.Name,
	}, nil
}

func (s *UserService) Update(ctx context.Context, req dto.UpdateUserRequest) error {
	if req.Name == "" {
		return ErrEmptyName
	}

	updated, err := s.repo.Update(ctx, req.ID, req.Name)
	if err != nil {
		return err
	}
	if !updated {
		return ErrUserNotFound
	}
	return nil
}

func (s *UserService) Delete(ctx context.Context, req dto.DeleteUserRequest) error {
	deleted, err := s.repo.Delete(ctx, req.ID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrUserNotFound
	}
	return nil
}
