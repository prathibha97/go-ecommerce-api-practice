package order

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/prathibha97/go-ecommerce-api-practice/internal/product"
	"github.com/prathibha97/go-ecommerce-api-practice/internal/user"
)

type Service struct {
	repo     Repository
	products product.Repository
	users    user.Repository
}

func NewService(repo Repository, products product.Repository, users user.Repository) *Service {
	return &Service{
		repo:     repo,
		products: products,
		users:    users,
	}
}

func (s *Service) List(ctx context.Context) ([]Order, error) {
	return s.repo.List(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, payload OrderCreatePayload) (Order, error) {

	if string(payload.UserID) == "" {
		return Order{}, ErrUserIdRequired
	}
	_, err := s.users.ByID(ctx, payload.UserID)
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			return Order{}, fmt.Errorf("error: %w", err)
		}
		return Order{}, err
	}

	if len(payload.Items) == 0 {
		return Order{}, ErrItemsRequired
	}

	items := []OrderItem{}
	newOrderId := uuid.New().String()
	quantities := make(map[string]int)

	for _, item := range payload.Items {
		if item.Quantity <= 0 {
			return Order{}, ErrInvalidQuantity
		}

		// Check if the product already exists in the items slice
		index := slices.IndexFunc(items, func(existing OrderItem) bool {
			return existing.ProductId == item.ProductId
		})

		// If the product already exists, update the quantity instead of adding a new item
		if index != -1 {
			items[index].Quantity += item.Quantity
			quantities[items[index].ProductId] += item.Quantity
			continue
		}

		p, err := s.products.ByID(ctx, item.ProductId)
		if err != nil {
			if errors.Is(err, product.ErrProductNotFound) {
				return Order{}, fmt.Errorf("error: %w", err)
			}
			return Order{}, err
		}
		items = append(items, OrderItem{
			ID:         uuid.New().String(),
			OrderId:    newOrderId,
			ProductId:  p.ID,
			Quantity:   item.Quantity,
			PriceCents: p.PriceCents,
			CreatedAt:  time.Now().UTC(),
		})
		quantities[p.ID] += item.Quantity
	}

	// Prepare a map of product IDs to their total quantities for stock deduction
	if err := s.products.TakeStock(ctx, quantities); err != nil {
		return Order{}, err
	}

	newOrder := Order{
		ID:        newOrderId,
		UserID:    payload.UserID,
		Status:    StuatusPending,
		Items:     items,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, newOrder); err != nil {
		return Order{}, fmt.Errorf("create order: %w", err)
	}
	return newOrder, nil
}
