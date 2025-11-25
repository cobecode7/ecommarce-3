package service

import (
	"errors"

	"github.com/ecommerce/backend/internal/models"
	"github.com/ecommerce/backend/internal/repository"
)

type ProductService struct {
	productRepo *repository.ProductRepository
}

func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

// ProductInput represents product create/update request
type ProductInput struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"required,gte=0"`
	Category    string  `json:"category"`
	ImageURL    string  `json:"image_url"`
}

// GetAll returns all products with optional filters
func (s *ProductService) GetAll(category string, minPrice, maxPrice float64) ([]models.Product, error) {
	return s.productRepo.FindAll(category, minPrice, maxPrice)
}

// GetByID returns a product by ID
func (s *ProductService) GetByID(id uint) (*models.Product, error) {
	return s.productRepo.FindByID(id)
}

// Create creates a new product
func (s *ProductService) Create(input *ProductInput) (*models.Product, error) {
	product := &models.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		Category:    input.Category,
		ImageURL:    input.ImageURL,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}

	return product, nil
}

// Update updates a product
func (s *ProductService) Update(id uint, input *ProductInput) (*models.Product, error) {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("product not found")
	}

	product.Name = input.Name
	product.Description = input.Description
	product.Price = input.Price
	product.Stock = input.Stock
	product.Category = input.Category
	product.ImageURL = input.ImageURL

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

// Delete deletes a product
func (s *ProductService) Delete(id uint) error {
	_, err := s.productRepo.FindByID(id)
	if err != nil {
		return errors.New("product not found")
	}

	return s.productRepo.Delete(id)
}

// Search searches products by keyword
func (s *ProductService) Search(keyword string) ([]models.Product, error) {
	return s.productRepo.Search(keyword)
}
