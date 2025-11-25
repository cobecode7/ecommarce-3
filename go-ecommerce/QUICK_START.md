# 🚀 Quick Start Guide - Go E-Commerce

## Prerequisites
- Go 1.21+
- Docker & Docker Compose
- Node.js 18+ (for frontend - optional)

## Quick Start

### 1. Clone and Setup
```bash
cd go-ecommerce
cp backend/.env.example backend/.env
```

### 2. Start Database
```bash
make docker-up
# or
cd docker && docker compose up -d postgres
```

### 3. Run Backend
```bash
make backend-run
# or
cd backend && go run cmd/api/main.go
```

The API will be available at: **http://localhost:8080**

## Testing the API

### Register a new user
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Get Products
```bash
curl http://localhost:8080/api/v1/products
```

### Search Products
```bash
curl "http://localhost:8080/api/v1/products/search?q=laptop"
```

### Create Order (with auth token)
```bash
TOKEN="your-jwt-token-here"
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": 1, "quantity": 2},
      {"product_id": 3, "quantity": 1}
    ]
  }'
```

## Database Access

### Connect to PostgreSQL
```bash
docker exec -it ecommerce_postgres psql -U ecommerce_user -d ecommerce_db
```

### Useful SQL Commands
```sql
-- List all tables
\dt

-- View users
SELECT * FROM users;

-- View products
SELECT * FROM products;

-- View orders with details
SELECT o.id, o.status, o.total_price, u.name 
FROM orders o 
JOIN users u ON o.user_id = u.id;
```

## Makefile Commands

```bash
make help              # Show all available commands
make docker-up         # Start PostgreSQL
make docker-down       # Stop all services
make docker-logs       # View Docker logs
make backend-run       # Run backend server
make backend-test      # Run tests
make backend-build     # Build backend binary
make clean             # Clean project
```

## Project Structure

```
backend/
├── cmd/api/main.go              # Entry point
├── internal/
│   ├── config/                  # Configuration
│   ├── handlers/                # HTTP handlers
│   ├── middleware/              # Middleware (auth, cors)
│   ├── models/                  # Data models
│   ├── repository/              # Database layer
│   ├── service/                 # Business logic
│   └── utils/                   # Utilities
├── .env                         # Environment variables
└── go.mod                       # Dependencies
```

## Environment Variables

```env
# Database
DB_HOST=localhost
DB_PORT=5433
DB_USER=ecommerce_user
DB_PASSWORD=ecommerce_pass
DB_NAME=ecommerce_db

# Server
SERVER_PORT=8080
GIN_MODE=debug

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRY=24h

# CORS
ALLOWED_ORIGINS=http://localhost:3000
```

## Sample Data

The application automatically seeds 10 sample products on first run:
- Smartphone XYZ ($599.99)
- Laptop Pro 15 ($1299.99)
- Wireless Headphones ($199.99)
- Smart Watch ($249.99)
- Gaming Mouse ($49.99)
- Mechanical Keyboard ($129.99)
- 4K Monitor 27" ($449.99)
- USB-C Hub ($39.99)
- Webcam HD ($79.99)
- Portable SSD 1TB ($159.99)

## Troubleshooting

### Port 5432 already in use
The project uses port 5433 by default. If you need to change it:
1. Edit `docker/docker-compose.yml`
2. Edit `backend/.env`
3. Restart services: `make docker-down && make docker-up`

### Database connection failed
1. Check if PostgreSQL is running: `docker ps | grep postgres`
2. Check logs: `make docker-logs`
3. Verify credentials in `.env` file

### Build errors
```bash
cd backend
go mod tidy
go build cmd/api/main.go
```

## Security Notes

⚠️ **Before Production:**
1. Change `JWT_SECRET` to a strong random string
2. Set `GIN_MODE=release`
3. Use strong database passwords
4. Enable HTTPS
5. Configure proper CORS origins
6. Review and update security middleware

## API Documentation

All endpoints are documented in the code with Swagger-style comments.

### Public Endpoints
- `GET /health` - Health check
- `POST /api/v1/auth/register` - Register user
- `POST /api/v1/auth/login` - Login user
- `GET /api/v1/products` - List products
- `GET /api/v1/products/:id` - Get product
- `GET /api/v1/products/search` - Search products

### Protected Endpoints (Require JWT)
- `GET /api/v1/auth/profile` - Get user profile
- `POST /api/v1/orders` - Create order
- `GET /api/v1/orders` - List user orders
- `GET /api/v1/orders/:id` - Get order details

### Admin Endpoints (Require Admin Role)
- `POST /api/v1/admin/products` - Create product
- `PUT /api/v1/admin/products/:id` - Update product
- `DELETE /api/v1/admin/products/:id` - Delete product
- `GET /api/v1/admin/orders` - List all orders
- `PATCH /api/v1/admin/orders/:id/status` - Update order status
- `GET /api/v1/admin/dashboard` - Admin dashboard

## Support

For issues or questions:
1. Check this guide
2. Review the README.md
3. Check the code comments
4. Open an issue in the repository

---

**Built with ❤️ using Go Stack**
