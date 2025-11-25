package main

import (
	"log"
	"net/http"

	"github.com/ecommerce/backend/internal/config"
	"github.com/ecommerce/backend/internal/handlers"
	"github.com/ecommerce/backend/internal/middleware"
	"github.com/ecommerce/backend/internal/models"
	"github.com/ecommerce/backend/internal/repository"
	"github.com/ecommerce/backend/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Connect to database
	if err := config.ConnectDatabase(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate database models
	db := config.GetDB()
	if err := db.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("✅ Database migration completed successfully!")

	// Set JWT secret for middleware
	middleware.SetJWTSecret(cfg.JWTSecret)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
	productService := service.NewProductService(productRepo)
	orderService := service.NewOrderService(orderRepo, productRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	productHandler := handlers.NewProductHandler(productService)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Seed data (optional - for development)
	seedData(db)

	// Initialize Gin router
	router := gin.Default()

	// Apply CORS middleware
	router.Use(middleware.CORSMiddleware(cfg.AllowedOrigins))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"message": "Go E-Commerce API is running",
			"version": "1.0.0",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes
		v1.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Welcome to Go E-Commerce API v1",
				"endpoints": gin.H{
					"health":   "/health",
					"auth":     "/api/v1/auth/*",
					"products": "/api/v1/products",
					"orders":   "/api/v1/orders (requires auth)",
				},
			})
		})

		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/profile", middleware.AuthMiddleware(), authHandler.GetProfile)
		}

		// Product routes
		products := v1.Group("/products")
		{
			products.GET("", productHandler.GetAll)
			products.GET("/search", productHandler.Search)
			products.GET("/:id", productHandler.GetByID)
		}

		// Protected routes (require authentication)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// Order routes
			protected.POST("/orders", orderHandler.Create)
			protected.GET("/orders", orderHandler.GetMyOrders)
			protected.GET("/orders/:id", orderHandler.GetByID)
		}

		// Admin routes
		admin := v1.Group("/admin")
		admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
		{
			// Product management
			admin.POST("/products", productHandler.Create)
			admin.PUT("/products/:id", productHandler.Update)
			admin.DELETE("/products/:id", productHandler.Delete)

			// Order management
			admin.GET("/orders", orderHandler.GetAll)
			admin.PATCH("/orders/:id/status", orderHandler.UpdateStatus)

			// Dashboard
			admin.GET("/dashboard", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"message": "Admin Dashboard",
					"stats": gin.H{
						"total_products": "Use database query",
						"total_orders":   "Use database query",
						"total_users":    "Use database query",
					},
				})
			})
		}
	}

	// Start server
	log.Printf("🚀 Server starting on port %s...", cfg.ServerPort)
	log.Println("📚 API Documentation available at: http://localhost:" + cfg.ServerPort + "/api/v1/")
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// seedData creates sample data for development/testing
func seedData(db *gorm.DB) {
	var count int64

// Check if products already exist
db.Model(&models.Product{}).Count(&count)
if count > 0 {
log.Println("📊 Seed data already exists, skipping...")
return
}

log.Println("🌱 Seeding database with sample data...")

// Create sample products
products := []models.Product{
{
Name:        "Smartphone XYZ",
Description: "Latest smartphone with advanced features",
Price:       599.99,
Stock:       50,
Category:    "Electronics",
ImageURL:    "https://via.placeholder.com/300x300?text=Smartphone",
},
{
Name:        "Laptop Pro 15",
Description: "High-performance laptop for professionals",
Price:       1299.99,
Stock:       30,
Category:    "Electronics",
ImageURL:    "https://via.placeholder.com/300x300?text=Laptop",
},
{
Name:        "Wireless Headphones",
Description: "Premium noise-cancelling headphones",
Price:       199.99,
Stock:       100,
Category:    "Electronics",
ImageURL:    "https://via.placeholder.com/300x300?text=Headphones",
},
{
Name:        "Smart Watch",
Description: "Fitness tracking smartwatch with GPS",
Price:       249.99,
Stock:       75,
Category:    "Electronics",
ImageURL:    "https://via.placeholder.com/300x300?text=Watch",
},
{
Name:        "Gaming Mouse",
Description: "RGB gaming mouse with programmable buttons",
Price:       49.99,
Stock:       150,
Category:    "Accessories",
ImageURL:    "https://via.placeholder.com/300x300?text=Mouse",
},
{
Name:        "Mechanical Keyboard",
Description: "Cherry MX mechanical gaming keyboard",
Price:       129.99,
Stock:       80,
Category:    "Accessories",
ImageURL:    "https://via.placeholder.com/300x300?text=Keyboard",
},
{
Name:        "4K Monitor 27\"",
Description: "Ultra HD 4K monitor with HDR support",
Price:       449.99,
Stock:       40,
Category:    "Electronics",
ImageURL:    "https://via.placeholder.com/300x300?text=Monitor",
},
{
Name:        "USB-C Hub",
Description: "7-in-1 USB-C hub with multiple ports",
Price:       39.99,
Stock:       200,
Category:    "Accessories",
ImageURL:    "https://via.placeholder.com/300x300?text=USB-Hub",
},
{
Name:        "Webcam HD",
Description: "1080p HD webcam for video conferencing",
Price:       79.99,
Stock:       120,
Category:    "Electronics",
ImageURL:    "https://via.placeholder.com/300x300?text=Webcam",
},
{
Name:        "Portable SSD 1TB",
Description: "Fast portable SSD with USB 3.2",
Price:       159.99,
Stock:       90,
Category:    "Storage",
ImageURL:    "https://via.placeholder.com/300x300?text=SSD",
},
}

if err := db.Create(&products).Error; err != nil {
log.Printf("⚠️ Warning: Could not seed products: %v\n", err)
} else {
log.Printf("✅ Seeded %d products successfully!\n", len(products))
}
}
