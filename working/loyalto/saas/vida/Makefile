.PHONY: build run test clean docker-build docker-up docker-down help

# Variables
APP_NAME=vida
DOCKER_COMPOSE=docker-compose

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) ./main.go

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	go run ./main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	go clean

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Docker build
docker-build:
	@echo "Building Docker image..."
	$(DOCKER_COMPOSE) build

# Docker up
docker-up:
	@echo "Starting Docker containers..."
	$(DOCKER_COMPOSE) up -d

# Docker down
docker-down:
	@echo "Stopping Docker containers..."
	$(DOCKER_COMPOSE) down

# Docker logs
docker-logs:
	$(DOCKER_COMPOSE) logs -f vida-api

# Help
help:
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make test           - Run tests"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make deps           - Download dependencies"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-up      - Start Docker containers"
	@echo "  make docker-down    - Stop Docker containers"
	@echo "  make docker-logs    - View Docker logs"

