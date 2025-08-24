.PHONY: help build test clean docker-build docker-up docker-down docker-logs test-integration

# Default target
help:
	@echo "Available commands:"
	@echo "  build          - Build the backend Go application"
	@echo "  test           - Run backend tests"
	@echo "  test-integration - Run integration tests"
	@echo "  docker-build   - Build all Docker images"
	@echo "  docker-up      - Start all services with Docker Compose"
	@echo "  docker-down    - Stop all services"
	@echo "  docker-logs    - Show logs from all services"
	@echo "  clean          - Clean build artifacts"
	@echo "  setup-db       - Initialize database schema"
	@echo "  lint           - Run linters"

# Build the backend
build:
	@echo "Building backend..."
	cd backend && go build -o bin/server cmd/server/main.go

# Run backend tests
test:
	@echo "Running backend tests..."
	cd backend && go test -v ./...

# Run integration tests
test-integration:
	@echo "Running integration tests..."
	cd backend && go test -v -tags=integration ./...

# Build Docker images
docker-build:
	@echo "Building Docker images..."
	docker-compose build

# Start all services
docker-up:
	@echo "Starting services..."
	docker-compose up -d

# Stop all services
docker-down:
	@echo "Stopping services..."
	docker-compose down

# Show logs
docker-logs:
	docker-compose logs -f

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf backend/bin
	rm -rf admin-ui/build
	rm -rf admin-ui/node_modules

# Setup database
setup-db:
	@echo "Setting up database..."
	docker-compose exec postgres psql -U feature_user -d feature_flags -f /docker-entrypoint-initdb.d/init.sql

# Run linters
lint:
	@echo "Running linters..."
	cd backend && golangci-lint run
	cd admin-ui && npm run lint

# Install dependencies
install:
	@echo "Installing backend dependencies..."
	cd backend && go mod download
	@echo "Installing frontend dependencies..."
	cd admin-ui && npm install

# Development mode
dev:
	@echo "Starting development environment..."
	docker-compose up -d postgres redis
	@echo "Starting backend in development mode..."
	cd backend && go run cmd/server/main.go

# Production build
prod-build:
	@echo "Building for production..."
	cd backend && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/server/main.go
	cd admin-ui && npm run build

# Health check
health:
	@echo "Checking service health..."
	curl -f http://localhost:8080/health || echo "API service is not healthy"
	curl -f http://localhost:3000 || echo "Admin UI is not healthy"

# Generate API documentation
docs:
	@echo "Generating API documentation..."
	cd backend && swag init -g cmd/server/main.go

# Database migrations
migrate:
	@echo "Running database migrations..."
	cd backend && go run cmd/migrate/main.go

# Load test
load-test:
	@echo "Running load tests..."
	cd backend && go run cmd/loadtest/main.go
