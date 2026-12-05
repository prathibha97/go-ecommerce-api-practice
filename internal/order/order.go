package order

import (
	"errors"
	"time"
)

var (
	ErrNotFound       = errors.New("order not found")
	ErrUserIdRequired = errors.New("userId is required")
)

type Status string

const StuatusPending Status = "pending"

type Order struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Status    Status    `json:"status"`
	Createdat time.Time `json:"createdAt"`
}

type OrderItemInput struct {
	ProductId string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type OrderCreatePayload struct {
	ID     string           `json:"id"`
	UserID string           `json:"userId"`
	Items  []OrderItemInput `json:"items"`
}

