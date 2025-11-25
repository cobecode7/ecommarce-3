.PHONY: help setup start stop clean test build docker-up docker-down docker-logs

# Colors for output
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[0;33m
NC := \033[0m # No Color

help: ## عرض هذه المساعدة
	@echo "$(BLUE)════════════════════════════════════════════════════$(NC)"
	@echo "$(GREEN)  Go E-Commerce - أوامر Makefile المتاحة$(NC)"
	@echo "$(BLUE)════════════════════════════════════════════════════$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "$(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'

setup: ## إعداد البيئة الكاملة
	@echo "$(GREEN)🚀 إعداد البيئة...$(NC)"
	@cd backend && go mod download
	@echo "$(GREEN)✅ تم إعداد Backend بنجاح$(NC)"

docker-up: ## تشغيل قاعدة البيانات PostgreSQL
	@echo "$(GREEN)🐳 Starting PostgreSQL...$(NC)"
	@cd docker && docker compose up -d postgres
	@echo "$(GREEN)✅ PostgreSQL is running on port 5432$(NC)"

docker-down: ## إيقاف جميع الخدمات
	@echo "$(YELLOW)🛑 Stopping all services...$(NC)"
	@cd docker && docker compose down

docker-logs: ## عرض سجلات Docker
	@cd docker && docker compose logs -f

docker-clean: ## حذف جميع البيانات والحاويات
	@echo "$(YELLOW)⚠️  Cleaning all Docker data...$(NC)"
	@cd docker && docker compose down -v
	@echo "$(GREEN)✅ Cleaned successfully$(NC)"

backend-run: ## تشغيل Backend
	@echo "$(GREEN)🚀 Starting Backend...$(NC)"
	@cd backend && go run cmd/api/main.go

backend-test: ## تشغيل اختبارات Backend
	@cd backend && go test -v ./...

backend-build: ## بناء Backend
	@echo "$(GREEN)🔨 Building Backend...$(NC)"
	@cd backend && go build -o bin/api cmd/api/main.go
	@echo "$(GREEN)✅ Backend built successfully$(NC)"

frontend-install: ## تثبيت مكتبات Frontend
	@echo "$(GREEN)📦 Installing Frontend dependencies...$(NC)"
	@cd frontend && npm install

frontend-run: ## تشغيل Frontend
	@echo "$(GREEN)🚀 Starting Frontend...$(NC)"
	@cd frontend && npm start

frontend-build: ## بناء Frontend للإنتاج
	@echo "$(GREEN)🔨 Building Frontend...$(NC)"
	@cd frontend && npm run build

start: docker-up backend-run ## تشغيل المشروع الكامل

clean: docker-clean ## تنظيف كامل للمشروع
	@rm -rf backend/bin
	@rm -rf frontend/build
	@echo "$(GREEN)✅ Project cleaned$(NC)"

test: backend-test ## تشغيل جميع الاختبارات

build: backend-build frontend-build ## بناء المشروع الكامل

.DEFAULT_GOAL := help
