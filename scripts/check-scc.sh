#!/bin/bash

# SCC Troubleshooting Script
# This script helps diagnose and fix SCC-related issues

set -e

echo "🔍 SCC Troubleshooting Script"
echo "============================="

# Check if we're logged in
if ! oc whoami &> /dev/null; then
    echo "❌ Error: Not logged in to OpenShift. Please run 'oc login' first."
    exit 1
fi

echo "✅ Logged in as: $(oc whoami)"

# Check if namespace exists
# Get the project root directory
PROJECT_ROOT=$(dirname $(dirname $(realpath $0)))

if ! oc get namespace mon-freq &> /dev/null; then
    echo "❌ Namespace 'mon-freq' does not exist. Creating it..."
    oc apply -f $PROJECT_ROOT/deployments/namespace.yaml
    sleep 2
fi

echo "✅ Namespace 'mon-freq' exists"

# Get UID range for the namespace
echo ""
echo "🔍 Checking UID range for namespace..."
UID_RANGE=$(oc get namespace mon-freq -o jsonpath='{.metadata.annotations.openshift\.io/sa\.scc\.uid-range}' 2>/dev/null || echo "Not set")
echo "UID Range: $UID_RANGE"

if [ "$UID_RANGE" != "Not set" ]; then
    # Extract min and max UID
    MIN_UID=$(echo $UID_RANGE | cut -d'/' -f1)
    MAX_UID=$(echo $UID_RANGE | cut -d'/' -f2)
    echo "Min UID: $MIN_UID"
    echo "Max UID: $MAX_UID"
else
    echo "⚠️  UID range not set. This might cause issues."
fi

# Check if SCCs exist
echo ""
echo "🔍 Checking Security Context Constraints..."

if oc get scc cpu-freq-monitor &> /dev/null; then
    echo "✅ Standard SCC 'cpu-freq-monitor' exists"
    echo "SCC Details:"
    oc describe scc cpu-freq-monitor | grep -E "(allowHostDirVolumePlugin|allowPrivilegedContainer|runAsUser|volumes)"
else
    echo "❌ Standard SCC 'cpu-freq-monitor' does not exist"
fi

if oc get scc cpu-freq-monitor-strict &> /dev/null; then
    echo "✅ Strict SCC 'cpu-freq-monitor-strict' exists"
    echo "SCC Details:"
    oc describe scc cpu-freq-monitor-strict | grep -E "(allowHostDirVolumePlugin|allowPrivilegedContainer|runAsUser|volumes)"
else
    echo "❌ Strict SCC 'cpu-freq-monitor-strict' does not exist"
fi

# Check service account
echo ""
echo "🔍 Checking service account..."
if oc get sa cpu-freq-monitor -n mon-freq &> /dev/null; then
    echo "✅ Service account 'cpu-freq-monitor' exists"
    echo "Service account details:"
    oc describe sa cpu-freq-monitor -n mon-freq
else
    echo "❌ Service account 'cpu-freq-monitor' does not exist"
fi

# Check SCC bindings
echo ""
echo "🔍 Checking SCC bindings..."
echo "SCCs that allow the service account:"
oc get scc -o json | jq -r '.items[] | select(.users[] | contains("system:serviceaccount:mon-freq:cpu-freq-monitor")) | .metadata.name' 2>/dev/null || echo "No SCCs found for this service account"

# Check for any existing pods
echo ""
echo "🔍 Checking existing pods..."
if oc get pods -n mon-freq &> /dev/null; then
    echo "Existing pods in namespace:"
    oc get pods -n mon-freq
    echo ""
    echo "Pod events (last 10):"
    oc get events -n mon-freq --sort-by='.lastTimestamp' | tail -10
else
    echo "No pods found in namespace"
fi

# Provide recommendations
echo ""
echo "📋 Recommendations:"
echo "==================="

if [ "$UID_RANGE" = "Not set" ]; then
    echo "⚠️  UID range not set. This is normal for new namespaces."
    echo "   The UID range will be set when the first pod is created."
fi

echo ""
echo "🚀 To deploy:"
echo "1. Standard deployment: make deploy-openshift-full"
echo "2. Strict deployment: make deploy-openshift-strict"
echo "3. Restricted deployment: make deploy-restricted"

echo ""
echo "🔧 If you encounter issues:"
echo "1. Check pod events: oc get events -n mon-freq"
echo "2. Check pod logs: oc logs -f deployment/cpu-freq-monitor -n mon-freq"
echo "3. Check SCC details: oc describe scc cpu-freq-monitor"
echo "4. Check service account: oc describe sa cpu-freq-monitor -n mon-freq"