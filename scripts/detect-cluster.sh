#!/bin/bash

# Cluster Detection Script
# This script helps determine what type of cluster you're running on

echo "🔍 Cluster Detection"
echo "==================="

# Check if oc is available
if command -v oc &> /dev/null; then
    echo "✅ OpenShift CLI (oc) is available"
    
    # Check if we're logged in
    if oc whoami &> /dev/null; then
        echo "✅ Logged in as: $(oc whoami)"
        
        # Check for OpenShift-specific resources
        echo ""
        echo "🔍 Checking for OpenShift-specific resources..."
        
        if oc get securitycontextconstraints &> /dev/null; then
            echo "✅ SecurityContextConstraints available - This is an OpenShift cluster"
            echo "   Recommended deployment: make deploy-openshift"
        else
            echo "⚠️  SecurityContextConstraints not available - This might be a Kubernetes cluster"
            echo "   Recommended deployment: make deploy-k8s"
        fi
        
        # Check for routes
        if oc get routes &> /dev/null; then
            echo "✅ Routes available - OpenShift routing is supported"
        else
            echo "⚠️  Routes not available"
        fi
        
        # Check for projects
        if oc get projects &> /dev/null; then
            echo "✅ Projects available - OpenShift project management is supported"
        else
            echo "⚠️  Projects not available"
        fi
        
    else
        echo "❌ Not logged in to cluster"
        echo "   Please run: oc login <cluster-url>"
    fi
else
    echo "❌ OpenShift CLI (oc) not found"
    echo "   Please install the OpenShift CLI"
fi

# Check if kubectl is available
if command -v kubectl &> /dev/null; then
    echo ""
    echo "✅ Kubernetes CLI (kubectl) is available"
    
    # Check if we can connect
    if kubectl cluster-info &> /dev/null; then
        echo "✅ Can connect to Kubernetes cluster"
        echo "   Alternative deployment: make deploy"
    else
        echo "⚠️  Cannot connect to Kubernetes cluster"
    fi
else
    echo ""
    echo "❌ Kubernetes CLI (kubectl) not found"
fi

echo ""
echo "📋 Deployment Recommendations:"
echo "=============================="

if oc whoami &> /dev/null && oc get securitycontextconstraints &> /dev/null; then
    echo "🚀 OpenShift Cluster Detected:"
    echo "   • make deploy-openshift        (basic deployment)"
    echo "   • make deploy-openshift-full   (with routes and services)"
    echo "   • make deploy-restricted       (PodSecurity compliant)"
elif oc whoami &> /dev/null; then
    echo "🔧 Kubernetes Cluster with oc CLI:"
    echo "   • make deploy-k8s              (recommended)"
    echo "   • make deploy-restricted       (PodSecurity compliant)"
elif kubectl cluster-info &> /dev/null; then
    echo "☸️  Kubernetes Cluster:"
    echo "   • make deploy                  (using kubectl)"
    echo "   • make deploy-restricted       (PodSecurity compliant)"
else
    echo "❌ No accessible cluster detected"
    echo "   Please ensure you're logged in to a cluster"
fi