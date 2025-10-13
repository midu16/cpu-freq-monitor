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
	@echo "  deploy        - Deploy to Kubernetes (using kubectl)"
	@echo "  deploy-k8s    - Deploy to Kubernetes (using oc)"
	@echo "  deploy-openshift - Deploy to OpenShift (basic)"
	@echo "  deploy-openshift-full - Deploy to OpenShift (with SCC, routes, etc.)"
	@echo "  deploy-openshift-strict - Deploy to OpenShift (with strict SCC)"
	@echo "  deploy-restricted - Deploy restricted version (PodSecurity compliant)"
	@echo "  deploy-clean - Clean deployment (handles namespace deletion issues)"
	@echo "  undeploy      - Undeploy from OpenShift"
	@echo "  logs          - Show deployment logs"
	@echo "  dev-setup     - Setup development environment"
	@echo "  security-scan - Run security scan on image"
	@echo "  detect-cluster - Detect cluster type and recommend deployment"
	@echo "  check-scc     - Check SCC configuration and troubleshoot issues"
	@echo "  setup-scc     - Setup SCC and service account binding"
	@echo "  fix-scc       - Quick fix for SCC binding issue"
	@echo "  fix-namespace - Fix namespace deletion issues"
	@echo "  help          - Show this help message"