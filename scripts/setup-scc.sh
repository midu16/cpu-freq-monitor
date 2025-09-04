#!/bin/bash

# SCC Setup Script
# This script properly sets up the Security Context Constraint and service account binding

set -e

echo "🔧 Setting up Security Context Constraint"
echo "========================================"

# Check if we're logged in
if ! oc whoami &> /dev/null; then
    echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."
    exit 1
fi

echo "✅ Logged in as: $(oc whoami)"

# Get the project root directory
PROJECT_ROOT=$(dirname $(dirname $(realpath $0)))

# Create namespace if it doesn't exist
echo "📦 Creating namespace..."
oc apply -f $PROJECT_ROOT/deployments/namespace.yaml
sleep 2

# Create service account
echo "👤 Creating service account..."
oc apply -f $PROJECT_ROOT/deployments/serviceaccount.yaml

# Create the SCC
echo "🔒 Creating Security Context Constraint..."
oc apply -f $PROJECT_ROOT/manifests/scc-cpu-freq-monitor.yaml

# Wait a moment for SCC to be created
sleep 2

# Check if SCC was created
if oc get scc cpu-freq-monitor &> /dev/null; then
    echo "✅ SCC 'cpu-freq-monitor' created successfully"
else
    echo "❌ Failed to create SCC 'cpu-freq-monitor'"
    exit 1
fi

# Check if service account is bound to SCC
echo "🔍 Checking SCC binding..."
SCC_USERS=$(oc get scc cpu-freq-monitor -o jsonpath='{.users[*]}' 2>/dev/null || echo "")
SERVICE_ACCOUNT="system:serviceaccount:mon-freq:cpu-freq-monitor"

if echo "$SCC_USERS" | grep -q "$SERVICE_ACCOUNT"; then
    echo "✅ Service account is bound to SCC"
else
    echo "⚠️  Service account not bound to SCC. Adding binding..."
    
    # Add service account to SCC
    oc patch scc cpu-freq-monitor --type='json' -p='[{"op": "add", "path": "/users/-", "value": "'$SERVICE_ACCOUNT'"}]'
    
    # Verify the binding
    sleep 2
    SCC_USERS=$(oc get scc cpu-freq-monitor -o jsonpath='{.users[*]}' 2>/dev/null || echo "")
    if echo "$SCC_USERS" | grep -q "$SERVICE_ACCOUNT"; then
        echo "✅ Service account successfully bound to SCC"
    else
        echo "❌ Failed to bind service account to SCC"
        exit 1
    fi
fi

# Show SCC details
echo ""
echo "📋 SCC Details:"
echo "==============="
oc describe scc cpu-freq-monitor | grep -E "(allowHostDirVolumePlugin|allowPrivilegedContainer|runAsUser|volumes|users)"

# Show service account details
echo ""
echo "👤 Service Account Details:"
echo "==========================="
oc describe sa cpu-freq-monitor -n mon-freq

echo ""
echo "✅ SCC setup completed successfully!"
echo ""
echo "🚀 You can now deploy with:"
echo "   make deploy-openshift-full"
echo ""
echo "🔍 To troubleshoot:"
echo "   make check-scc"