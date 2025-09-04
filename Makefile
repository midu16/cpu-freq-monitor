# CPU Frequency Monitor Makefile

# Variables
IMAGE_NAME ?= cpu-freq-monitor
IMAGE_TAG ?= latest
REGISTRY ?= quay.io
NAMESPACE ?= midu
FULL_IMAGE_NAME = $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):$(IMAGE_TAG)

# Go variables
GO_VERSION = 1.21
BINARY_NAME_CPU_FREQ = cpu-freq
BINARY_NAME_MONITOR = cpu-freq-monitor

# Default target
.PHONY: all
all: build

# Build Go binaries
.PHONY: build
build:
	@echo "Building Go binaries..."
	GO111MODULE=on go build -o bin/$(BINARY_NAME_CPU_FREQ) ./cmd/cpu-freq
	GO111MODULE=on go build -o bin/$(BINARY_NAME_MONITOR) ./cmd/cpu-freq-monitor
	@echo "Build completed!"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	@echo "Clean completed!"

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	go test ./...

# Run linting
.PHONY: lint
lint:
	@echo "Running linter..."
	golangci-lint run

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Download dependencies
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Build container image with podman
.PHONY: image
image:
	@echo "Building container image with podman..."
	podman build -t $(FULL_IMAGE_NAME) .
	@echo "Image built: $(FULL_IMAGE_NAME)"

# Build and push image
.PHONY: push
push: image
	@echo "Pushing image to registry..."
	podman push $(FULL_IMAGE_NAME)
	@echo "Image pushed: $(FULL_IMAGE_NAME)"

# Run container locally
.PHONY: run
run: image
	@echo "Running container locally..."
	podman run --rm -it --privileged $(FULL_IMAGE_NAME)

# Run monitor container locally
.PHONY: run-monitor
run-monitor: image
	@echo "Running monitor container locally..."
	podman run --rm -it --privileged $(FULL_IMAGE_NAME) ./cpu-freq-monitor

# Deploy to OpenShift
.PHONY: deploy
deploy:
	@echo "Deploying to OpenShift..."
	oc apply -f deployments/
	@echo "Deployment completed!"

# Undeploy from OpenShift
.PHONY: undeploy
undeploy:
	@echo "Undeploying from OpenShift..."
	oc delete -f deployments/
	@echo "Undeployment completed!"

# Show logs
.PHONY: logs
logs:
	@echo "Showing logs..."
	oc logs -f deployment/cpu-freq-monitor

# Development setup
.PHONY: dev-setup
dev-setup: deps
	@echo "Setting up development environment..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Development setup completed!"

# Security scan
.PHONY: security-scan
security-scan: image
	@echo "Running security scan..."
	podman run --rm -v /var/run/docker.sock:/var/run/docker.sock \
		-v $(PWD):/workspace \
		quay.io/redhat-appsec/security-scan:latest \
		scan-image $(FULL_IMAGE_NAME)

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build         - Build Go binaries"
	@echo "  clean         - Clean build artifacts"
	@echo "  test          - Run tests"
	@echo "  lint          - Run linter"
	@echo "  fmt           - Format code"
	@echo "  deps          - Download dependencies"
	@echo "  image         - Build container image with podman"
	@echo "  push          - Build and push image to registry"
	@echo "  run           - Run container locally"
	@echo "  run-monitor   - Run monitor container locally"
	@echo "  deploy        - Deploy to OpenShift"
	@echo "  undeploy      - Undeploy from OpenShift"
	@echo "  logs          - Show deployment logs"
	@echo "  dev-setup     - Setup development environment"
	@echo "  security-scan - Run security scan on image"
	@echo "  help          - Show this help message"