package main

import (
	"fmt"
	"net/http"

	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/handlers"
	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/repository"
	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/routes"
	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/services"
)

func main() {
	productRepo := repository.NewProductRepository()
	productService := services.NewProductService(productRepo)
	productHandler := handlers.NewProductHandler(productService)
	routes.RegisterRoutes(productHandler)
	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}