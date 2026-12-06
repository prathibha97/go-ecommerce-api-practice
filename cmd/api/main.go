package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/prathibha97/go-ecommerce-api-practice/internal/order"
	"github.com/prathibha97/go-ecommerce-api-practice/internal/product"
	"github.com/prathibha97/go-ecommerce-api-practice/internal/user"
)

func main() {

	ctx := context.Background()

	userRepo := user.NewMemoryRepository()
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	productRepo := product.NewMemoryRepository()
	productSvc := product.NewService(productRepo)
	productHandler := product.NewHandler(productSvc)

	orderRepo := order.NewMemoryRepository()
	orderSvc := order.NewService(orderRepo, productRepo, userRepo)
	orderHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()

	userHandler.RegisterRoutes(mux)
	orderHandler.RegisterRoutes(mux)
	productHandler.RegisterRoutes(mux)

	if err := product.Seed(ctx, productRepo); err != nil {
		log.Fatal(err)
	}

	if err := user.Seed(ctx, userRepo); err != nil {
		log.Fatal(err)
	}

	svr := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server is listening")

	if err := svr.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start", "error", err)
	}
}
