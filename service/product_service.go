package service

import (
	"xpanca/models"
	"xpanca/repository"
)

type ProductService struct {
	Repo *repository.ProductRepository
}

// Constructor
func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{Repo: repo}
}

// Get all products
func (s *ProductService) GetAllProducts() ([]models.Product, error) {
	return s.Repo.GetAllProducts()
}

// Get product by ID
func (s *ProductService) GetProductByID(id uint) (*models.Product, error) {
	return s.Repo.GetProductByID(id)
}

// Create product
func (s *ProductService) CreateProduct(product *models.Product) error {
	return s.Repo.CreateProduct(product)
}

// Update product
func (s *ProductService) UpdateProduct(id uint, product *models.Product) error {
	return s.Repo.UpdateProduct(id, product)
}

// Delete product
func (s *ProductService) DeleteProduct(id uint) error {
	return s.Repo.DeleteProduct(id)
}
