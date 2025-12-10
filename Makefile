.PHONY: help build run test lint swagger deps clean

# Variables
APP_NAME = web3-service
MAIN_PATH = ./cmd/api
BINARY_PATH = ./bin/$(APP_NAME)

help:
	@echo "Web3 Service - Makefile Commands"
	@echo ""
	@echo "Development:"
	@echo "  make deps        - Install dependencies"
	@echo "  make build       - Build the binary"
	@echo "  make run         - Run the service locally"
	@echo "  make test        - Run tests"
	@echo "  make lint        - Run linter"
	@echo ""
	@echo "Documentation:"
	@echo "  make swagger     - Generate Swagger documentation"
	@echo "  make swagger-fmt - Format Swagger comments"
	@echo ""
	@echo "Cleanup:"
	@echo "  make clean       - Remove build artifacts"

deps:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies installed!"

build:
	@echo "🔨 Building $(APP_NAME)..."
	go build -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "✅ Build complete: $(BINARY_PATH)"

run:
	@echo "🚀 Starting $(APP_NAME)..."
	go run $(MAIN_PATH)/main.go

test:
	@echo "🧪 Running tests..."
	go test -v ./...

lint:
	@echo "🔍 Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "⚠️  golangci-lint not installed. Install with:"; \
		echo "   go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

swagger:
	@echo "📝 Generating Swagger documentation..."
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g cmd/api/main.go -o docs; \
		echo "✅ Swagger docs generated in ./docs"; \
	else \
		echo "⚠️  swag not installed. Install with:"; \
		echo "   go install github.com/swaggo/swag/cmd/swag@latest"; \
	fi

swagger-fmt:
	@echo "🎨 Formatting Swagger comments..."
	@if command -v swag >/dev/null 2>&1; then \
		swag fmt; \
		echo "✅ Swagger comments formatted"; \
	else \
		echo "⚠️  swag not installed. Install with:"; \
		echo "   go install github.com/swaggo/swag/cmd/swag@latest"; \
	fi

clean:
	@echo "🗑️  Cleaning build artifacts..."
	rm -rf ./bin
	@echo "✅ Clean complete!"
