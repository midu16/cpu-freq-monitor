#!/bin/bash

# Namespace Fix Script
# This script handles namespace deletion issues

set -e

echo "🔧 Fixing Namespace Issues"
echo "=========================="

# Check if we're logged in
if ! oc whoami &> /dev/null; then
    echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."
    exit 1
fi

echo "✅ Logged in as: $(oc whoami)"

# Check namespace status
echo "🔍 Checking namespace status..."
if oc get namespace mon-freq &> /dev/null; then
    NAMESPACE_PHASE=$(oc get namespace mon-freq -o jsonpath='{.status.phase}' 2>/dev/null || echo "Unknown")
    echo "Namespace status: $NAMESPACE_PHASE"
    
    if [ "$NAMESPACE_PHASE" = "Terminating" ]; then
        echo "⚠️  Namespace is being deleted. Waiting for deletion to complete..."
        oc delete namespace mon-freq --ignore-not-found=true
        echo "Waiting for namespace deletion to complete..."
        while oc get namespace mon-freq &>/dev/null; do
            echo "Still deleting..."
            sleep 5
        done
        echo "✅ Namespace deleted successfully"
    else
        echo "✅ Namespace is active"
    fi
else
    echo "ℹ️  Namespace does not exist"
fi

# Create namespace
echo "📦 Creating namespace..."
oc apply -f ../deployments/namespace.yaml
sleep 3

# Verify namespace is ready
echo "🔍 Verifying namespace is ready..."
if oc get namespace mon-freq &> /dev/null; then
    NAMESPACE_PHASE=$(oc get namespace mon-freq -o jsonpath='{.status.phase}' 2>/dev/null || echo "Unknown")
    if [ "$NAMESPACE_PHASE" = "Active" ]; then
        echo "✅ Namespace is ready"
    else
        echo "⚠️  Namespace status: $NAMESPACE_PHASE"
    fi
else
    echo "❌ Failed to create namespace"
    exit 1
fi

echo ""
echo "✅ Namespace issues fixed!"
echo ""
echo "🚀 You can now deploy with:"
echo "   make deploy-openshift-full"