# On-Demand Container Registry Makefile
BINARY_NAME=registry
BINARY_PATH=bin/$(BINARY_NAME)
MAIN_PATH=./cmd/registry
VERSION?=0.1.0
BUILD_TIME=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Build flags
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

.PHONY: help build test test-unit test-integration test-contract clean lint format deps check install run

help: ## Show this help message
	@echo "On-Demand Container Registry - Make targets:"
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

deps: ## Download dependencies
	go mod tidy
	go mod download

build: ## Build the registry binary
	@echo "Building $(BINARY_NAME) v$(VERSION)..."
	@mkdir -p bin
	go build $(LDFLAGS) -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "Binary built: $(BINARY_PATH)"

install: ## Install the binary to GOPATH/bin
	go install $(LDFLAGS) $(MAIN_PATH)

run: build ## Build and run the registry
	./$(BINARY_PATH) --config=configs/dev-mock.yaml

##@ Testing

test: test-unit test-contract test-integration ## Run all tests

test-unit: ## Run unit tests
	@echo "Running unit tests..."
	go test -v ./tests/unit/...

test-contract: ## Run contract tests
	@echo "Running contract tests..."
	go test -v ./tests/contract/...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v ./tests/integration/...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

##@ Code Quality

lint: ## Run linter
	@if command -v golangci-lint >/dev/null 2>&1; then \
		echo "Running golangci-lint..."; \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not found. Running basic checks..."; \
		go vet ./...; \
		gofmt -l .; \
	fi

format: ## Format code
	@echo "Formatting code..."
	./scripts/format.sh

check: format lint test ## Run format, lint, and test

##@ Docker

docker-build: ## Build Docker image
	docker build -t on-demand-registry:$(VERSION) .
	docker tag on-demand-registry:$(VERSION) on-demand-registry:latest

docker-run: docker-build ## Build and run Docker container
	docker run -p 8080:8080 on-demand-registry:latest

##@ Utilities

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

dev-setup: ## Set up development environment
	@echo "Setting up development environment..."
	@if ! command -v golangci-lint >/dev/null 2>&1; then \
		echo "Installing golangci-lint..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.54.2; \
	fi
	@if ! command -v goimports >/dev/null 2>&1; then \
		echo "Installing goimports..."; \
		go install golang.org/x/tools/cmd/goimports@latest; \
	fi

# Default target
.DEFAULT_GOAL := help