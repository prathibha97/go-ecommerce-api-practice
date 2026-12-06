package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/prathibha97/ecommerce-api/internal/order"
	"github.com/prathibha97/ecommerce-api/internal/product"
	"github.com/prathibha97/ecommerce-api/internal/user"
)

func newHandler(ctx context.Context) (http.Handler, error) {
	userRepo := user.NewMemoryRepository()
	productRepo := product.NewMemoryRepository()
	orderRepo := order.NewMemoryRepository()

	if err := product.Seed(ctx, productRepo); err != nil {
		return nil, fmt.Errorf("seed users: %w", err)
	}

	if err := user.Seed(ctx, userRepo); err != nil {
		return nil, fmt.Errorf("seed products: %w", err)
	}

	userSvc := user.NewService(userRepo)
	productSvc := product.NewService(productRepo)
	orderSvc := order.NewService(orderRepo, productRepo, userRepo)

	mux := http.NewServeMux()

	user.NewHandler(userSvc).RegisterRoutes(mux)
	order.NewHandler(orderSvc).RegisterRoutes(mux)
	product.NewHandler(productSvc).RegisterRoutes(mux)

	return mux, nil

}
