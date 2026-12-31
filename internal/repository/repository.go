package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"user-api/internal/domain"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (repo *UserRepository) GetAll(ctx context.Context) ([]domain.User, error) {
	rows, err := repo.pool.Query(ctx, "SELECT id, name FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.ID, &user.Name); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read users: %w", err)
	}
	return users, nil
}

func (repo *UserRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	err := repo.pool.QueryRow(ctx, "INSERT INTO users (name) VALUES ($1) RETURNING id, name", user.Name).
		Scan(&user.ID, &user.Name)
	if err != nil {
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}
	return user, nil
}

func (repo *UserRepository) Update(ctx context.Context, id int, name string) (bool, error) {
	result, err := repo.pool.Exec(ctx, "UPDATE users SET name = $1 WHERE id = $2", name, id)
	if err != nil {
		return false, fmt.Errorf("update user: %w", err)
	}
	return result.RowsAffected() > 0, nil
}

func (repo *UserRepository) Delete(ctx context.Context, id int) (bool, error) {
	result, err := repo.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return false, fmt.Errorf("delete user: %w", err)
	}
	return result.RowsAffected() > 0, nil
}
