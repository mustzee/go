.PHONY: build install clean test lint run help

# Binary name
BINARY_NAME=k8s-manager
BINARY_PATH=./bin/$(BINARY_NAME)

# Build variables
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags "-s -w"

# Default target
all: build

## build: Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p bin
	@$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_PATH) ./cmd/k8s-manager
	@echo "Build complete: $(BINARY_PATH)"

## install: Install the binary to GOPATH/bin
install: build
	@echo "Installing $(BINARY_NAME)..."
	@$(GO) install $(LDFLAGS) ./cmd/k8s-manager
	@echo "Installed to $(GOPATH)/bin/$(BINARY_NAME)"

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@$(GO) clean
	@echo "Clean complete"

## test: Run tests
test:
	@echo "Running tests..."
	@$(GO) test -v ./...

## lint: Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

## run: Run the application
run: build
	@$(BINARY_PATH)

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	@$(GO) mod download
	@$(GO) mod tidy
	@echo "Dependencies updated"

## build-all: Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p bin
	@GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/k8s-manager
	@GOOS=darwin GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-amd64 ./cmd/k8s-manager
	@GOOS=darwin GOARCH=arm64 $(GO) build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd/k8s-manager
	@GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe ./cmd/k8s-manager
	@echo "Multi-platform build complete"

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
