package order

import "errors"

var (
	ErrNotFound       = errors.New("order not found")
	ErrUserIdRequired = errors.New("userId is required")
)

type Order struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
}

type OrderCreatePayload struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
}
