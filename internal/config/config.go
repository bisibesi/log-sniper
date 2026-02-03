package config

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Port int `mapstructure:"port"`
}

// SSHConfig holds SSH connection details
type SSHConfig struct {
	Host     string `mapstructure:"host"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	KeyPath  string `mapstructure:"keyPath"`
}

// TargetConfig represents a single log target (local or remote)
type TargetConfig struct {
	ID       string    `mapstructure:"id"`
	Name     string    `mapstructure:"name"`
	Color    string    `mapstructure:"color"`
	Type     string    `mapstructure:"type"` // "local" or "ssh"
	Path     string    `mapstructure:"path"`
	Encoding string    `mapstructure:"encoding"` // "auto", "utf8", "euc-kr"
	SSH      SSHConfig `mapstructure:"ssh"`
}

// AlertConfig holds Slack webhook settings
type AlertConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	WebhookURL string `mapstructure:"webhookURL"`
}

// Config is the root configuration structure
type Config struct {
	Server        ServerConfig   `mapstructure:"server"`
	Targets       []TargetConfig `mapstructure:"targets"`
	Alert         AlertConfig    `mapstructure:"alert"`
	ErrorKeywords []string       `mapstructure:"error_keywords"`
}

// Predefined color palette for auto-assignment
var colorPalette = []string{
	"#3B82F6", // Blue
	"#10B981", // Green
	"#EF4444", // Red
	"#F97316", // Orange
	"#8B5CF6", // Purple
}

// Load reads configuration from config.yaml and environment variables.
// It returns an error if the config file cannot be read or parsed.
func Load() (*Config, error) {
	v := viper.New()

	// Set config file name and path (executable's directory)
	execPath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("failed to get executable path: %w", err)
	}
	execDir := filepath.Dir(execPath)

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(execDir)     // Executable directory
	v.AddConfigPath(".")         // Current directory (for development)
	v.AddConfigPath("./configs") // Optional configs folder

	// Environment variable support (prefix: LOGSNIPER_)
	v.SetEnvPrefix("LOGSNIPER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Set defaults
	v.SetDefault("server.port", 8080)

	// Read config file (optional - don't fail if missing)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found - proceed with defaults and env vars
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Sanitize configuration
	if err := cfg.Sanitize(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// Sanitize validates and applies smart defaults to the entire configuration
func (c *Config) Sanitize() error {
	// Sanitize Server Config
	if err := c.Server.Sanitize(); err != nil {
		return fmt.Errorf("server config: %w", err)
	}

	// Track used IDs to detect duplicates
	usedIDs := make(map[string]int)
	colorIndex := 0

	// Sanitize each target
	for i := range c.Targets {
		target := &c.Targets[i]

		// Auto-generate ID if empty
		if target.ID == "" {
			target.ID = generateID(target.SSH.Host, target.Path)
		}

		// Handle duplicate IDs
		if count, exists := usedIDs[target.ID]; exists {
			usedIDs[target.ID] = count + 1
			target.ID = fmt.Sprintf("%s-%d", target.ID, count)
		} else {
			usedIDs[target.ID] = 1
		}

		// Auto-assign color from palette (round-robin)
		if target.Color == "" {
			target.Color = colorPalette[colorIndex%len(colorPalette)]
			colorIndex++
		}

		// Default encoding to "auto"
		if target.Encoding == "" {
			target.Encoding = "auto"
		}

		// Validate target
		if err := target.Sanitize(); err != nil {
			return fmt.Errorf("target[%d] (%s): %w", i, target.ID, err)
		}
	}

	return nil
}

// Sanitize validates ServerConfig fields
func (s *ServerConfig) Sanitize() error {
	// Validate port range
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", s.Port)
	}
	return nil
}

// Sanitize validates TargetConfig fields
func (t *TargetConfig) Sanitize() error {
	// Validate required fields
	if t.Name == "" {
		return fmt.Errorf("name is required")
	}
	if t.Path == "" {
		return fmt.Errorf("path is required")
	}

	// Validate type
	t.Type = strings.ToLower(t.Type)
	if t.Type != "local" && t.Type != "ssh" {
		return fmt.Errorf("type must be 'local' or 'ssh', got '%s'", t.Type)
	}

	// Validate SSH config if type is ssh
	if t.Type == "ssh" {
		if t.SSH.Host == "" {
			return fmt.Errorf("ssh.host is required for ssh type")
		}
		if t.SSH.User == "" {
			return fmt.Errorf("ssh.user is required for ssh type")
		}
		// Either password or keyPath must be provided
		if t.SSH.Password == "" && t.SSH.KeyPath == "" {
			return fmt.Errorf("either ssh.password or ssh.keyPath must be provided")
		}
	}

	// Validate encoding
	validEncodings := []string{"auto", "utf8", "utf-8", "euc-kr"}
	encodingValid := false
	for _, valid := range validEncodings {
		if strings.ToLower(t.Encoding) == valid {
			encodingValid = true
			break
		}
	}
	if !encodingValid {
		return fmt.Errorf("encoding must be one of [auto, utf8, euc-kr], got '%s'", t.Encoding)
	}

	return nil
}

// generateID creates a unique ID from host and path using SHA256
func generateID(host, path string) string {
	// For local files, host is empty
	source := host + path
	hash := sha256.Sum256([]byte(source))
	// Return first 8 characters of hex hash
	return fmt.Sprintf("%x", hash[:4])
}
