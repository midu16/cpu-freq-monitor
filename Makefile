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

# OCI image build variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DATE ?= $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
VCS_REF ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
VCS_URL ?= https://github.com/midu/cpu-freq-monitor

# Container runtime (auto-detect: podman > docker)
CONTAINER_RUNTIME ?= $(shell command -v podman 2>/dev/null || command -v docker 2>/dev/null || echo "podman")

# Platform targets for multi-arch builds
PLATFORMS ?= linux/amd64,linux/arm64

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

# Build OCI image with auto-detected container runtime
.PHONY: image
image:
	@echo "Building OCI image with $(CONTAINER_RUNTIME)..."
	@echo "Version: $(VERSION)"
	@echo "Build Date: $(BUILD_DATE)"
	@echo "VCS Ref: $(VCS_REF)"
	$(CONTAINER_RUNTIME) build \
		--build-arg VERSION=$(VERSION) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		--build-arg VCS_REF=$(VCS_REF) \
		--build-arg VCS_URL=$(VCS_URL) \
		-t $(FULL_IMAGE_NAME) \
		-t $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):$(VERSION) \
		-t $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):latest \
		.
	@echo "✅ Image built: $(FULL_IMAGE_NAME)"

# Build OCI image with podman (explicit)
.PHONY: image-podman
image-podman:
	@echo "Building OCI image with podman..."
	podman build \
		--build-arg VERSION=$(VERSION) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		--build-arg VCS_REF=$(VCS_REF) \
		--build-arg VCS_URL=$(VCS_URL) \
		-t $(FULL_IMAGE_NAME) \
		-t $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):$(VERSION) \
		-t $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):latest \
		.
	@echo "✅ Image built with podman: $(FULL_IMAGE_NAME)"

# Build OCI image with docker (explicit)
.PHONY: image-docker
image-docker:
	@echo "Building OCI image with docker..."
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		--build-arg VCS_REF=$(VCS_REF) \
		--build-arg VCS_URL=$(VCS_URL) \
		-t $(FULL_IMAGE_NAME) \
		-t $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):$(VERSION) \
		-t $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):latest \
		.
	@echo "✅ Image built with docker: $(FULL_IMAGE_NAME)"

# Build multi-architecture OCI image
.PHONY: image-multiarch
image-multiarch:
	@echo "Building multi-architecture OCI image..."
	@echo "Platforms: $(PLATFORMS)"
	@if command -v buildah >/dev/null 2>&1; then \
		buildah manifest create $(IMAGE_NAME):$(VERSION); \
		for platform in $(shell echo $(PLATFORMS) | tr ',' ' '); do \
			echo "Building for $$platform..."; \
			buildah bud \
				--platform=$$platform \
				--build-arg VERSION=$(VERSION) \
				--build-arg BUILD_DATE=$(BUILD_DATE) \
				--build-arg VCS_REF=$(VCS_REF) \
				--build-arg VCS_URL=$(VCS_URL) \
				--manifest $(IMAGE_NAME):$(VERSION) \
				.; \
		done; \
		buildah manifest push --all $(IMAGE_NAME):$(VERSION) docker://$(FULL_IMAGE_NAME); \
	elif command -v docker >/dev/null 2>&1; then \
		docker buildx create --use --name multiarch-builder 2>/dev/null || true; \
		docker buildx build \
			--platform=$(PLATFORMS) \
			--build-arg VERSION=$(VERSION) \
			--build-arg BUILD_DATE=$(BUILD_DATE) \
			--build-arg VCS_REF=$(VCS_REF) \
			--build-arg VCS_URL=$(VCS_URL) \
			-t $(FULL_IMAGE_NAME) \
			-t $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):$(VERSION) \
			--push \
			.; \
	else \
		echo "❌ Error: Neither buildah nor docker buildx available for multi-arch builds"; \
		exit 1; \
	fi
	@echo "✅ Multi-architecture image built and pushed"

# Build and push image
.PHONY: push
push: image
	@echo "Pushing image to registry..."
	$(CONTAINER_RUNTIME) push $(FULL_IMAGE_NAME)
	$(CONTAINER_RUNTIME) push $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):$(VERSION)
	$(CONTAINER_RUNTIME) push $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):latest
	@echo "✅ Image pushed: $(FULL_IMAGE_NAME)"

# Push all tags
.PHONY: push-all
push-all:
	@echo "Pushing all image tags..."
	$(CONTAINER_RUNTIME) push $(FULL_IMAGE_NAME)
	$(CONTAINER_RUNTIME) push $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):$(VERSION)
	$(CONTAINER_RUNTIME) push $(REGISTRY)/$(NAMESPACE)/$(IMAGE_NAME):latest
	@echo "✅ All tags pushed"

# Build and push in one step
.PHONY: release
release: image push-all
	@echo "✅ Release complete: $(VERSION)"

# Inspect image
.PHONY: image-inspect
image-inspect:
	@echo "Inspecting image: $(FULL_IMAGE_NAME)"
	@$(CONTAINER_RUNTIME) inspect $(FULL_IMAGE_NAME) | head -50

# Show image labels
.PHONY: image-labels
image-labels:
	@echo "Image labels:"
	@$(CONTAINER_RUNTIME) inspect $(FULL_IMAGE_NAME) | grep -A 20 "Labels"

# Run container locally
.PHONY: run
run: image
	@echo "Running container locally..."
	$(CONTAINER_RUNTIME) run --rm -it --privileged $(FULL_IMAGE_NAME)

# Run monitor container locally
.PHONY: run-monitor
run-monitor: image
	@echo "Running monitor container locally..."
	$(CONTAINER_RUNTIME) run --rm -it --privileged $(FULL_IMAGE_NAME) ./cpu-freq-monitor

# Run with --live flag
.PHONY: run-live
run-live: image
	@echo "Running container with --live flag..."
	$(CONTAINER_RUNTIME) run --rm -it --privileged $(FULL_IMAGE_NAME) ./cpu-freq --live

# Save image to tar
.PHONY: image-save
image-save:
	@echo "Saving image to tar file..."
	$(CONTAINER_RUNTIME) save $(FULL_IMAGE_NAME) -o cpu-freq-monitor-$(VERSION).tar
	@echo "✅ Image saved to: cpu-freq-monitor-$(VERSION).tar"

# Load image from tar
.PHONY: image-load
image-load:
	@echo "Loading image from tar file..."
	$(CONTAINER_RUNTIME) load -i cpu-freq-monitor-$(VERSION).tar
	@echo "✅ Image loaded"

# Deploy to Kubernetes
.PHONY: deploy
deploy:
	@echo "Deploying to Kubernetes..."
	@echo "Creating namespace..."
	kubectl apply -f deployments/namespace.yaml
	@echo "Waiting for namespace to be ready..."
	sleep 2
	@echo "Creating service account and RBAC..."
	kubectl apply -f deployments/serviceaccount.yaml
	@echo "Creating configmap..."
	kubectl apply -f deployments/configmap.yaml
	@echo "Creating deployment..."
	kubectl apply -f deployments/deployment.yaml
	@echo "Creating daemonset..."
	kubectl apply -f deployments/daemonset.yaml
	@echo "Deployment completed!"

# Deploy to Kubernetes with oc (for OpenShift-like environments)
.PHONY: deploy-k8s
deploy-k8s:
	@echo "Deploying to Kubernetes (using oc)..."
	@echo "Checking authentication..."
	@if ! oc whoami &> /dev/null; then \
		echo "❌ Error: Not logged in. Please run 'oc login' first."; \
		exit 1; \
	fi
	@echo "✅ Authenticated as: $$(oc whoami)"
	@echo "Creating namespace..."
	oc apply -f deployments/namespace.yaml
	@echo "Waiting for namespace to be ready..."
	sleep 2
	@echo "Creating service account and RBAC..."
	oc apply -f deployments/serviceaccount.yaml
	@echo "Creating configmap..."
	oc apply -f deployments/configmap.yaml
	@echo "Creating deployment..."
	oc apply -f deployments/deployment.yaml
	@echo "Creating daemonset..."
	oc apply -f deployments/daemonset.yaml
	@echo "Deployment completed!"

# Deploy to OpenShift
.PHONY: deploy-openshift
deploy-openshift:
	@echo "Deploying to OpenShift..."
	@echo "Checking authentication..."
	@if ! oc whoami &> /dev/null; then \
		echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."; \
		exit 1; \
	fi
	@echo "✅ Authenticated as: $$(oc whoami)"
	@echo "Creating namespace..."
	oc apply -f deployments/namespace.yaml
	@echo "Waiting for namespace to be ready..."
	sleep 2
	@echo "Creating service account and RBAC..."
	oc apply -f deployments/serviceaccount.yaml
	@echo "Creating configmap..."
	oc apply -f deployments/configmap.yaml
	@echo "Creating deployment..."
	oc apply -f deployments/deployment.yaml
	@echo "Creating daemonset..."
	oc apply -f deployments/daemonset.yaml
	@echo "Checking if SecurityContextConstraints are available..."
	@if oc get securitycontextconstraints &> /dev/null; then \
		echo "Creating Security Context Constraint..."; \
		oc apply -f manifests/openshift-scc.yaml; \
	else \
		echo "⚠️  SecurityContextConstraints not available. Skipping SCC creation."; \
		echo "Note: Pods may show PodSecurity warnings in restricted environments."; \
	fi
	@echo "Deployment completed!"

# Deploy restricted version (PodSecurity compliant)
.PHONY: deploy-restricted
deploy-restricted:
	@echo "Deploying restricted version (PodSecurity compliant)..."
	@echo "Checking authentication..."
	@if ! oc whoami &> /dev/null; then \
		echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."; \
		exit 1; \
	fi
	@echo "✅ Authenticated as: $$(oc whoami)"
	@echo "Creating namespace..."
	oc apply -f deployments/namespace.yaml
	@echo "Waiting for namespace to be ready..."
	sleep 2
	@echo "Creating service account and RBAC..."
	oc apply -f deployments/serviceaccount.yaml
	@echo "Creating configmap..."
	oc apply -f deployments/configmap.yaml
	@echo "Creating restricted deployment..."
	oc apply -f deployments/deployment-restricted.yaml
	@echo "Restricted deployment completed!"

# Deploy OpenShift-specific resources
.PHONY: deploy-openshift-full
deploy-openshift-full:
	@echo "Deploying OpenShift-specific resources..."
	@echo "Checking authentication..."
	@if ! oc whoami &> /dev/null; then \
		echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."; \
		exit 1; \
	fi
	@echo "✅ Authenticated as: $$(oc whoami)"
	@echo "Checking if running on OpenShift..."
	@if ! oc get securitycontextconstraints &> /dev/null; then \
		echo "⚠️  Warning: SecurityContextConstraints not available. This might be a Kubernetes cluster."; \
		echo "Falling back to basic OpenShift deployment..."; \
		$(MAKE) deploy-openshift; \
		exit 0; \
	fi
	@echo "✅ Running on OpenShift cluster"
	@echo "Creating namespace..."
	@echo "Checking if namespace is being deleted..."
	@if oc get namespace mon-freq -o jsonpath='{.status.phase}' 2>/dev/null | grep -q "Terminating"; then \
		echo "⚠️  Namespace is being deleted. Waiting for deletion to complete..."; \
		oc delete namespace mon-freq --ignore-not-found=true; \
		echo "Waiting for namespace deletion to complete..."; \
		while oc get namespace mon-freq &>/dev/null; do \
			echo "Still deleting..."; \
			sleep 5; \
		done; \
		echo "Namespace deleted. Creating new namespace..."; \
	fi
	oc apply -f deployments/namespace.yaml
	@echo "Waiting for namespace to be ready..."
	sleep 5
	@echo "Creating service account and RBAC..."
	oc apply -f deployments/serviceaccount.yaml
	@echo "Creating configmap..."
	oc apply -f deployments/configmap.yaml
	@echo "Creating Security Context Constraint..."
	oc apply -f manifests/scc-cpu-freq-monitor.yaml
	@echo "Binding service account to SCC..."
	oc patch scc cpu-freq-monitor --type='json' -p='[{"op": "add", "path": "/users/-", "value": "system:serviceaccount:mon-freq:cpu-freq-monitor"}]' || true
	@echo "Creating OpenShift deployment..."
	oc apply -f manifests/openshift-deployment.yaml
	@echo "Creating service..."
	oc apply -f manifests/openshift-service.yaml
	@echo "Creating route..."
	oc apply -f manifests/openshift-route.yaml
	@echo "OpenShift deployment completed!"

# Deploy with strict Security Context Constraint
.PHONY: deploy-openshift-strict
deploy-openshift-strict:
	@echo "Deploying with strict Security Context Constraint..."
	@echo "Checking authentication..."
	@if ! oc whoami &> /dev/null; then \
		echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."; \
		exit 1; \
	fi
	@echo "✅ Authenticated as: $$(oc whoami)"
	@echo "Creating namespace..."
	oc apply -f deployments/namespace.yaml
	@echo "Waiting for namespace to be ready..."
	sleep 2
	@echo "Creating service account and RBAC..."
	oc apply -f deployments/serviceaccount.yaml
	@echo "Creating configmap..."
	oc apply -f deployments/configmap.yaml
	@echo "Setting up strict Security Context Constraint..."
	@echo "Creating strict SCC..."
	oc apply -f manifests/scc-cpu-freq-monitor-strict.yaml
	@echo "Binding service account to strict SCC..."
	oc patch scc cpu-freq-monitor-strict --type='json' -p='[{"op": "add", "path": "/users/-", "value": "system:serviceaccount:mon-freq:cpu-freq-monitor"}]' || true
	@echo "Creating OpenShift deployment..."
	oc apply -f manifests/openshift-deployment-strict.yaml
	@echo "Creating service..."
	oc apply -f manifests/openshift-service.yaml
	@echo "Creating route..."
	oc apply -f manifests/openshift-route.yaml
	@echo "Strict OpenShift deployment completed!"

# Undeploy from OpenShift
.PHONY: undeploy
undeploy:
	@echo "Undeploying from OpenShift..."
	oc delete -f deployments/
	oc delete namespace mon-freq
	@echo "Undeployment completed!"

# Show logs
.PHONY: logs
logs:
	@echo "Showing logs..."
	oc logs -f deployment/cpu-freq-monitor -n mon-freq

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

# Detect cluster type
.PHONY: detect-cluster
detect-cluster:
	@echo "Detecting cluster type..."
	@./scripts/detect-cluster.sh

# Check SCC configuration
.PHONY: check-scc
check-scc:
	@echo "Checking SCC configuration..."
	@./scripts/check-scc.sh

# Setup SCC and service account binding
.PHONY: setup-scc
setup-scc:
	@echo "Setting up SCC and service account binding..."
	@./scripts/setup-scc.sh

# Quick fix for SCC binding issue
.PHONY: fix-scc
fix-scc:
	@echo "Quick fix for SCC binding..."
	@echo "Creating SCC if it doesn't exist..."
	oc apply -f manifests/scc-cpu-freq-monitor.yaml
	@echo "Creating service account if it doesn't exist..."
	oc apply -f deployments/serviceaccount.yaml
	@echo "Binding service account to SCC..."
	oc patch scc cpu-freq-monitor --type='json' -p='[{"op": "add", "path": "/users/-", "value": "system:serviceaccount:mon-freq:cpu-freq-monitor"}]' || true
	@echo "✅ SCC binding fixed!"
	@echo "Verifying SCC binding..."
	@oc get scc cpu-freq-monitor -o jsonpath='{.users[*]}' | grep -q "system:serviceaccount:mon-freq:cpu-freq-monitor" && echo "✅ Binding verified" || echo "⚠️  Binding may not be working"

# Clean deployment (handles namespace deletion issues)
.PHONY: deploy-clean
deploy-clean:
	@echo "Clean deployment (handles namespace issues)..."
	@echo "Checking authentication..."
	@if ! oc whoami &> /dev/null; then \
		echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."; \
		exit 1; \
	fi
	@echo "✅ Authenticated as: $$(oc whoami)"
	@echo "Cleaning up existing namespace..."
	oc delete namespace mon-freq --ignore-not-found=true
	@echo "Waiting for namespace deletion to complete..."
	@while oc get namespace mon-freq &>/dev/null; do \
		echo "Still deleting..."; \
		sleep 5; \
	done
	@echo "Namespace deleted. Starting fresh deployment..."
	$(MAKE) deploy-openshift-full

# Fix namespace issues
.PHONY: fix-namespace
fix-namespace:
	@echo "Fixing namespace issues..."
	@./scripts/fix-namespace.sh

# Help
.PHONY: help
help:
	@echo "CPU Frequency Monitor - Makefile Targets"
	@echo "========================================"
	@echo ""
	@echo "Build Targets:"
	@echo "  build              - Build Go binaries"
	@echo "  clean              - Clean build artifacts"
	@echo "  test               - Run tests"
	@echo "  lint               - Run linter"
	@echo "  fmt                - Format code"
	@echo "  deps               - Download dependencies"
	@echo ""
	@echo "OCI Image Targets:"
	@echo "  image              - Build OCI image (auto-detect podman/docker)"
	@echo "  image-podman       - Build OCI image with podman"
	@echo "  image-docker       - Build OCI image with docker"
	@echo "  image-multiarch    - Build multi-architecture image (amd64, arm64)"
	@echo "  push               - Build and push image to registry"
	@echo "  push-all           - Push all image tags"
	@echo "  release            - Build and push complete release"
	@echo "  image-inspect      - Inspect built image"
	@echo "  image-labels       - Show OCI labels on image"
	@echo "  image-save         - Save image to tar file"
	@echo "  image-load         - Load image from tar file"
	@echo ""
	@echo "Container Run Targets:"
	@echo "  run                - Run container locally (default command)"
	@echo "  run-monitor        - Run monitor container locally"
	@echo "  run-live           - Run container with --live flag"
	@echo ""
	@echo "Deployment Targets:"
	@echo "  deploy             - Deploy to Kubernetes (using kubectl)"
	@echo "  deploy-k8s         - Deploy to Kubernetes (using oc)"
	@echo "  deploy-openshift   - Deploy to OpenShift (basic)"
	@echo "  deploy-openshift-full - Deploy to OpenShift (with SCC, routes)"
	@echo "  deploy-openshift-strict - Deploy to OpenShift (strict SCC)"
	@echo "  deploy-restricted  - Deploy restricted version (PodSecurity)"
	@echo "  deploy-clean       - Clean deployment (handles namespace issues)"
	@echo "  undeploy           - Undeploy from OpenShift"
	@echo "  logs               - Show deployment logs"
	@echo ""
	@echo "Utility Targets:"
	@echo "  dev-setup          - Setup development environment"
	@echo "  security-scan      - Run security scan on image"
	@echo "  detect-cluster     - Detect cluster type"
	@echo "  check-scc          - Check SCC configuration"
	@echo "  setup-scc          - Setup SCC and service account binding"
	@echo "  fix-scc            - Quick fix for SCC binding"
	@echo "  fix-namespace      - Fix namespace deletion issues"
	@echo "  help               - Show this help message"
	@echo ""
	@echo "Variables (customize with VAR=value):"
	@echo "  IMAGE_NAME         - Image name (default: cpu-freq-monitor)"
	@echo "  IMAGE_TAG          - Image tag (default: latest)"
	@echo "  REGISTRY           - Container registry (default: quay.io)"
	@echo "  NAMESPACE          - Registry namespace (default: midu)"
	@echo "  VERSION            - Version tag (default: git describe)"
	@echo "  CONTAINER_RUNTIME  - Runtime to use (default: auto-detect)"
	@echo "  PLATFORMS          - Multi-arch platforms (default: linux/amd64,linux/arm64)"
	@echo ""
	@echo "Examples:"
	@echo "  make image                                    # Build with auto-detected runtime"
	@echo "  make image VERSION=v1.2.3                     # Build with specific version"
	@echo "  make image REGISTRY=docker.io NAMESPACE=user  # Custom registry"
	@echo "  make image-multiarch                          # Build for amd64 and arm64"
	@echo "  make release VERSION=v1.2.3                   # Build and push release"
	@echo ""