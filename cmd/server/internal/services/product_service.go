package services

import (
	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/models"
	"github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService{
	return &ProductService{repo: repo}
}

func (s *ProductService) GetProducts() []models.Products {
	return s.repo.GetAll()
}

func (s *ProductService) CreateProduct(product models.Products) {
	s.repo.Create(product)
}