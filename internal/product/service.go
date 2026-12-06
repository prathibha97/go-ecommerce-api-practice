package product

import (
	"context"
	"fmt"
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

func (s *Service) List(ctx context.Context) ([]Product, error) {
	return s.repo.List(ctx)
}

func (s *Service) ByID(ctx context.Context, id string) (Product, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, p Product) (Product,error) {
	newProductId := uuid.New().String()
	newProduct := Product{
		ID:         newProductId,
		Name:       p.Name,
		PriceCents: p.PriceCents,
		Stock:      p.Stock,
	}
	p, err := s.repo.Create(ctx, newProduct)
	if err != nil {
		return Product{},fmt.Errorf("create product: %w", err)
	}
	return p, nil
}

// func(s *Service) 