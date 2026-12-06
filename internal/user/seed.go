package user

import (
	"context"
	"fmt"
)

var customers = []User{
	{ID: "dfd4f620-1c60-4ddc-bb0b-7a10b2b96093", Name: "James"},
	{ID: "dfd4f620-1c60-4ddc-bb0b-7a10b2b96094", Name: "John"},
	{ID: "dfd4f620-1c60-4ddc-bb0b-7a10b2b96095", Name: "Jane"},
}

func Seed(ctx context.Context, repo Repository) error {
	for _, u := range customers {
		if err := repo.Create(ctx, u); err != nil {
			return fmt.Errorf("seed user: %w", err)
		}
	}
	return nil
}
