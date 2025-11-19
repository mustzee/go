# k8s-manager 🚀

A powerful Kubernetes management CLI tool built with Go.

## ✨ Features

### Core Features
- 📊 **Pod/Service Monitoring**: Real-time status monitoring with watch mode and colored output
- 📈 **Auto-scaling**: Manual deployment scaling and HPA (Horizontal Pod Autoscaler) management
- 📝 **Log Collection**: Stream and analyze pod logs with follow mode
- 📋 **Resource Reporting**: Comprehensive CPU, memory, and storage reports
- 📡 **Event Monitoring**: Real-time Kubernetes event watching and filtering
- 🏥 **Health Checks**: Comprehensive cluster health diagnostics
- 🔄 **Multi-cluster**: Context switching for managing multiple clusters
- ⚙️  **Configuration**: Persistent settings via `.k8smrc` config file

### Advanced Features (v0.2.0+)
- ✅ HPA creation and management with CPU-based autoscaling
- ✅ Real-time event streaming with type filtering
- ✅ Cluster health diagnostics (nodes, API server, system pods)
- ✅ Multi-cluster context management
- ✅ Colored terminal output for better readability
- ✅ Configuration profiles for different environments

### New in v0.3.0 🎉
- 🚀 **Deployment Management**: Full rollout control (status, history, restart, undo, rollback)
- 🌐 **Service Management**: List and describe services with endpoint information
- 📦 **ConfigMap Management**: View, list, and delete ConfigMaps
- 🔐 **Secret Management**: Secure secret handling with optional value display

## 📦 Installation

### Prerequisites

- Go 1.21 or higher
- Access to a Kubernetes cluster
- `kubectl` configured with proper credentials

### Build from source

```bash
# Clone the repository
git clone https://github.com/mustzee/k8s-manager.git
cd k8s-manager

# Build the binary
make build

# Install globally
make install
```

## 🚀 Quick Start

```bash
# Initialize configuration file
k8s-manager config init

# Check cluster health
k8s-manager health

# List deployments
k8s-manager deploy list

# Monitor pods with colors and auto-refresh
k8s-manager monitor -w -r 3

# Watch events in real-time
k8s-manager events -w

# Create HPA for auto-scaling
k8s-manager hpa create my-deployment --min 2 --max 10 --cpu-percent 75
```

## 📖 Usage Guide

### Deployment Management

```bash
# List all deployments
k8s-manager deploy list -n production

# Show rollout status
k8s-manager deploy status my-app

# View rollout history
k8s-manager deploy history my-app

# Restart deployment (rolling restart)
k8s-manager deploy restart my-app

# Undo last rollout
k8s-manager deploy undo my-app

# Rollback to specific revision
k8s-manager deploy rollback my-app --revision 3
```

### Service Management

```bash
# List all services
k8s-manager service list

# Describe a service
k8s-manager service describe my-service

# List services in specific namespace
k8s-manager service list -n kube-system
```

### ConfigMap Management

```bash
# List all ConfigMaps
k8s-manager configmap list

# Get ConfigMap details
k8s-manager configmap get my-config

# Delete a ConfigMap
k8s-manager configmap delete my-config
```

### Secret Management

```bash
# List all secrets
k8s-manager secret list

# Get secret details (values hidden)
k8s-manager secret get my-secret

# Show secret values (use with caution!)
k8s-manager secret get my-secret --show-values

# Delete a secret
k8s-manager secret delete my-secret
```

### Monitor Pods

```bash
# Monitor pods in default namespace
k8s-manager monitor

# Monitor pods in specific namespace
k8s-manager monitor -n kube-system

# Enable watch mode with auto-refresh (every 3 seconds)
k8s-manager monitor -w -r 3
```

### Event Monitoring

```bash
# Show recent events (last 30 minutes)
k8s-manager events

# Watch events in real-time
k8s-manager events -w

# Filter by event type
k8s-manager events -w --types Warning,Error

# Show events from last hour
k8s-manager events --since 60
```

### HPA Management

```bash
# List all HPAs in namespace
k8s-manager hpa list -n production

# Create HPA for deployment
k8s-manager hpa create my-app --min 2 --max 10 --cpu-percent 80

# Delete HPA
k8s-manager hpa delete my-app-hpa
```

### Health Checks

```bash
# Run comprehensive health check
k8s-manager health

# Verbose output with details
k8s-manager health -v
```

### Context Management

```bash
# List all contexts
k8s-manager context list

# Show current context
k8s-manager context current

# Switch context
k8s-manager context use dev-cluster
```

### Configuration

```bash
# Initialize config file (~/.k8smrc)
k8s-manager config init

# View current configuration
k8s-manager config view
```

Example `.k8smrc`:
```yaml
defaultNamespace: default
refreshRate: 5
logLines: 100
profiles:
  dev:
    namespace: development
    context: dev-cluster
    refreshRate: 3
  prod:
    namespace: production
    context: prod-cluster
    refreshRate: 10
```

### View Pod Logs

```bash
# Get last 100 lines of logs
k8s-manager logs my-pod -n default

# Follow logs in real-time
k8s-manager logs my-pod -f

# Get last 500 lines
k8s-manager logs my-pod -t 500
```

### Scale Deployments

```bash
# Scale deployment to 3 replicas
k8s-manager scale my-deployment --replicas 3

# Scale in specific namespace
k8s-manager scale my-deployment --replicas 5 -n production
```

### Generate Resource Reports

```bash
# Generate report for default namespace
k8s-manager report

# Generate report for specific namespace
k8s-manager report -n kube-system
```

## 📚 Command Reference

| Command | Description | Key Subcommands |
|---------|-------------|-----------------|
| `deploy` | Manage deployments | `list`, `status`, `history`, `restart`, `undo`, `rollback` |
| `service` | Manage services | `list`, `describe` |
| `configmap` | Manage ConfigMaps | `list`, `get`, `delete` |
| `secret` | Manage secrets | `list`, `get`, `delete` (with `--show-values`) |
| `monitor` | Monitor pod status | `-n, --namespace`, `-w, --watch`, `-r, --refresh` |
| `events` | Monitor events | `-n, --namespace`, `-w, --watch`, `--types`, `--since` |
| `hpa` | Manage HPAs | `list`, `create`, `delete` |
| `health` | Cluster health | `-v, --verbose` |
| `context` | Manage contexts | `list`, `use`, `current` |
| `config` | Manage configuration | `init`, `view` |
| `logs` | Collect pod logs | `-n, --namespace`, `-f, --follow`, `-t, --tail` |
| `scale` | Scale deployments | `-n, --namespace`, `-r, --replicas` |
| `report` | Generate reports | `-n, --namespace` |

## 🏗️ Development

### Project Structure

```
k8s-manager/
├── cmd/
│   └── k8s-manager/      # Main entry point (v0.3.0)
├── internal/
│   ├── commands/         # CLI commands (13 commands)
│   │   ├── monitor.go
│   │   ├── deploy.go      # NEW: Deployment management
│   │   ├── service.go     # NEW: Service management
│   │   ├── configmap.go   # NEW: ConfigMap management
│   │   ├── secret.go      # NEW: Secret management
│   │   ├── events.go
│   │   ├── hpa.go
│   │   ├── health.go
│   │   ├── context.go
│   │   ├── config.go
│   │   ├── logs.go
│   │   ├── scale.go
│   │   └── report.go
│   └── k8s/             # Kubernetes client wrapper (1000+ lines)
└── pkg/
    ├── config/          # Configuration management
    └── ui/              # Terminal UI utilities
```

### Building

```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Run tests
make test

# Clean build artifacts
make clean
```

### Technology Stack

- **CLI Framework**: [Cobra](https://github.com/spf13/cobra)
- **Kubernetes Client**: [client-go](https://github.com/kubernetes/client-go) v0.28.4
- **Configuration**: YAML with [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3)
- **Terminal UI**: ANSI color codes for cross-platform support

## 🎯 Roadmap

### Completed ✅
- [x] HPA (Horizontal Pod Autoscaler) integration
- [x] Event monitoring and alerting
- [x] Multi-cluster support
- [x] Config file support (.k8smrc)
- [x] Colored terminal output
- [x] Health check system
- [x] Deployment rollout management
- [x] Service discovery and management
- [x] ConfigMap/Secret management

### In Progress 🔨
- [ ] Metrics visualization with real metrics-server data
- [ ] Port-forward functionality
- [ ] Interactive TUI mode

### Planned 🔜
- [ ] Resource quota management
- [ ] Custom alerting rules (Slack, Discord webhooks)
- [ ] RBAC analysis and recommendations
- [ ] Plugin system
- [ ] Namespace management
- [ ] StatefulSet and DaemonSet management
- [ ] Backup and restore functionality

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

MIT License - see LICENSE file for details

## 👤 Author

**mustzee** - [GitHub](https://github.com/mustzee)

## 🙏 Acknowledgments

- Built with [Kubernetes client-go](https://github.com/kubernetes/client-go)
- Inspired by `kubectl`, `k9s`, and other Kubernetes tools

---

Built with ❤️ using Go and Kubernetes client-go | Version 0.3.0
