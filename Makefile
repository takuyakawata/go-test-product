# Makefile for Academic Blockchain Service (Root Level)

.PHONY: help dev build up down clean backend-test frontend-dev backend-dev docker-db-only

# Default target
help:
	@echo "Academic Blockchain Service - Development Commands"
	@echo ""
	@echo "Development:"
	@echo "  dev              - Start full development environment (frontend + backend + database)"
	@echo "  frontend-dev     - Start only frontend in development mode"
	@echo "  backend-dev      - Start only backend in development mode"
	@echo "  docker-db-only   - Start only PostgreSQL database with Docker"
	@echo ""
	@echo "Docker:"
	@echo "  up               - Start all services with Docker Compose"
	@echo "  down             - Stop all Docker services"
	@echo "  build            - Build all Docker images"
	@echo ""
	@echo "Backend:"
	@echo "  backend-test     - Run backend tests"
	@echo "  backend-setup    - Setup backend database"
	@echo ""
	@echo "Maintenance:"
	@echo "  clean            - Clean up build artifacts and Docker volumes"
	@echo "  logs             - View Docker logs"

# Development commands
dev:
	@echo "🚀 Starting full development environment..."
	make docker-db-only
	@echo "Waiting for database to be ready..."
	@sleep 5
	@echo "Starting backend and frontend..."
	@make backend-dev &
	@make frontend-dev

frontend-dev:
	@echo "🎨 Starting frontend development server..."
	cd frontend && npm run dev

backend-dev:
	@echo "🔧 Starting backend development server..."
	cd backend && go run cmd/api/main.go

docker-db-only:
	@echo "🐘 Starting PostgreSQL database..."
	cd backend && docker-compose up -d postgres

# Docker commands
up:
	docker-compose up -d

down:
	docker-compose down

build:
	docker-compose build

# Backend commands
backend-test:
	@echo "🧪 Running backend tests..."
	cd backend && make test

backend-setup:
	@echo "🏗️ Setting up backend database..."
	cd backend && ./docker-setup.sh

# Maintenance
clean:
	@echo "🧹 Cleaning up..."
	docker-compose down -v
	docker system prune -f
	cd backend && make clean 2>/dev/null || true
	cd frontend && rm -rf .next node_modules 2>/dev/null || true

logs:
	docker-compose logs -f

# Install dependencies
install:
	@echo "📦 Installing dependencies..."
	cd backend && go mod tidy
	cd frontend && npm install