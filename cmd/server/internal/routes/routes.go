package routes

import (
	"net/http"

	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/handlers"
)

func RegisterRoutes(productHandler *handlers.ProductHandler) {

http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		productHandler.GetProducts(w, r)

	case http.MethodPost:
		productHandler.CreateProduct(w, r)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"running"}`))
	})
}