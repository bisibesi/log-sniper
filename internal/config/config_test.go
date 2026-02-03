package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestServerConfig_Sanitize(t *testing.T) {
	tests := []struct {
		name    string
		port    int
		wantErr bool
	}{
		{"valid port 8080", 8080, false},
		{"valid port 1", 1, false},
		{"valid port 65535", 65535, false},
		{"invalid port 0", 0, true},
		{"invalid port -1", -1, true},
		{"invalid port 65536", 65536, true},
		{"invalid port 100000", 100000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ServerConfig{Port: tt.port}
			err := s.Sanitize()
			if (err != nil) != tt.wantErr {
				t.Errorf("ServerConfig.Sanitize() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTargetConfig_Sanitize(t *testing.T) {
	tests := []struct {
		name    string
		target  TargetConfig
		wantErr bool
	}{
		{
			name: "valid local target",
			target: TargetConfig{
				Name:     "local-log",
				Type:     "local",
				Path:     "/var/log/app.log",
				Encoding: "utf8",
			},
			wantErr: false,
		},
		{
			name: "valid ssh target with password",
			target: TargetConfig{
				Name:     "remote-log",
				Type:     "ssh",
				Path:     "/var/log/app.log",
				Encoding: "auto",
				SSH: SSHConfig{
					Host:     "192.168.1.100",
					User:     "admin",
					Password: "secret",
				},
			},
			wantErr: false,
		},
		{
			name: "valid ssh target with keypath",
			target: TargetConfig{
				Name:     "remote-log",
				Type:     "ssh",
				Path:     "/var/log/app.log",
				Encoding: "euc-kr",
				SSH: SSHConfig{
					Host:    "example.com",
					User:    "deploy",
					KeyPath: "/home/user/.ssh/id_rsa",
				},
			},
			wantErr: false,
		},
		{
			name: "missing name",
			target: TargetConfig{
				Type:     "local",
				Path:     "/var/log/app.log",
				Encoding: "utf8",
			},
			wantErr: true,
		},
		{
			name: "missing path",
			target: TargetConfig{
				Name:     "test",
				Type:     "local",
				Encoding: "utf8",
			},
			wantErr: true,
		},
		{
			name: "invalid type",
			target: TargetConfig{
				Name:     "test",
				Type:     "ftp",
				Path:     "/var/log/app.log",
				Encoding: "utf8",
			},
			wantErr: true,
		},
		{
			name: "ssh missing host",
			target: TargetConfig{
				Name:     "remote-log",
				Type:     "ssh",
				Path:     "/var/log/app.log",
				SSH: SSHConfig{
					User:     "admin",
					Password: "secret",
				},
			},
			wantErr: true,
		},
		{
			name: "ssh missing user",
			target: TargetConfig{
				Name:     "remote-log",
				Type:     "ssh",
				Path:     "/var/log/app.log",
				SSH: SSHConfig{
					Host:     "example.com",
					Password: "secret",
				},
			},
			wantErr: true,
		},
		{
			name: "ssh missing auth",
			target: TargetConfig{
				Name: "remote-log",
				Type: "ssh",
				Path: "/var/log/app.log",
				SSH: SSHConfig{
					Host: "example.com",
					User: "admin",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid encoding",
			target: TargetConfig{
				Name:     "test",
				Type:     "local",
				Path:     "/var/log/app.log",
				Encoding: "latin1",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.target.Sanitize()
			if (err != nil) != tt.wantErr {
				t.Errorf("TargetConfig.Sanitize() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_Sanitize_DefaultPort(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
	}

	err := cfg.Sanitize()
	if err != nil {
		t.Fatalf("Config.Sanitize() unexpected error: %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
}

func TestConfig_Sanitize_AutoColor(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Targets: []TargetConfig{
			{Name: "log1", Type: "local", Path: "/var/log/app1.log"},
			{Name: "log2", Type: "local", Path: "/var/log/app2.log"},
			{Name: "log3", Type: "local", Path: "/var/log/app3.log"},
			{Name: "log4", Type: "local", Path: "/var/log/app4.log"},
			{Name: "log5", Type: "local", Path: "/var/log/app5.log"},
			{Name: "log6", Type: "local", Path: "/var/log/app6.log"}, // Should wrap around
		},
	}

	err := cfg.Sanitize()
	if err != nil {
		t.Fatalf("Config.Sanitize() unexpected error: %v", err)
	}

	// Verify round-robin color assignment
	expectedColors := []string{
		"#3B82F6", // Blue
		"#10B981", // Green
		"#EF4444", // Red
		"#F97316", // Orange
		"#8B5CF6", // Purple
		"#3B82F6", // Blue again (wrapped)
	}

	for i, target := range cfg.Targets {
		if target.Color != expectedColors[i] {
			t.Errorf("target[%d] expected color %s, got %s", i, expectedColors[i], target.Color)
		}
	}
}

func TestConfig_Sanitize_AutoID(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Targets: []TargetConfig{
			{Name: "log1", Type: "local", Path: "/var/log/app.log"},
			{Name: "log2", Type: "ssh", Path: "/var/log/app.log", SSH: SSHConfig{Host: "host1", User: "user", Password: "pass"}},
		},
	}

	err := cfg.Sanitize()
	if err != nil {
		t.Fatalf("Config.Sanitize() unexpected error: %v", err)
	}

	// Verify IDs are auto-generated and not empty
	if cfg.Targets[0].ID == "" {
		t.Error("target[0] ID should be auto-generated, got empty string")
	}
	if cfg.Targets[1].ID == "" {
		t.Error("target[1] ID should be auto-generated, got empty string")
	}

	// Verify IDs are different (different paths/hosts)
	if cfg.Targets[0].ID == cfg.Targets[1].ID {
		t.Error("auto-generated IDs should be unique")
	}
}

func TestConfig_Sanitize_DuplicateID(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Targets: []TargetConfig{
			{ID: "duplicate", Name: "log1", Type: "local", Path: "/var/log/app1.log"},
			{ID: "duplicate", Name: "log2", Type: "local", Path: "/var/log/app2.log"},
			{ID: "duplicate", Name: "log3", Type: "local", Path: "/var/log/app3.log"},
		},
	}

	err := cfg.Sanitize()
	if err != nil {
		t.Fatalf("Config.Sanitize() unexpected error: %v", err)
	}

	// Verify duplicate IDs get suffixes
	if cfg.Targets[0].ID != "duplicate" {
		t.Errorf("target[0] expected ID 'duplicate', got '%s'", cfg.Targets[0].ID)
	}
	if cfg.Targets[1].ID != "duplicate-1" {
		t.Errorf("target[1] expected ID 'duplicate-1', got '%s'", cfg.Targets[1].ID)
	}
	if cfg.Targets[2].ID != "duplicate-2" {
		t.Errorf("target[2] expected ID 'duplicate-2', got '%s'", cfg.Targets[2].ID)
	}
}

func TestConfig_Sanitize_DefaultEncoding(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Targets: []TargetConfig{
			{Name: "log1", Type: "local", Path: "/var/log/app.log"}, // No encoding specified
		},
	}

	err := cfg.Sanitize()
	if err != nil {
		t.Fatalf("Config.Sanitize() unexpected error: %v", err)
	}

	if cfg.Targets[0].Encoding != "auto" {
		t.Errorf("expected default encoding 'auto', got '%s'", cfg.Targets[0].Encoding)
	}
}

func TestLoad_DefaultConfig(t *testing.T) {
	// Create temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "logsniper-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Change to temp directory
	oldWd, _ := os.Getwd()
	defer os.Chdir(oldWd)
	os.Chdir(tmpDir)

	// Test loading with no config file (should use defaults)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	// Verify default port
	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
}

func TestLoad_WithConfigFile(t *testing.T) {
	// Create temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "logsniper-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a config.yaml file
	configContent := `
server:
  port: 9090

targets:
  - name: "Test Log"
    type: "local"
    path: "/var/log/test.log"
    color: "#FF5733"
    encoding: "utf8"

alert:
  enabled: true
  webhookURL: "https://hooks.slack.com/services/TEST"
`
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	// Change to temp directory
	oldWd, _ := os.Getwd()
	defer os.Chdir(oldWd)
	os.Chdir(tmpDir)

	// Load config
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	// Verify loaded values
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}

	if len(cfg.Targets) != 1 {
		t.Fatalf("expected 1 target, got %d", len(cfg.Targets))
	}

	target := cfg.Targets[0]
	if target.Name != "Test Log" {
		t.Errorf("expected name 'Test Log', got '%s'", target.Name)
	}
	if target.Color != "#FF5733" {
		t.Errorf("expected color '#FF5733', got '%s'", target.Color)
	}

	if !cfg.Alert.Enabled {
		t.Error("expected alert.enabled to be true")
	}
	if cfg.Alert.WebhookURL != "https://hooks.slack.com/services/TEST" {
		t.Errorf("unexpected webhook URL: %s", cfg.Alert.WebhookURL)
	}
}

func TestGenerateID(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		path     string
		wantSame bool
		host2    string
		path2    string
	}{
		{
			name:     "same host and path",
			host:     "example.com",
			path:     "/var/log/app.log",
			wantSame: true,
			host2:    "example.com",
			path2:    "/var/log/app.log",
		},
		{
			name:     "different path",
			host:     "example.com",
			path:     "/var/log/app.log",
			wantSame: false,
			host2:    "example.com",
			path2:    "/var/log/other.log",
		},
		{
			name:     "different host",
			host:     "example.com",
			path:     "/var/log/app.log",
			wantSame: false,
			host2:    "other.com",
			path2:    "/var/log/app.log",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id1 := generateID(tt.host, tt.path)
			id2 := generateID(tt.host2, tt.path2)

			if tt.wantSame && id1 != id2 {
				t.Errorf("expected same ID for identical inputs, got '%s' and '%s'", id1, id2)
			}
			if !tt.wantSame && id1 == id2 {
				t.Errorf("expected different IDs for different inputs, got '%s' and '%s'", id1, id2)
			}

			// Verify ID length (8 hex characters)
			if len(id1) != 8 {
				t.Errorf("expected ID length 8, got %d", len(id1))
			}
		})
	}
}
