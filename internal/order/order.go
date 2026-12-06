package order

import (
	"github.com/prathibha97/go-ecommerce-api-practice/internal/apperror"
	"time"
)

var (
	ErrNotFound        = apperror.New(apperror.NotFound, "order not found")
	ErrProductNotFound = apperror.New(apperror.NotFound, "product not found")
	ErrUserIdRequired  = apperror.New(apperror.Invalid, "userId is required")
	ErrItemsRequired   = apperror.New(apperror.Invalid, "items are required")
	ErrInvalidQuantity = apperror.New(apperror.Invalid, "quantity must be greater than 0")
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
	Quantity   int       `json:"quantity"`
	CreatedAt  time.Time `json:"createdAt"`
}
