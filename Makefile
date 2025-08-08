.PHONY: help build run stop clean test lint docker-build docker-run docker-stop docker-clean dev-setup

# Default target
help:
	@echo "Azure SSO Gateway - Available Commands:"
	@echo ""
	@echo "Development:"
	@echo "  make dev-setup    - Setup development environment"
	@echo "  make build        - Build Go backend"
	@echo "  make run          - Run backend locally"
	@echo "  make test         - Run tests"
	@echo "  make lint         - Run linting"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build - Build Docker images"
	@echo "  make docker-run   - Run with Docker Compose"
	@echo "  make docker-stop  - Stop Docker containers"
	@echo "  make docker-clean - Clean Docker resources"
	@echo ""
	@echo "Utility:"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make help         - Show this help"

# Development setup
dev-setup:
	@echo "Setting up development environment..."
	@if [ ! -f .env ]; then \
		echo "Creating .env file from template..."; \
		cp .env.example .env 2>/dev/null || echo "Please create .env file with required environment variables"; \
	fi
	@echo "Installing Go dependencies..."
	go mod download
	@echo "Development setup complete!"

# Build Go backend
build:
	@echo "Building Go backend..."
	go build -o bin/azursso main.go
	@echo "Build complete!"

# Run backend locally
run: build
	@echo "Starting backend server..."
	@./bin/azursso

# Stop local server (if running)
stop:
	@echo "Stopping local server..."
	@pkill -f azursso || true

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean
	@echo "Clean complete!"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...
	@echo "Tests complete!"

# Run linting
lint:
	@echo "Running linting..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found. Installing..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.55.2; \
		golangci-lint run; \
	fi

# Docker commands
docker-build:
	@echo "Building Docker images..."
	docker-compose build
	@echo "Docker build complete!"

docker-run: docker-build
	@echo "Starting services with Docker Compose..."
	docker-compose up -d
	@echo "Services started!"
	@echo "Frontend: http://localhost:3000"
	@echo "Backend:  http://localhost:8080"

docker-stop:
	@echo "Stopping Docker containers..."
	docker-compose down
	@echo "Services stopped!"

docker-clean: docker-stop
	@echo "Cleaning Docker resources..."
	docker-compose down -v --remove-orphans
	docker system prune -f
	@echo "Docker cleanup complete!"

# Development with hot reload (requires air)
dev:
	@echo "Starting development server with hot reload..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "Air not found. Installing..."; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

# Check environment variables
check-env:
	@echo "Checking environment variables..."
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found!"; \
		echo "Please create .env file with the following variables:"; \
		echo "AZURE_CLIENT_ID=your-azure-client-id"; \
		echo "AZURE_CLIENT_SECRET=your-azure-client-secret"; \
		echo "AZURE_TENANT_ID=your-azure-tenant-id"; \
		echo "JWT_SECRET=your-jwt-secret"; \
		exit 1; \
	fi
	@echo "Environment variables check complete!"

# Generate go.sum
deps:
	@echo "Updating Go dependencies..."
	go mod tidy
	go mod download
	@echo "Dependencies updated!"

# Security scan
security-scan:
	@echo "Running security scan..."
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "gosec not found. Installing..."; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi

# Format code
format:
	@echo "Formatting Go code..."
	go fmt ./...
	@echo "Code formatting complete!"

# Generate documentation
docs:
	@echo "Generating documentation..."
	@if command -v godoc >/dev/null 2>&1; then \
		godoc -http=:6060 & echo "Documentation available at http://localhost:6060"; \
	else \
		echo "godoc not found. Installing..."; \
		go install golang.org/x/tools/cmd/godoc@latest; \
		godoc -http=:6060 & echo "Documentation available at http://localhost:6060"; \
	fi

# Production build
prod-build:
	@echo "Building for production..."
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/azursso-prod main.go
	@echo "Production build complete!"

# Logs
logs:
	@echo "Showing Docker Compose logs..."
	docker-compose logs -f

# Status
status:
	@echo "Checking service status..."
	docker-compose ps
	@echo ""
	@echo "Health checks:"
	@curl -s http://localhost:8080/health || echo "Backend not responding"
	@curl -s http://localhost:3000/health || echo "Frontend not responding" 