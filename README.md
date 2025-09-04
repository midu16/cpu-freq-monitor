# CPU Frequency Monitor

A Go-based application for monitoring CPU frequency in real-time on Linux systems, designed to run in Kubernetes and OpenShift clusters.

## Overview

This project provides two main applications:
- **cpu-freq**: One-time CPU frequency display
- **cpu-freq-monitor**: Real-time CPU frequency monitoring with color-coded output

## Features

- 🔍 **Real-time monitoring** of CPU frequencies across all cores
- 🎨 **Color-coded display** based on frequency ranges
- 🐳 **Containerized** with multi-stage Docker build
- ☸️ **Kubernetes/OpenShift ready** with proper RBAC and security contexts
- 🔒 **Security-focused** with non-root user and minimal privileges
- 📊 **Resource efficient** with low memory and CPU requirements

## Architecture

```
cpu-freq-monitor/
├── cmd/                          # Application entry points
│   ├── cpu-freq/                # One-time frequency display
│   └── cpu-freq-monitor/        # Real-time monitoring
├── internal/                     # Internal packages
│   └── cpufreq/                 # CPU frequency utilities
├── deployments/                  # Kubernetes manifests
├── manifests/                    # OpenShift-specific manifests
├── Dockerfile                    # Container build definition
├── Makefile                      # Build and deployment automation
└── README.md                     # This file
```

## Quick Start

### Prerequisites

- Go 1.21 or later
- Podman (for container builds)
- Kubernetes/OpenShift cluster access
- `oc` or `kubectl` CLI tools

### Local Development

1. **Clone the repository**
   ```bash
   git clone https://github.com/midu/cpu-freq-monitor.git
   cd cpu-freq-monitor
   ```

2. **Install dependencies**
   ```bash
   make deps
   ```

3. **Build the applications**
   ```bash
   make build
   ```

4. **Run locally**
   ```bash
   # One-time display
   ./bin/cpu-freq

   # Real-time monitoring
   ./bin/cpu-freq-monitor
   ```

### Container Build

1. **Build container image**
   ```bash
   make image
   ```

2. **Run container locally**
   ```bash
   make run
   # or for real-time monitoring
   make run-monitor
   ```

3. **Push to registry**
   ```bash
   make push
   ```

## Deployment

### Kubernetes Deployment

1. **Deploy to Kubernetes**
   ```bash
   make deploy
   ```

2. **Check deployment status**
   ```bash
   kubectl get pods -n cpu-freq-monitor
   kubectl logs -f deployment/cpu-freq-monitor -n cpu-freq-monitor
   ```

3. **Undeploy**
   ```bash
   make undeploy
   ```

### OpenShift Deployment

1. **Deploy to OpenShift**
   ```bash
   oc apply -k manifests/
   ```

2. **Check deployment status**
   ```bash
   oc get pods -n cpu-freq-monitor
   oc logs -f deployment/cpu-freq-monitor -n cpu-freq-monitor
   ```

3. **Access via route** (if service is exposed)
   ```bash
   oc get route cpu-freq-monitor -n cpu-freq-monitor
   ```

## Configuration

### Environment Variables

- `NODE_NAME`: Kubernetes node name (automatically set)
- `POD_NAME`: Pod name (automatically set)
- `POD_NAMESPACE`: Pod namespace (automatically set)
- `OPENSHIFT_CLUSTER`: Set to "true" for OpenShift-specific behavior

### ConfigMap Settings

The application uses a ConfigMap for configuration:

```yaml
data:
  monitor-interval: "1s"    # Update interval for real-time monitoring
  log-level: "info"         # Logging level
```

## Security Considerations

### Container Security

- **Non-root user**: Application runs as user 1001
- **Minimal base image**: Uses Alpine Linux
- **Read-only filesystem**: Host paths mounted as read-only
- **No unnecessary capabilities**: Minimal required permissions

### Kubernetes Security

- **RBAC**: Proper service account with minimal required permissions
- **Security Context**: Privileged mode required for host system access
- **Network Policies**: Can be applied for additional network isolation

### OpenShift Security

- **Security Context Constraints (SCC)**: Custom SCC for privileged access
- **Route Security**: TLS termination for external access
- **Service Account**: Dedicated service account with appropriate permissions

## Monitoring and Observability

### Logs

The application provides structured logging with the following information:
- CPU frequency readings
- Error conditions
- Node and pod identification

### Metrics

Future versions will include Prometheus metrics for:
- CPU frequency distribution
- Frequency changes over time
- Error rates

## Development

### Project Structure

```
cmd/                    # Application entry points
├── cpu-freq/          # One-time frequency display
└── cpu-freq-monitor/  # Real-time monitoring

internal/              # Internal packages
└── cpufreq/          # CPU frequency utilities

deployments/           # Kubernetes manifests
├── namespace.yaml
├── serviceaccount.yaml
├── configmap.yaml
├── deployment.yaml
├── daemonset.yaml
└── kustomization.yaml

manifests/             # OpenShift-specific manifests
├── openshift-scc.yaml
├── openshift-deployment.yaml
├── openshift-service.yaml
├── openshift-route.yaml
└── openshift-kustomization.yaml
```

### Available Make Targets

```bash
make build          # Build Go binaries
make clean          # Clean build artifacts
make test           # Run tests
make lint           # Run linter
make fmt            # Format code
make deps           # Download dependencies
make image          # Build container image
make push           # Build and push image
make run            # Run container locally
make run-monitor    # Run monitor container locally
make deploy         # Deploy to OpenShift
make undeploy       # Undeploy from OpenShift
make logs           # Show deployment logs
make dev-setup      # Setup development environment
make security-scan  # Run security scan on image
make help           # Show help message
```

### Testing

```bash
# Run unit tests
make test

# Run linting
make lint

# Format code
make fmt

# Security scan
make security-scan
```

## Troubleshooting

### Common Issues

1. **Permission Denied Errors**
   - Ensure the container runs with privileged mode
   - Check Security Context Constraints (SCC) in OpenShift
   - Verify host path mounts are accessible

2. **No CPU Frequency Data**
   - Check if CPU frequency scaling is enabled
   - Verify `/sys/devices/system/cpu/cpu*/cpufreq/scaling_cur_freq` exists
   - Ensure the node has CPU frequency scaling support

3. **Container Won't Start**
   - Check resource limits and requests
   - Verify image pull permissions
   - Check node selector requirements

### Debug Commands

```bash
# Check pod status
kubectl describe pod -n cpu-freq-monitor

# Check logs
kubectl logs -f deployment/cpu-freq-monitor -n cpu-freq-monitor

# Check events
kubectl get events -n cpu-freq-monitor

# Check node information
kubectl describe node <node-name>
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run `make test` and `make lint`
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues and questions:
- Create an issue in the GitHub repository
- Check the troubleshooting section above
- Review the logs for error messages

## Roadmap

- [ ] Prometheus metrics integration
- [ ] Web UI for frequency visualization
- [ ] Historical data storage
- [ ] Alerting capabilities
- [ ] Multi-architecture support (ARM64)
- [ ] Helm chart for easier deployment