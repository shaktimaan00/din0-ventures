.PHONY: all build run test clean docker-up docker-down migrate-up migrate-down seed lint help

# Variables
BINARY_NAME=wallet-service
MAIN_PATH=./cmd/server
DOCKER_COMPOSE=docker-compose
MIGRATE=migrate
DATABASE_URL?=postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable

# Default target
all: build

## Build Commands

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o bin/$(BINARY_NAME) $(MAIN_PATH)

# Run the application
run: build
	@echo "Running $(BINARY_NAME)..."
	@./bin/$(BINARY_NAME)

# Run with hot reload (requires air)
dev:
	@air -c .air.toml

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@go clean

## Test Commands

# Run all tests
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...

# Run tests with coverage report
test-coverage: test
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run short tests only
test-short:
	@go test -v -short ./...

## Docker Commands

# Start all services
docker-up:
	@echo "Starting Docker services..."
	@$(DOCKER_COMPOSE) up -d db
	@echo "Waiting for database to be ready..."
	@sleep 5

# Start all services including app
docker-up-all:
	@echo "Starting all Docker services..."
	@$(DOCKER_COMPOSE) up -d

# Stop all services
docker-down:
	@echo "Stopping Docker services..."
	@$(DOCKER_COMPOSE) down

# Stop and remove volumes
docker-clean:
	@echo "Stopping and cleaning Docker services..."
	@$(DOCKER_COMPOSE) down -v

# View logs
docker-logs:
	@$(DOCKER_COMPOSE) logs -f

# Rebuild containers
docker-rebuild:
	@$(DOCKER_COMPOSE) build --no-cache

## Database Commands

# Run migrations up
migrate-up:
	@echo "Running migrations..."
	@$(MIGRATE) -path ./migrations -database "$(DATABASE_URL)" up

# Run migrations down
migrate-down:
	@echo "Rolling back migrations..."
	@$(MIGRATE) -path ./migrations -database "$(DATABASE_URL)" down 1

# Reset database (down all, up all)
migrate-reset:
	@echo "Resetting database..."
	@$(MIGRATE) -path ./migrations -database "$(DATABASE_URL)" drop -f
	@$(MIGRATE) -path ./migrations -database "$(DATABASE_URL)" up

# Create new migration
migrate-create:
	@read -p "Enter migration name: " name; \
	$(MIGRATE) create -ext sql -dir ./migrations -seq $$name

# Run seed script
seed:
	@echo "Seeding database..."
	@psql "$(DATABASE_URL)" -f ./scripts/seed.sql

# Run migrations via Docker
docker-migrate:
	@$(DOCKER_COMPOSE) --profile tools run --rm migrate

## Code Quality Commands

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	@go mod tidy

## Help

help:
	@echo "Dino Ventures Wallet Service - Makefile Commands"
	@echo ""
	@echo "Build Commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Build and run the application"
	@echo "  make dev            - Run with hot reload (requires air)"
	@echo "  make clean          - Clean build artifacts"
	@echo ""
	@echo "Test Commands:"
	@echo "  make test           - Run all tests with coverage"
	@echo "  make test-coverage  - Generate HTML coverage report"
	@echo "  make test-short     - Run short tests only"
	@echo ""
	@echo "Docker Commands:"
	@echo "  make docker-up      - Start database container"
	@echo "  make docker-up-all  - Start all containers"
	@echo "  make docker-down    - Stop all containers"
	@echo "  make docker-clean   - Stop and remove volumes"
	@echo "  make docker-logs    - View container logs"
	@echo ""
	@echo "Database Commands:"
	@echo "  make migrate-up     - Run migrations"
	@echo "  make migrate-down   - Rollback last migration"
	@echo "  make migrate-reset  - Reset database"
	@echo "  make seed           - Run seed script"
	@echo ""
	@echo "Code Quality:"
	@echo "  make lint           - Run linter"
	@echo "  make fmt            - Format code"
	@echo "  make vet            - Run go vet"
	@echo "  make tidy           - Tidy dependencies"

