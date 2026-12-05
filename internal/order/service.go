package order

import (
	"context"
	"fmt"
	"time"
	"uuid"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) List(ctx context.Context) ([]Order, error) {
	return s.repo.List(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, payload Order) (Order, error) {
	if string(payload.UserID) == "" {
		return Order{}, ErrUserIdRequired
	}

	newOrderId := uuid.New().String()
	newOrder := Order{
		ID:        newOrderId,
		UserID:    payload.UserID,
		Status:    StuatusPending,
		Createdat: time.Now().UTC(),
	}
	if err := s.repo.Create(ctx, newOrder); err != nil {
		return Order{}, fmt.Errorf("create order: %w", err)
	}
	return newOrder, nil
}
