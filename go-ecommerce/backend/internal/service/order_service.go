package service

import (
	"errors"

	"github.com/ecommerce/backend/internal/models"
	"github.com/ecommerce/backend/internal/repository"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// OrderItemInput represents an item in order
type OrderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

// CreateOrderInput represents order creation request
type CreateOrderInput struct {
	Items []OrderItemInput `json:"items" binding:"required,min=1"`
}

// Create creates a new order
func (s *OrderService) Create(userID uint, input *CreateOrderInput) (*models.Order, error) {
	var totalPrice float64
	var orderItems []models.OrderItem

	// Process each item
	for _, item := range input.Items {
		// Get product
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, errors.New("product not found: " + err.Error())
		}

		// Check stock
		if product.Stock < item.Quantity {
			return nil, errors.New("insufficient stock for product: " + product.Name)
		}

		// Calculate price
		itemPrice := product.Price * float64(item.Quantity)
		totalPrice += itemPrice

		// Create order item
		orderItems = append(orderItems, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		})

		// Update stock
		newStock := product.Stock - item.Quantity
		if err := s.productRepo.UpdateStock(product.ID, newStock); err != nil {
			return nil, err
		}
	}

	// Create order
	order := &models.Order{
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     "pending",
		OrderItems: orderItems,
	}

	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}

	// Load relations
	return s.orderRepo.FindByID(order.ID)
}

// GetByUserID returns all orders for a user
func (s *OrderService) GetByUserID(userID uint) ([]models.Order, error) {
	return s.orderRepo.FindByUserID(userID)
}

// GetByID returns an order by ID
func (s *OrderService) GetByID(id uint, userID uint, isAdmin bool) (*models.Order, error) {
	order, err := s.orderRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("order not found")
	}

	// Check ownership (unless admin)
	if !isAdmin && order.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return order, nil
}

// UpdateStatus updates order status (admin only)
func (s *OrderService) UpdateStatus(id uint, status string) error {
	validStatuses := map[string]bool{
		"pending":    true,
		"processing": true,
		"shipped":    true,
		"delivered":  true,
		"cancelled":  true,
	}

	if !validStatuses[status] {
		return errors.New("invalid status")
	}

	return s.orderRepo.UpdateStatus(id, status)
}

// GetAll returns all orders (admin only)
func (s *OrderService) GetAll() ([]models.Order, error) {
	return s.orderRepo.FindAll()
}
