# k8s-manager 🚀

A powerful Kubernetes management CLI tool built with Go.

## Features

- 📊 **Pod/Service Monitoring**: Real-time status monitoring with watch mode
- 📈 **Auto-scaling**: Manual and automatic deployment scaling
- 📝 **Log Collection**: Stream and analyze pod logs
- 📋 **Resource Reporting**: Comprehensive CPU, memory, and storage reports

## Installation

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

## Usage

### Monitor Pods

```bash
# Monitor pods in default namespace
k8s-manager monitor

# Monitor pods in specific namespace
k8s-manager monitor -n kube-system

# Enable watch mode with auto-refresh
k8s-manager monitor -w -r 3

# Watch mode refreshes every 3 seconds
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

## Command Reference

| Command | Description | Flags |
|---------|-------------|-------|
| `monitor` | Monitor pod and service status | `-n, --namespace`, `-w, --watch`, `-r, --refresh` |
| `logs` | Collect and analyze pod logs | `-n, --namespace`, `-f, --follow`, `-t, --tail` |
| `scale` | Scale deployments | `-n, --namespace`, `-r, --replicas` |
| `report` | Generate resource usage reports | `-n, --namespace` |

## Development

### Project Structure

```
k8s-manager/
├── cmd/
│   └── k8s-manager/      # Main entry point
├── internal/
│   ├── commands/         # CLI commands
│   ├── k8s/             # Kubernetes client wrapper
│   ├── monitor/         # Monitoring logic
│   └── reporter/        # Reporting logic
├── pkg/
│   └── version/         # Version info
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

# Run linter
make lint
```

### Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Roadmap

- [ ] HPA (Horizontal Pod Autoscaler) integration
- [ ] Metrics visualization with charts
- [ ] Event monitoring and alerting
- [ ] Resource quota management
- [ ] Multi-cluster support
- [ ] Config file support (.k8smrc)
- [ ] Plugin system

## License

MIT License - see LICENSE file for details

## Author

**mustzee** - [GitHub](https://github.com/mustzee)

---

Built with ❤️ using Go and Kubernetes client-go
