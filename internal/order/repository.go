package order

import "context"

type Repository interface {
	Create(ctx context.Context, payload Order) error
	List(ctx context.Context) ([]Order, error)
	Get(ctx context.Context, id string) (Order, error)
}
