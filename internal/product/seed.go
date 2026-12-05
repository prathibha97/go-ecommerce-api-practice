package product

import (
	"context"
	"fmt"
	"time"
)

var catalog = []Product{
	{ID: "cf31c6bb-27ab-4753-a46a-68042c4a6081", Name: "Laptop", PriceCents: 2499, Stock: 25},
	{ID: "583833b8-bcad-4bb4-a0f2-bffcc4da9318", Name: "Mechanical keyboard", PriceCents: 8999, Stock: 50},
	{ID: "d3004293-4d68-48c2-9760-aaf274efb9a7", Name: "Monitor", PriceCents: 22900, Stock: 10},
	{ID: "db9a376a-e76f-4ddc-a332-450560a488c2", Name: "USB-C Hub", PriceCents: 3999, Stock: 0},
}

func Seed(ctx context.Context, r Repository) error {

	for _, p := range catalog {
		p.CreatedAt = time.Now().UTC()
		_, err := r.Create(ctx, p)
		if err != nil {
			return fmt.Errorf("seed product: %w", err)
		}
	}
	return nil
}
