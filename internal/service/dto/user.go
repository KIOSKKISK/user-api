package dto

type CreateUserRequest struct {
	Name string
}

type CreateUserResponse struct {
	ID   int
	Name string
}

type UpdateUserRequest struct {
	ID   int
	Name string
}

type UserListItem struct {
	ID   int
	Name string
}

type DeleteUserRequest struct {
	ID int
}
