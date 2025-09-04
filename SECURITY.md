# Security Considerations

## PodSecurity Standards

OpenShift 4.11+ enforces **PodSecurity Standards** by default, which restrict privileged containers. The CPU frequency monitor needs access to host system files, which requires special handling.

## Deployment Options

### 1. Privileged Deployment (Recommended for Production)

**Use when**: You need real-time, accurate CPU frequency monitoring and have cluster-admin privileges.

```bash
make deploy-openshift
```

**Features**:
- ✅ Real-time CPU frequency monitoring
- ✅ Accurate frequency readings from `/sys/devices`
- ✅ Full host system access
- ✅ Uses Security Context Constraint (SCC) to bypass PodSecurity

**Requirements**:
- Cluster-admin privileges or ability to create SCCs
- Service account with privileged access

### 2. Restricted Deployment (PodSecurity Compliant)

**Use when**: You're in a restricted environment where privileged containers are not allowed.

```bash
make deploy-restricted
```

**Features**:
- ✅ PodSecurity compliant
- ✅ No privileged access required
- ✅ Reads from `/proc/cpuinfo` (less accurate but functional)
- ✅ Runs as non-root user (1001:1001)

**Limitations**:
- ⚠️ Less accurate frequency readings
- ⚠️ No real-time monitoring (one-time display only)
- ⚠️ May not reflect current frequency changes

### 3. Full OpenShift Deployment

**Use when**: You want all OpenShift features including routes and services.

```bash
make deploy-openshift-full
```

**Features**:
- ✅ All features of privileged deployment
- ✅ OpenShift routes for external access
- ✅ Services for internal communication
- ✅ Security Context Constraints

## Security Context Constraints (SCC)

The privileged deployment uses a custom SCC that allows:

```yaml
allowPrivilegedContainer: true
allowHostDirVolumePlugin: true
runAsUser:
  type: RunAsAny
```

This SCC is automatically created and bound to the service account during deployment.

## PodSecurity Violations

If you see warnings like:
```
Warning: would violate PodSecurity "restricted:v1.24": privileged (container "cpu-freq-monitor" must not set securityContext.privileged=true)
```

**Solutions**:
1. **Use SCC** (recommended): The deployment automatically creates and uses an SCC
2. **Use restricted mode**: Deploy the PodSecurity-compliant version
3. **Disable PodSecurity**: Not recommended for production

## Container Security

### Standard Container (PodSecurity Compliant)
- **Base Image**: Alpine Linux (minimal attack surface)
- **User**: Non-root (1000:1000)
- **Capabilities**: All dropped
- **Privileged**: false
- **AllowPrivilegeEscalation**: false
- **Seccomp**: RuntimeDefault profile
- **Volumes**: Host path mounts for system files (read-only)

### Restricted Container (PodSecurity Compliant)
- **Base Image**: Alpine Linux (minimal attack surface)
- **User**: Non-root (1000:1000)
- **Capabilities**: All dropped
- **Privileged**: false
- **AllowPrivilegeEscalation**: false
- **Seccomp**: RuntimeDefault profile
- **Volumes**: No host path mounts

## Network Security

- **No network access required**: Application only reads local system files
- **No exposed ports**: No services listening on network ports
- **No external dependencies**: Self-contained application

## Recommendations

### For Development/Testing
```bash
make deploy-restricted
```

### For Production (with proper privileges)
```bash
make deploy-openshift
```

### For Production (restricted environment)
```bash
make deploy-restricted
```

## Compliance

### PodSecurity Standards
- **Restricted**: ✅ `deploy-restricted`
- **Baseline**: ❌ Not supported (requires privileged access)
- **Privileged**: ✅ `deploy-openshift` (with SCC)

### Security Best Practices
- ✅ Minimal base image (Alpine Linux)
- ✅ Non-root user in restricted mode
- ✅ Dropped capabilities in restricted mode
- ✅ Seccomp profile in restricted mode
- ✅ Read-only root filesystem in restricted mode
- ✅ Resource limits defined
- ✅ No unnecessary network access

## Monitoring and Auditing

The application provides structured logging for:
- CPU frequency readings
- Error conditions
- Node and pod identification

No sensitive data is logged or transmitted.