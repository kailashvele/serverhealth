# 🏥 ServerHealth

A beautiful, cross-platform CLI tool for monitoring server health with real-time Slack notifications.

[![Go Version](https://img.shields.io/badge/go-1.26+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey.svg)](https://github.com/kailashvele/serverhealth/releases)

## ✨ Features

- 🎨 **Interactive CLI** - Beautiful configuration wizard with arrow key navigation
- 📊 **Multi-Metric Monitoring** - Disk, CPU, and memory usage tracking
- 🔔 **Slack Notifications** - Real-time alerts when thresholds are exceeded
- 🚀 **Background Service** - Runs continuously as system service or daemon
- 🔧 **Cross-Platform** - Works on Linux, macOS, and Windows
- ⚙️ **Configurable** - Set custom thresholds and check intervals
- 📝 **Multiple Run Modes** - Foreground, background, or system service
- 🛡️ **Rate Limiting** - Prevents notification spam with daily limits
- 📋 **Easy Log Viewing** - Built-in log management and viewing

## 🚀 Quick Start

### Installation

**Option 1: One-line installer (Linux/macOS)**
```bash
curl -sSL https://raw.githubusercontent.com/kailashvele/serverhealth/main/install.sh | bash
```

**Option 2: Download from releases**
```bash
# Download the latest release for your platform
wget https://github.com/kailashvele/serverhealth/releases/latest/download/serverhealth-1.0.3-linux-amd64.tar.gz
tar -xzf serverhealth-1.0.3-linux-amd64.tar.gz
sudo mv serverhealth /usr/local/bin/
```

**Option 3: Package managers**
```bash
# Ubuntu/Debian (coming soon)
sudo apt install serverhealth

# CentOS/RHEL/Fedora (coming soon)
sudo yum install serverhealth

# macOS (coming soon)
brew install serverhealth
```

### Basic Usage

```bash
# 1. Configure monitoring settings
serverhealth configure

# 2. Start monitoring (foreground)
serverhealth start

# 3. Start in background
serverhealth start --background

# 4. Install as system service
sudo serverhealth install --config "${XDG_CONFIG_HOME:-$HOME/.config}/serverhealth/config.yaml"
sudo systemctl restart serverhealth  # Linux
# or
launchctl start serverhealth       # macOS

# 5. Check status
serverhealth status

# 6. View logs
serverhealth logs

# 7. Stop monitoring
serverhealth stop
```

## 📖 Documentation

### Configuration

ServerHealth uses an interactive configuration wizard that guides you through:

1. **Monitoring Options** - Choose which metrics to monitor
2. **Slack Webhooks** - Set up notification channels
3. **Alert Thresholds** - Configure when to receive alerts
4. **Check Intervals** - Set how often to check each metric

### Run Modes

| Mode | Command | Description |
|------|---------|-------------|
| **Foreground** | `serverhealth start` | Runs in terminal, shows live output |
| **Background** | `serverhealth start --daemon` | Runs as background process |
| **System Service** | `serverhealth install` | Installs as system service |

### Commands

| Command | Description |
|---------|-------------|
| `serverhealth configure` | Interactive configuration wizard |
| `serverhealth start` | Start monitoring (foreground) |
| `serverhealth start --background` | Start as background daemon |
| `serverhealth status` | Show current status and configuration |
| `serverhealth stop` | Stop all running instances |
| `serverhealth install` | Install as system service |
| `serverhealth uninstall` | Remove system service |
| `serverhealth logs` | View logs (live tail) |
| `serverhealth --help` | Show help information |

### Configuration File

Configuration is stored in:
- **Linux**: `~/.config/serverhealth/config.yaml`
- **macOS**: `~/Library/Application Support/serverhealth/config.yaml`
- **Windows**: `%APPDATA%\serverhealth\config.yaml`

Example configuration:
```yaml
disk_enabled: true
disk_threshold: 80
disk_check_interval_hours: 12
cpu_enabled: true
cpu_threshold: 85
memory_enabled: true
memory_threshold: 85
check_interval_minutes: 60
slack_disk_webhook_url: "https://hooks.slack.com/services/..."
slack_cpu_memory_webhook_url: "https://hooks.slack.com/services/..."
```

## 🛠️ Development

### Prerequisites

- Go 1.26 or higher
- Make (optional, for using Makefile)

### Build from Source

```bash
# Clone the repository
git clone https://github.com/kailashvele/serverhealth.git
cd serverhealth

# Install dependencies
go mod download

# Build for current platform
go build -o serverhealth .

# Or use the build script for all platforms
./build_release.sh 1.0.3
```

### Development Setup

```bash
# Install development dependencies
go mod download

# Run linting
make lint

# Run tests
make test

# Format code
make fmt

# Build for development
make build

# Run locally
./serverhealth configure
./serverhealth start
```

### Project Structure

```
serverhealth/
├── main.go                 # Application entry point
├── commands.go             # CLI commands implementation
├── config.go               # Configuration management
├── configuration_wizard.go # Interactive setup wizard
├── monitor.go              # Core monitoring logic
├── system_info.go          # System metrics collection
├── service_linux.go        # Linux service management
├── service_darwin.go       # macOS service management
├── service_windows.go      # Windows service management
├── service_fallback.go     # Fallback for unsupported platforms
├── syscall_unix.go         # Unix process management
├── syscall_windows.go      # Windows process management
├── build_release.sh        # Cross-platform build script
├── install.sh              # Installation script
└── Makefile               # Development commands
```

### Cross-Platform Build

The project supports building for multiple platforms:

```bash
# Build for all platforms
./build_release.sh 1.0.3

# Manual cross-compilation
GOOS=linux GOARCH=amd64 go build -o serverhealth-linux-amd64
GOOS=windows GOARCH=amd64 go build -o serverhealth-windows-amd64.exe
GOOS=darwin GOARCH=amd64 go build -o serverhealth-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o serverhealth-darwin-arm64
```

### Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Commands

```bash
# Run all checks
make dev

# Individual commands
make lint          # Run linter
make test          # Run tests
make build         # Build for current platform
make clean         # Clean build artifacts
make fmt           # Format code
```

## 🔧 Platform-Specific Notes

### Linux
Use one run mode per host. For systemd 247 or newer, install the binary
in a system path such as `/usr/local/bin/serverhealth`. Configure as your
normal user, then install or update the service with the following commands.

```bash
serverhealth configure
sudo serverhealth install --config "${XDG_CONFIG_HOME:-$HOME/.config}/serverhealth/config.yaml"
sudo systemctl restart serverhealth
sudo journalctl -u serverhealth -f
```

The installer enables the unit at boot and copies the validated settings into
`/etc/serverhealth/config.yaml` with mode 0600. Systemd supplies a read-only
credential to the service account. Service logs go to journald. No home
directory, PID file or separate log rotation is needed in this mode.

DEB and RPM installations already include the unit. Configure them directly
with `sudo env XDG_CONFIG_HOME=/etc serverhealth configure`, then run
`sudo systemctl enable --now serverhealth`. Restart after editing the service
configuration. A previous installation using the old unit must be reinstalled
or upgraded to pick up the new service definition. Foreground and standalone
background modes still use the operator's own configuration.

### macOS
- Uses `launchd` for service management
- Supports both user and system services
- Service files stored in `~/Library/LaunchAgents/` or `/Library/LaunchDaemons/`

### Windows
- Uses Windows Service Control Manager
- Requires administrator privileges for service installation
- Uses `sc` command for service management

## 📊 Monitoring Details

### Disk Usage
- Monitors root filesystem (`/`) on Unix systems
- Configurable threshold (default: 80%)
- Check interval in hours (default: 12 hours)

### CPU Usage
- Monitors overall CPU utilization
- Configurable threshold (default: 85%)
- Check interval in minutes (default: 60 minutes)

### Memory Usage
- Monitors RAM utilization
- Configurable threshold (default: 85%)
- Check interval in minutes (default: 60 minutes)

### Notification System
- Each metric is checked at startup and then on its own timer.
- The first reading at or above the threshold sends an alert. Repeated high readings are suppressed until a successful recovery message below the threshold.
- Up to five successfully delivered alerts per metric per local day. Recoveries are exempt. State is held in memory and resets on restart.
- Network errors, HTTP 429 and 5xx responses get up to three attempts with exponential backoff. Requests time out after 10 seconds, with a 45-second overall delivery deadline.
- Failed delivery leaves the incident unchanged. The next sample reevaluates the current condition. Check the journal for delivery or collection failures.

## 🔒 Security

- Configuration files are created with restricted permissions
- Service runs with dedicated system user (Linux)
- No sensitive data stored in logs
- Slack webhook URLs are stored securely

## 🐛 Troubleshooting

### Common Issues

**Service won't start**
```bash
# Check service status
systemctl status serverhealth

# View logs
serverhealth logs

# Check the active unit and service settings
systemctl cat serverhealth
sudo env XDG_CONFIG_HOME=/etc serverhealth status
```

**Permission denied**
```bash
# Ensure proper permissions
sudo chown root:root /etc/serverhealth /etc/serverhealth/config.yaml
sudo chmod 700 /etc/serverhealth
sudo chmod 600 /etc/serverhealth/config.yaml
sudo chmod 755 /usr/local/bin/serverhealth
```

**Configuration not found**
```bash
# Reconfigure
serverhealth configure

# Check config file location
ls -la ~/.config/serverhealth/
```

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Support

- 📧 **Email**: [kailashvele@gmail.com](mailto:kailashvele@gmail.com)
- 🐛 **Issues**: [GitHub Issues](https://github.com/kailashvele/serverhealth/issues)
- 💬 **Discussions**: [GitHub Discussions](https://github.com/kailashvele/serverhealth/discussions)

## 🎯 Roadmap

- [ ] More notification channels (Discord, Teams, Email)
- [ ] Network monitoring
- [ ] Process monitoring
- [ ] Database health checks
- [ ] Docker container monitoring
- [ ] Web dashboard
- [ ] Metric history and trends
- [ ] Custom metric plugins

---

Made with ❤️ by [Kailash Vele](https://github.com/kailashvele)
