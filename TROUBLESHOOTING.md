# Troubleshooting Guide

## Common Deployment Issues

### 1. PodSecurity Violations

**Warning**: `would violate PodSecurity "restricted:v1.24"`

**Solution**: 
- Use the Security Context Constraint (SCC) for privileged access:
```bash
make deploy-openshift  # Uses SCC to bypass PodSecurity
```
- Or use the restricted version for PodSecurity-compliant environments:
```bash
make deploy-restricted  # PodSecurity compliant, uses /proc/cpuinfo
```

**Note**: The restricted version reads CPU frequency from `/proc/cpuinfo` instead of `/sys/devices`, which may provide less accurate real-time data but works in restricted environments.

### 2. SecurityContextConstraints Not Available

**Error**: `no matches for kind "SecurityContextConstraints" in version "security.openshift.io/v1"`

**Solution**: 
- This error occurs when running on a Kubernetes cluster instead of OpenShift
- Use the appropriate deployment target:
```bash
# For Kubernetes clusters
make deploy-k8s

# For OpenShift clusters
make deploy-openshift
```

**Note**: The Makefile now automatically detects OpenShift vs Kubernetes and falls back appropriately.

### 3. Authentication Issues

**Error**: `the server has asked for the client to provide credentials`

**Solution**:
```bash
# Login to OpenShift
oc login <your-openshift-cluster-url>

# Verify you're logged in
oc whoami

# Check if you have access to the project
oc projects
```

### 2. Kustomization Errors

**Error**: `no matches for kind "Kustomization" in version "kustomize.config.k8s.io/v1beta1"`

**Solution**: 
- The `kustomization.yaml` file was removed from the `deployments/` directory
- Use the specific deployment targets instead of applying the entire directory

### 3. Namespace Not Found

**Error**: `namespaces "cpu-freq-monitor" not found`

**Solution**:
- The namespace creation and resource creation happen simultaneously
- The Makefile now includes proper timing with `sleep 2` between namespace creation and resource creation
- Use the updated deployment targets

### 4. Permission Issues

**Error**: `User "system:anonymous" cannot create resource "securitycontextconstraints"`

**Solution**:
- Ensure you have cluster-admin privileges or appropriate permissions
- Contact your OpenShift administrator to grant necessary permissions

### 5. Container Image Issues

**Error**: `Failed to pull image "quay.io/midu/cpu-freq-monitor:latest"`

**Solution**:
- Build and push the image first:
```bash
make image
make push
```
- Or update the image reference in the deployment manifests to use a local registry

## Deployment Commands

### For OpenShift (Basic)
```bash
make deploy-openshift
```

### For OpenShift (Full with SCC, Routes, etc.)
```bash
make deploy-openshift-full
```

### For OpenShift (Restricted/PodSecurity compliant)
```bash
make deploy-restricted
```

### For Kubernetes
```bash
# Using kubectl
make deploy

# Using oc (for OpenShift-like environments)
make deploy-k8s
```

### Manual Deployment
```bash
# Create namespace
oc apply -f deployments/namespace.yaml

# Wait for namespace
sleep 2

# Create resources one by one
oc apply -f deployments/serviceaccount.yaml
oc apply -f deployments/configmap.yaml
oc apply -f deployments/deployment.yaml
oc apply -f deployments/daemonset.yaml
```

## Verification Commands

```bash
# Check namespace
oc get namespace mon-freq

# Check pods
oc get pods -n mon-freq

# Check deployment status
oc get deployment -n mon-freq

# Check logs
oc logs -f deployment/cpu-freq-monitor -n mon-freq

# Check events
oc get events -n mon-freq
```

## Cleanup Commands

```bash
# Delete all resources
oc delete -f deployments/

# Delete namespace (this will delete everything in the namespace)
oc delete namespace mon-freq
```

## Security Context Constraints (SCC)

If you encounter SCC-related issues:

```bash
# Check available SCCs
oc get scc

# Check if the SCC was created
oc get scc cpu-freq-monitor

# Check service account permissions
oc describe sa cpu-freq-monitor -n mon-freq
```

## Container Registry Issues

If you need to use a different registry:

1. Update the image reference in deployment manifests
2. Or set the registry in the Makefile:
```bash
export REGISTRY=your-registry.com
export NAMESPACE=your-namespace
make image
make push
```