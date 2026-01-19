.PHONY: build run test coverage clean docker-build docker-run lint help

# Variables
APP_NAME := addressbook-api
GO_FILES := $(shell find . -name '*.go' -not -path "./vendor/*")
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

# Default target
.DEFAULT_GOAL := help

## Build the application
build:
	@echo "Building $(APP_NAME)..."
	@go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(APP_NAME) ./cmd/server

## Run the application
run:
	@go run ./cmd/server

## Run all tests
test:
	@echo "Running tests..."
	@go test ./... -v

## Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out -covermode=atomic
	@go tool cover -func=coverage.out
	@echo ""
	@echo "Coverage report generated: coverage.out"

## Generate HTML coverage report
coverage-html: coverage
	@go tool cover -html=coverage.out -o coverage.html
	@echo "HTML coverage report generated: coverage.html"

## Run tests and verify coverage threshold (80%)
coverage-check: coverage
	@echo ""
	@echo "Checking coverage threshold..."
	@COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | tr -d '%'); \
	echo "Total coverage: $$COVERAGE%"; \
	if [ $$(echo "$$COVERAGE < 80" | bc) -eq 1 ]; then \
		echo "ERROR: Coverage is below 80%"; \
		exit 1; \
	else \
		echo "OK: Coverage meets threshold"; \
	fi

## Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(APP_NAME) coverage.out coverage.html
	@go clean

## Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest --build-arg VERSION=$(VERSION) .

## Run Docker container
docker-run:
	@echo "Running Docker container..."
	@docker run -p 8080:8080 $(APP_NAME):latest

## Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

## Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

## Show help
help:
	@echo "Available targets:"
	@echo ""
	@echo "  build         - Build the application"
	@echo "  run           - Run the application locally"
	@echo "  test          - Run all tests"
	@echo "  coverage      - Run tests with coverage report"
	@echo "  coverage-html - Generate HTML coverage report"
	@echo "  coverage-check - Verify coverage meets 80% threshold"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run Docker container"
	@echo "  lint          - Run linter"
	@echo "  deps          - Download dependencies"
	@echo "  help          - Show this help message"
