package service

import (
	"context"

	"user-api/internal/domain"
)

type UserRepository interface {
	GetAll(ctx context.Context) ([]domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
	Update(ctx context.Context, id int, name string) (bool, error)
	Delete(ctx context.Context, id int) (bool, error)
}
