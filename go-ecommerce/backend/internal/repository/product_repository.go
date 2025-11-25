package repository

import (
	"github.com/ecommerce/backend/internal/models"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create creates a new product
func (r *ProductRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

// FindAll returns all products with optional filters
func (r *ProductRepository) FindAll(category string, minPrice, maxPrice float64) ([]models.Product, error) {
	var products []models.Product
	query := r.db.Model(&models.Product{})

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if minPrice > 0 {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice > 0 {
		query = query.Where("price <= ?", maxPrice)
	}

	err := query.Find(&products).Error
	return products, err
}

// FindByID finds a product by ID
func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// Search searches products by name or description
func (r *ProductRepository) Search(keyword string) ([]models.Product, error) {
	var products []models.Product
	query := "%" + keyword + "%"
	err := r.db.Where("name ILIKE ? OR description ILIKE ?", query, query).Find(&products).Error
	return products, err
}

// Update updates a product
func (r *ProductRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

// Delete deletes a product (soft delete)
func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

// UpdateStock updates product stock
func (r *ProductRepository) UpdateStock(id uint, quantity int) error {
	return r.db.Model(&models.Product{}).Where("id = ?", id).Update("stock", quantity).Error
}
