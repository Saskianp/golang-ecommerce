package repository

import (
	"xpanca/models"
	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

// Constructor
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

// Get all products
func (r *ProductRepository) GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	err := r.DB.Find(&products).Error
	return products, err
}

// Get product by ID
func (r *ProductRepository) GetProductByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.DB.First(&product, id).Error
	return &product, err
}

// Create product
func (r *ProductRepository) CreateProduct(product *models.Product) error {
	return r.DB.Create(product).Error
}

// Update product
func (r *ProductRepository) UpdateProduct(id uint, product *models.Product) error {
	return r.DB.Model(&models.Product{}).Where("id = ?", id).Updates(product).Error
}

// Delete product
func (r *ProductRepository) DeleteProduct(id uint) error {
	return r.DB.Delete(&models.Product{}, id).Error
}
