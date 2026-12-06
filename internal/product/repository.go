package product

import "context"

type Repository interface {
	List(ctx context.Context) ([]Product, error)
	Create(ctx context.Context, p Product) (Product, error)
	ByID(ctx context.Context, id string) (Product, error)
	TakeStock(ctx context.Context, quantities map[string]int) error
}
