package product

import (
	"context"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu       sync.Mutex
	products map[string]Product
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		products: make(map[string]Product),
	}
}

func (r *MemoryRepository) List(ctx context.Context) ([]Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]Product, 0, len(r.products))
	for _, p := range r.products {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *MemoryRepository) ByID(ctx context.Context, id string) (Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.products[id]
	if !ok {
		return Product{}, ErrProductNotFound
	}
	return p, nil
}

func (r *MemoryRepository) Create(ctx context.Context, p Product) (Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[p.ID] = p
	return p, nil
}

func (r *MemoryRepository) TakeStock(ctx context.Context, quantities map[string]int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, q := range quantities {
		p, ok := r.products[id]
		if !ok {
			return ErrProductNotFound
		}

		if p.Stock < q {
			return ErrOutOfStock
		}

	}

	for id, q := range quantities {
		p := r.products[id]

		p.Stock -= q       // Deduct the stock
		r.products[id] = p // Update the product in the map
	}

	return nil
}
