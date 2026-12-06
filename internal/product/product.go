package product

import (
	"github.com/prathibha97/go-ecommerce-api-practice/internal/apperror"
	"time"
)

type Product struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	PriceCents int       `json:"price"`
	Stock      int       `json:"stock"`
	CreatedAt  time.Time `json:"createdAt"`
}

var (
	ErrInvalidProduct  = apperror.New(apperror.Invalid, "name is required; price and stock must be non-negative")
	ErrProductNotFound = apperror.New(apperror.NotFound, "product not found")
	ErrOutOfStock      = apperror.New(apperror.Conflict, "not enough stocks")
)
