package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/models"
	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/services"
)

type ProductHandler struct {
	service *services.ProductService
}

func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

//get products
func (h *ProductHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	product := h.service.GetProducts()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

// post products
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request){
var product models.Products
json.NewDecoder(r.Body).Decode(&product)

h.service.CreateProduct(product)
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(product)
}