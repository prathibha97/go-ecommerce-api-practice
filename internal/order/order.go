package order

import (
	"errors"
	"time"
)

var (
	ErrNotFound        = errors.New("order not found")
	ErrProductNotFound = errors.New("product not found")
	ErrUserIdRequired  = errors.New("userId is required")
	ErrItemsRequired	 = errors.New("items are required")
	ErrInvalidQuantity	= errors.New("quantity must be greater than 0")
)

type Status string

const StuatusPending Status = "pending"

type Order struct {
	ID        string      `json:"id"`
	UserID    string      `json:"userId"`
	Status    Status      `json:"status"`
	Items     []OrderItem `json:"items"`
	CreatedAt time.Time   `json:"createdAt"`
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

type OrderItem struct {
	ID         string    `json:"id"`
	ProductId  string    `json:"productId"`
	OrderId    string    `json:"orderId"`
	PriceCents int       `json:"price"`
	Quantity  int    `json:"quantity"`
	CreatedAt  time.Time `json:"createdAt"`
}
