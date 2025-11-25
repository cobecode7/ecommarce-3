# 🚀 Go E-Commerce - Running Guide

## ✅ Application Status: RUNNING

### 🌐 Access URLs
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **API Docs**: http://localhost:8080/api/v1/

### 📊 Server Status
- ✅ Frontend: React + TypeScript + Tailwind (Port 3000)
- ✅ Backend: Go + Gin + PostgreSQL (Port 8080)
- ✅ Database: PostgreSQL (Port 5433)

### 🧪 Quick Tests

#### Test Backend API:
```bash
# Health check
curl http://localhost:8080/health

# Get all products
curl http://localhost:8080/api/v1/products

# Search products
curl "http://localhost:8080/api/v1/products/search?q=laptop"
```

#### Test Frontend:
Open your browser: http://localhost:3000

### 🔧 Process Management

#### Check Running Processes:
```bash
# Backend PID
cat /tmp/backend.pid

# Frontend PID
cat /tmp/frontend.pid

# View logs
tail -f /tmp/backend.log
tail -f /tmp/frontend.log
```

#### Stop Servers:
```bash
# Stop backend
kill $(cat /tmp/backend.pid)

# Stop frontend
kill $(cat /tmp/frontend.pid)
```

#### Restart Servers:
```bash
# Restart backend
cd /home/saleh/projects/coplit/3/go-ecommerce/backend
go run cmd/api/main.go

# Restart frontend
cd /home/saleh/projects/coplit/3/go-ecommerce/frontend
npm start
```

### 📝 Sample User Credentials
Create new users via registration form, or use these test credentials:
- Email: test@example.com
- Password: password123

### 🎨 Features to Test

1. **Homepage** (http://localhost:3000)
   - Hero section with gradients
   - Featured products
   - Hover effects

2. **Products Page**
   - Search functionality
   - Category filter
   - Product details

3. **Authentication**
   - Register new user
   - Login
   - Protected routes

4. **Shopping Cart**
   - Add to cart (with toast!)
   - Adjust quantities
   - Checkout

5. **Orders**
   - View order history
   - Order status tracking

### 🛠️ Troubleshooting

#### Backend not responding:
```bash
# Check if running
curl http://localhost:8080/health

# Restart
cd backend && go run cmd/api/main.go
```

#### Frontend not loading:
```bash
# Check status
curl http://localhost:3000

# Restart
cd frontend && npm start
```

#### Database issues:
```bash
# Check Docker container
docker ps | grep ecommerce_postgres

# Restart database
docker restart $(docker ps -q -f name=ecommerce_postgres)
```

### 📞 Support
All systems operational! Enjoy your professional e-commerce platform! ��
