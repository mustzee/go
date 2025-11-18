# Changelog

All notable changes to this project will be documented in this file.

## [0.2.0] - 2025-11-18

### Added
- **Event Monitoring**: Real-time Kubernetes event watching with filtering
  - `k8s-manager events` command with watch mode
  - Filter by event types (Warning, Error, Normal)
  - Time-based filtering (--since flag)

- **HPA Management**: Horizontal Pod Autoscaler support
  - `k8s-manager hpa list` - List all HPAs
  - `k8s-manager hpa create` - Create HPA with CPU-based autoscaling
  - `k8s-manager hpa delete` - Delete HPA

- **Health Checks**: Comprehensive cluster diagnostics
  - `k8s-manager health` command
  - API server health check
  - Node status verification
  - System pod monitoring
  - Verbose mode for detailed output

- **Context Management**: Multi-cluster support
  - `k8s-manager context list` - List all contexts
  - `k8s-manager context use` - Switch contexts
  - `k8s-manager context current` - Show current context

- **Configuration System**: Persistent settings
  - `k8s-manager config init` - Initialize config file
  - `k8s-manager config view` - View current configuration
  - Support for `.k8smrc` YAML configuration file
  - Environment profiles (dev, prod, etc.)
  - Custom default settings

- **UI Enhancements**:
  - Colored terminal output (ANSI colors)
  - Status-based color coding (green for healthy, red for errors, etc.)
  - Icons for better visual feedback
  - Enhanced pod monitoring display with running count
  - Better formatted tables

### Changed
- Updated version to 0.2.0
- Improved monitor command with colored status indicators
- Enhanced error messages with visual icons

### Technical
- Added `pkg/config` package for configuration management
- Added `pkg/ui` package for terminal UI utilities
- Extended `k8s.Client` with new methods:
  - GetEvents, WatchEvents
  - ListHPAs, CreateHPA, DeleteHPA
  - GetNodes, CheckAPIServer
  - ListContexts, SwitchContext
- Added support for `gopkg.in/yaml.v3` for configuration parsing

## [0.1.0] - 2025-11-18

### Added
- Initial release
- Basic pod monitoring with watch mode
- Log collection and streaming
- Deployment scaling
- Resource usage reporting
- CLI built with Cobra
- Kubernetes client-go integration
