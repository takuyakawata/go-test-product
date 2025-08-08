# Makefile for Academic Blockchain Service

.PHONY: build test test-verbose test-coverage clean docker-up docker-down docker-setup help

# Build the application
build:
	go build -o bin/api ./cmd/api

# Run all tests
test:
	go test ./...

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -cover ./...

# Run tests and generate coverage report
test-coverage-html:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run specific test
test-auth:
	go test -v ./internal/auth/

# Run only register tests
test-register:
	go test -v -run TestRegister ./internal/auth/

# Test certificate endpoints (requires running server)
test-certificates:
	./test_certificates.sh

# Test student certificate endpoints (requires running server)
test-student-certificates:
	./test_student_certificates.sh

# Clean build artifacts
clean:
	rm -f bin/api coverage.out coverage.html

# Docker commands
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-setup:
	./docker-setup.sh

# Start the application
run:
	go run cmd/api/main.go

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Tidy dependencies
tidy:
	go mod tidy

# Help
help:
	@echo "Available commands:"
	@echo "  build              - Build the application"
	@echo "  test               - Run all tests"
	@echo "  test-verbose       - Run tests with verbose output"
	@echo "  test-coverage      - Run tests with coverage"
	@echo "  test-coverage-html - Generate HTML coverage report"
	@echo "  test-auth          - Run auth package tests"
	@echo "  test-register      - Run register tests specifically"
	@echo "  test-certificates  - Test school certificate endpoints"
	@echo "  test-student-certificates - Test student certificate endpoints"
	@echo "  clean              - Clean build artifacts"
	@echo "  docker-up          - Start PostgreSQL with Docker"
	@echo "  docker-down        - Stop PostgreSQL Docker container"
	@echo "  docker-setup       - Setup PostgreSQL and run migrations"
	@echo "  run                - Start the application"
	@echo "  fmt                - Format code"
	@echo "  lint               - Lint code (requires golangci-lint)"
	@echo "  tidy               - Tidy dependencies"
	@echo "  help               - Show this help"