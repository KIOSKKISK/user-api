package repository

import "sync"

type User struct {
	ID   int
	Name string
}

type UserRepository struct {
	users   []User
	nextID  int
	usersMu sync.Mutex
}

func (repo *UserRepository) GetAll() []User {
	repo.usersMu.Lock()
	defer repo.usersMu.Unlock()

	users2 := make([]User, len(repo.users))
	copy(users2, repo.users)

	return users2
}

func (repo *UserRepository) Create(u User) User {
	repo.usersMu.Lock()
	defer repo.usersMu.Unlock()
	u.ID = repo.nextID
	repo.nextID++
	repo.users = append(repo.users, u)
	return u
}

func (repo *UserRepository) Update(id int, name string) bool {
	repo.usersMu.Lock()
	defer repo.usersMu.Unlock()
	for i := range repo.users {
		if repo.users[i].ID == id {
			repo.users[i].Name = name
			return true
		}
	}

	return false
}

func (repo *UserRepository) Delete(id int) bool {
	repo.usersMu.Lock()
	defer repo.usersMu.Unlock()
	for i := range repo.users {
		if repo.users[i].ID == id {
			repo.users = append(repo.users[:i], repo.users[i+1:]...)
			return true
		}
	}
	return false
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users:  []User{},
		nextID: 1,
	}
}
