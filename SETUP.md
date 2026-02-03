# Log Sniper - Setup Instructions

## Prerequisites Installation

### Install Go 1.23+

#### Windows
1. Download installer from: https://go.dev/dl/
2. Run the MSI installer
3. Verify installation:
   ```powershell
   go version
   # Expected: go version go1.23.x windows/amd64
   ```

#### Linux/macOS
```bash
# Download and install
wget https://go.dev/dl/go1.23.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.23.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Verify
go version
```

## Project Setup

### 1. Initialize Go Module
```bash
cd log-sniper
go mod init github.com/user/log-sniper
```

### 2. Install Dependencies
```bash
# Install Viper for configuration
go get github.com/spf13/viper

# Install SSH library (for future phases)
go get golang.org/x/crypto/ssh
```

### 3. Verify Installation
```bash
# Run tests
go test ./internal/config -v

# Expected output:
# === RUN   TestServerConfig_Sanitize
# === RUN   TestServerConfig_Sanitize/valid_port_8080
# ...
# PASS
# ok      github.com/user/log-sniper/internal/config      0.120s
```

### 4. Build Binary
```bash
# For current platform
go build -o log-sniper cmd/log-sniper/main.go

# For Windows (cross-compile from Linux/Mac)
GOOS=windows GOARCH=amd64 go build -o log-sniper.exe cmd/log-sniper/main.go

# For Linux (cross-compile from Windows)
$env:GOOS="linux"
$env:GOARCH="amd64"
go build -o log-sniper cmd/log-sniper/main.go
```

## Configuration

### 1. Create config.yaml
```bash
# Copy example file
cp config.yaml.example config.yaml

# Edit with your settings
notepad config.yaml  # Windows
nano config.yaml     # Linux/macOS
```

### 2. Sample Configuration
```yaml
server:
  port: 8080

targets:
  - name: "Application Log"
    type: "local"
    path: "C:\\logs\\app.log"  # Windows path
    # path: "/var/log/app.log"  # Linux path

  - name: "Remote Server"
    type: "ssh"
    path: "/var/log/nginx/access.log"
    ssh:
      host: "192.168.1.100"
      user: "admin"
      password: "your-password"
```

## Troubleshooting

### "go: command not found"
- Ensure Go is installed and in your PATH
- Windows: Check Environment Variables (System Properties → Advanced)
- Linux/macOS: Add to `~/.bashrc` or `~/.zshrc`:
  ```bash
  export PATH=$PATH:/usr/local/go/bin
  ```

### Module initialization errors
```bash
# Clean and retry
go clean -modcache
go mod init github.com/user/log-sniper
go mod tidy
```

### Test failures
```bash
# Run with verbose output to see details
go test ./internal/config -v

# Run specific test
go test ./internal/config -run TestServerConfig_Sanitize -v
```

## Development Workflow

### 1. Make Changes
Edit files in `internal/config/`

### 2. Run Tests
```bash
# Quick test
go test ./internal/config

# With coverage
go test ./internal/config -cover

# Generate HTML coverage report
go test ./internal/config -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### 3. Format Code
```bash
# Format all Go files
go fmt ./...

# Run linter (install first: go install golang.org/x/lint/golint@latest)
golint ./...
```

### 4. Build and Run
```bash
# Build
go build -o log-sniper cmd/log-sniper/main.go

# Run
./log-sniper  # Linux/macOS
.\log-sniper.exe  # Windows
```

## Project Status

### ✅ Phase 1: Configuration Package (COMPLETE)
- [x] Viper integration
- [x] Smart sanitization
- [x] Comprehensive tests
- [x] Documentation

### 🔄 Phase 2: Local Log Tailing (NEXT)
- [ ] File watcher implementation
- [ ] Rotation detection
- [ ] Line buffering

### 🔜 Phase 3: SSH Integration
- [ ] SSH client wrapper
- [ ] Remote file tailing
- [ ] Connection pooling

### 🔜 Phase 4: WebSocket Server
- [ ] Real-time log streaming
- [ ] Web UI (embedded)
- [ ] Split-view (All/Error)

### 🔜 Phase 5: Alerting
- [ ] Slack webhook integration
- [ ] Error pattern detection
- [ ] Rate limiting

## Support

For questions or issues:
1. Check `docs/PHASE1_REFERENCE.md` for detailed docs
2. Review test cases in `internal/config/config_test.go`
3. Examine example config in `config.yaml.example`

---

**Ready to proceed to Phase 2!** 🚀
