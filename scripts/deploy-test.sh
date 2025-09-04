#!/bin/bash

# CPU Frequency Monitor Deployment Test Script
# This script tests the deployment to OpenShift

set -e

echo "🚀 CPU Frequency Monitor Deployment Test"
echo "========================================"

# Check if oc is available
if ! command -v oc &> /dev/null; then
    echo "❌ Error: oc command not found. Please install OpenShift CLI."
    exit 1
fi

# Check if we're logged in to OpenShift
if ! oc whoami &> /dev/null; then
    echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."
    echo "Example: oc login https://your-openshift-cluster.com"
    exit 1
fi

echo "✅ OpenShift CLI is available and user is logged in"
echo "Current user: $(oc whoami)"
echo "Current project: $(oc project -q)"

# Create namespace if it doesn't exist
echo "📦 Creating namespace..."
oc apply -f deployments/namespace.yaml

# Apply OpenShift-specific configurations
echo "🔧 Applying OpenShift configurations..."
oc apply -f manifests/openshift-scc.yaml
oc apply -f deployments/serviceaccount.yaml
oc apply -f deployments/configmap.yaml

# Deploy the application
echo "🚀 Deploying CPU Frequency Monitor..."
oc apply -f manifests/openshift-deployment.yaml

# Wait for deployment to be ready
echo "⏳ Waiting for deployment to be ready..."
oc wait --for=condition=available --timeout=300s deployment/cpu-freq-monitor -n mon-freq

# Get pod status
echo "📊 Pod status:"
oc get pods -n mon-freq

# Show logs
echo "📋 Recent logs:"
oc logs deployment/cpu-freq-monitor -n mon-freq --tail=20

echo ""
echo "✅ Deployment test completed successfully!"
echo ""
echo "To view logs: oc logs -f deployment/cpu-freq-monitor -n mon-freq"
echo "To delete deployment: oc delete -f manifests/openshift-deployment.yaml"
echo "To delete namespace: oc delete namespace mon-freq"