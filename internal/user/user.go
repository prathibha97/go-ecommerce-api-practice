package user

import "github.com/prathibha97/go-ecommerce-api-practice/internal/apperror"

var (
	ErrNotFound     = apperror.New(apperror.NotFound, "user not found")
	ErrNameRequired = apperror.New(apperror.Invalid, "name is required")
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type CreateUserRequest struct {
	Name string `json:"name"`
}

type UpdateUserRequest struct {
	Name string `json:"name"`
}
