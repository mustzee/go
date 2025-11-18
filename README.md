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

# Monitor pods with colors and auto-refresh
k8s-manager monitor -w -r 3

# Watch events in real-time
k8s-manager events -w

# Create HPA for auto-scaling
k8s-manager hpa create my-deployment --min 2 --max 10 --cpu-percent 75
```

## 📖 Usage Guide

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

| Command | Description | Key Flags |
|---------|-------------|-----------|
| `monitor` | Monitor pod and service status | `-n, --namespace`, `-w, --watch`, `-r, --refresh` |
| `events` | Monitor Kubernetes events | `-n, --namespace`, `-w, --watch`, `--types`, `--since` |
| `hpa` | Manage HPAs | `list`, `create`, `delete` subcommands |
| `health` | Cluster health diagnostics | `-v, --verbose` |
| `context` | Manage kubectl contexts | `list`, `use`, `current` subcommands |
| `config` | Manage configuration | `init`, `view` subcommands |
| `logs` | Collect and analyze pod logs | `-n, --namespace`, `-f, --follow`, `-t, --tail` |
| `scale` | Scale deployments | `-n, --namespace`, `-r, --replicas` |
| `report` | Generate resource reports | `-n, --namespace` |

## 🏗️ Development

### Project Structure

```
k8s-manager/
├── cmd/
│   └── k8s-manager/      # Main entry point
├── internal/
│   ├── commands/         # CLI commands (monitor, events, hpa, etc.)
│   └── k8s/             # Kubernetes client wrapper
├── pkg/
│   ├── config/          # Configuration management
│   └── ui/              # Terminal UI utilities (colors, icons)
└── go.mod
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

### Planned 🔜
- [ ] Metrics visualization with charts (TUI)
- [ ] Resource quota management
- [ ] Custom alerting rules (Slack, Discord webhooks)
- [ ] Deployment rollout management
- [ ] RBAC analysis and recommendations
- [ ] Plugin system
- [ ] Interactive mode (TUI dashboard)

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

Built with ❤️ using Go and Kubernetes client-go | Version 0.2.0
