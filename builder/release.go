package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// BuildTarget represents a build target platform
type BuildTarget struct {
	OS   string
	Arch string
	Ext  string
}

var targets = []BuildTarget{
	{OS: "windows", Arch: "amd64", Ext: ".exe"},
	{OS: "linux", Arch: "amd64", Ext: ""},
}

const (
	distDir    = "dist"
	ldflags    = "-s -w"
	appName    = "logsniper"
	mainPath   = "./cmd/logsniper"
	configFile = "config.yaml.example"
)

func main() {
	log.Println("🔨 Log Sniper Release Builder")
	log.Println("=============================")

	startTime := time.Now()

	// Clean dist directory
	if err := cleanDist(); err != nil {
		log.Fatalf("Failed to clean dist: %v", err)
	}

	// Create dist directory
	if err := os.MkdirAll(distDir, 0755); err != nil {
		log.Fatalf("Failed to create dist directory: %v", err)
	}

	// Build for each target
	for _, target := range targets {
		if err := buildTarget(target); err != nil {
			log.Printf("❌ Failed to build %s/%s: %v", target.OS, target.Arch, err)
			continue
		}
		log.Printf("✅ Built %s/%s", target.OS, target.Arch)
	}

	// Copy config file
	if err := copyConfig(); err != nil {
		log.Printf("⚠️  Failed to copy config: %v", err)
	} else {
		log.Println("✅ Copied config.yaml.example")
	}

	// Create README
	if err := createReleaseReadme(); err != nil {
		log.Printf("⚠️  Failed to create README: %v", err)
	} else {
		log.Println("✅ Created dist/README.txt")
	}

	elapsed := time.Since(startTime)
	log.Printf("\n🎉 Build completed in %s", elapsed.Round(time.Millisecond))
	log.Printf("📦 Artifacts in: %s/", distDir)

	// List built files
	listArtifacts()
}

// cleanDist removes the dist directory
func cleanDist() error {
	log.Println("🧹 Cleaning dist directory...")
	if _, err := os.Stat(distDir); os.IsNotExist(err) {
		return nil
	}
	return os.RemoveAll(distDir)
}

// buildTarget builds for a specific target platform
func buildTarget(target BuildTarget) error {
	log.Printf("🔨 Building %s/%s...", target.OS, target.Arch)

	// Set output path
	outputName := fmt.Sprintf("%s-%s-%s%s", appName, target.OS, target.Arch, target.Ext)
	outputPath := filepath.Join(distDir, outputName)

	// Prepare build command
	cmd := exec.Command("go", "build",
		"-ldflags", ldflags,
		"-o", outputPath,
		mainPath,
	)

	// Set environment variables
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("GOOS=%s", target.OS),
		fmt.Sprintf("GOARCH=%s", target.Arch),
		"CGO_ENABLED=0",
	)

	// Set stdout/stderr
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run build
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	// Get file size
	info, err := os.Stat(outputPath)
	if err != nil {
		return fmt.Errorf("failed to stat output: %w", err)
	}

	sizeMB := float64(info.Size()) / 1024 / 1024
	log.Printf("   📊 Size: %.2f MB", sizeMB)

	return nil
}

// copyConfig copies the example config to dist
func copyConfig() error {
	src := configFile
	dst := filepath.Join(distDir, "config.yaml")

	return copyFile(src, dst)
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// createReleaseReadme creates a README in the dist folder
func createReleaseReadme() error {
	readmePath := filepath.Join(distDir, "README.txt")

	content := `Log Sniper - Real-time Log Monitor
===================================

Version: 1.0.0
Build Date: ` + time.Now().Format("2006-01-02") + `
Platform: Multi-platform (Windows/Linux)

Quick Start
-----------

1. Copy config.yaml to the same directory as the executable
2. Edit config.yaml with your log targets
3. Run the executable:
   
   Windows:
   > logsniper-windows-amd64.exe

   Linux:
   $ ./logsniper-linux-amd64

4. Open your browser to http://localhost:8080

Configuration
-------------

Edit config.yaml to configure:
- Server port (default: 8080)
- Log targets (local files or SSH connections)
- Error keywords for detection
- Slack webhook for alerts (optional)

Example config.yaml:
--------------------

server:
  port: 8080

targets:
  - name: "Application Log"
    type: local
    path: "/var/log/app.log"
    encoding: utf-8
    color: "#3B82F6"

  - name: "Remote Server"
    type: ssh
    path: "/var/log/syslog"
    encoding: utf-8
    color: "#10B981"
    ssh:
      host: "server.example.com:22"
      user: "admin"
      privateKeyPath: "/path/to/key"

alert:
  enabled: false
  webhookURL: ""

error_keywords:
  - error
  - fatal
  - exception

Features
--------

✅ Real-time log streaming
✅ WebSocket-based live updates
✅ Split-view dashboard (All logs / Errors only)
✅ Color-coded log sources
✅ Auto-reconnecting SSH connections
✅ Auto-encoding detection (UTF-8/EUC-KR)
✅ Slack alerting with throttling
✅ Snapshot download (save logs as .txt)
✅ Performance optimized (max 2000 logs)

Troubleshooting
---------------

Q: Port 8080 already in use
A: Change server.port in config.yaml

Q: SSH connection fails
A: Check SSH credentials and host:port format

Q: Logs not appearing
A: Check file path and permissions

Q: High memory usage
A: Increase max log limit or reduce targets

Support
-------

Documentation: README.md in project repository
License: MIT
Author: Senior Go Tech Lead
Created: 2026-02-03

---

Built with ❤️ using Go
`

	return os.WriteFile(readmePath, []byte(content), 0644)
}

// listArtifacts lists all files in dist directory
func listArtifacts() error {
	log.Println("\n📦 Artifacts:")
	log.Println("-------------")

	entries, err := os.ReadDir(distDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		size := "N/A"
		if !entry.IsDir() {
			sizeMB := float64(info.Size()) / 1024 / 1024
			size = fmt.Sprintf("%.2f MB", sizeMB)
		}

		log.Printf("   %s - %s", entry.Name(), size)
	}

	return nil
}
