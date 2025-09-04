#!/bin/bash

# Quick Fix for SCC Binding
# This script quickly fixes the SCC binding issue

set -e

echo "🔧 Quick Fix for SCC Binding"
echo "============================"

# Check if we're logged in
if ! oc whoami &> /dev/null; then
    echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."
    exit 1
fi

echo "✅ Logged in as: $(oc whoami)"

# Get the project root directory
PROJECT_ROOT=$(dirname $(dirname $(realpath $0)))

# Check if SCC exists
if ! oc get scc cpu-freq-monitor &> /dev/null; then
    echo "❌ SCC 'cpu-freq-monitor' does not exist. Creating it..."
    oc apply -f $PROJECT_ROOT/manifests/scc-cpu-freq-monitor.yaml
    sleep 2
fi

# Check if service account exists
if ! oc get sa cpu-freq-monitor -n mon-freq &> /dev/null; then
    echo "❌ Service account 'cpu-freq-monitor' does not exist. Creating it..."
    oc apply -f $PROJECT_ROOT/deployments/serviceaccount.yaml
    sleep 2
fi

# Add service account to SCC
echo "🔗 Binding service account to SCC..."
SERVICE_ACCOUNT="system:serviceaccount:mon-freq:cpu-freq-monitor"

# Check if already bound
SCC_USERS=$(oc get scc cpu-freq-monitor -o jsonpath='{.users[*]}' 2>/dev/null || echo "")
if echo "$SCC_USERS" | grep -q "$SERVICE_ACCOUNT"; then
    echo "✅ Service account is already bound to SCC"
else
    echo "Adding service account to SCC..."
    oc patch scc cpu-freq-monitor --type='json' -p='[{"op": "add", "path": "/users/-", "value": "'$SERVICE_ACCOUNT'"}]'
    echo "✅ Service account bound to SCC"
fi

# Verify the binding
echo ""
echo "🔍 Verifying SCC binding..."
oc get scc cpu-freq-monitor -o jsonpath='{.users[*]}' | grep -q "$SERVICE_ACCOUNT" && echo "✅ Binding verified" || echo "❌ Binding failed"

echo ""
echo "🚀 You can now deploy with:"
echo "   make deploy-openshift-full"
echo ""
echo "Or try deploying again if you were already deploying."