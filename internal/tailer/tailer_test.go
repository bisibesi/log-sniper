package tailer

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestLogLineType(t *testing.T) {
	tests := []struct {
		name     string
		lineType LogLineType
		expected string
	}{
		{"log type", LogTypeLog, "LOG"},
		{"status type", LogTypeStatus, "STATUS"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.lineType) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(tt.lineType))
			}
		})
	}
}

func TestCreateStatusLine(t *testing.T) {
	targetID := "test-target"
	content := "Test status message"

	line := CreateStatusLine(targetID, content)

	if line.TargetID != targetID {
		t.Errorf("expected targetID %s, got %s", targetID, line.TargetID)
	}
	if line.Content != content {
		t.Errorf("expected content %s, got %s", content, line.Content)
	}
	if line.Type != LogTypeStatus {
		t.Errorf("expected type %s, got %s", LogTypeStatus, line.Type)
	}
	if time.Since(line.Timestamp) > time.Second {
		t.Error("timestamp should be recent")
	}
}

func TestCreateLogLine(t *testing.T) {
	targetID := "test-target"
	content := "Test log message"

	line := CreateLogLine(targetID, content)

	if line.TargetID != targetID {
		t.Errorf("expected targetID %s, got %s", targetID, line.TargetID)
	}
	if line.Content != content {
		t.Errorf("expected content %s, got %s", content, line.Content)
	}
	if line.Type != LogTypeLog {
		t.Errorf("expected type %s, got %s", LogTypeLog, line.Type)
	}
	if time.Since(line.Timestamp) > time.Second {
		t.Error("timestamp should be recent")
	}
}

func TestDetectEncoding(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected EncodingType
	}{
		{
			name:     "valid UTF-8",
			input:    "Hello, World! 你好世界",
			expected: EncodingUTF8,
		},
		{
			name:     "ASCII (valid UTF-8)",
			input:    "Simple ASCII text",
			expected: EncodingUTF8,
		},
		{
			name:     "invalid UTF-8 bytes",
			input:    "\xff\xfe\x00\x00", // Invalid UTF-8 sequence
			expected: EncodingEUCKR,
		},
		{
			name:     "empty string",
			input:    "",
			expected: EncodingUTF8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)
			detected, err := DetectEncoding(reader)
			if err != nil {
				t.Fatalf("DetectEncoding() unexpected error: %v", err)
			}
			if detected != tt.expected {
				t.Errorf("expected encoding %s, got %s", tt.expected, detected)
			}
		})
	}
}

func TestWrapEncodingReader_UTF8(t *testing.T) {
	input := "Hello, World!"
	reader := strings.NewReader(input)
	
	wrapped := WrapEncodingReader(reader, EncodingUTF8, nil)
	
	// Should return the same reader for UTF-8
	if wrapped == nil {
		t.Error("expected non-nil reader")
	}
}

func TestWrapEncodingReader_EUCKR(t *testing.T) {
	input := "Hello, World!"
	reader := strings.NewReader(input)
	
	wrapped := WrapEncodingReader(reader, EncodingEUCKR, nil)
	
	// Should return a transformed reader for EUC-KR
	if wrapped == nil {
		t.Error("expected non-nil reader")
	}
	
	// The wrapped reader should be different from the original
	if wrapped == reader {
		t.Error("expected wrapped reader to be different for EUC-KR encoding")
	}
}

func TestWrapEncodingReader_Auto_ValidUTF8(t *testing.T) {
	input := "Hello, World!"
	reader := strings.NewReader(input)
	sniffBuffer := []byte("Valid UTF-8 text")
	
	wrapped := WrapEncodingReader(reader, EncodingAuto, sniffBuffer)
	
	// Should detect UTF-8 and return reader as-is
	if wrapped == nil {
		t.Error("expected non-nil reader")
	}
}

func TestWrapEncodingReader_Auto_InvalidUTF8(t *testing.T) {
	input := "Hello, World!"
	reader := strings.NewReader(input)
	sniffBuffer := []byte{0xff, 0xfe, 0x00, 0x00} // Invalid UTF-8
	
	wrapped := WrapEncodingReader(reader, EncodingAuto, sniffBuffer)
	
	// Should detect non-UTF-8 and wrap with EUC-KR decoder
	if wrapped == nil {
		t.Error("expected non-nil reader")
	}
	
	if wrapped == reader {
		t.Error("expected wrapped reader for invalid UTF-8")
	}
}

func TestWrapEncodingReader_Auto_EmptyBuffer(t *testing.T) {
	input := "Hello, World!"
	reader := strings.NewReader(input)
	
	wrapped := WrapEncodingReader(reader, EncodingAuto, nil)
	
	// Should default to UTF-8 for empty buffer
	if wrapped == nil {
		t.Error("expected non-nil reader")
	}
}

func TestEncodingTypeConstants(t *testing.T) {
	if EncodingUTF8 != "utf8" {
		t.Errorf("expected EncodingUTF8 to be 'utf8', got '%s'", EncodingUTF8)
	}
	if EncodingEUCKR != "euc-kr" {
		t.Errorf("expected EncodingEUCKR to be 'euc-kr', got '%s'", EncodingEUCKR)
	}
	if EncodingAuto != "auto" {
		t.Errorf("expected EncodingAuto to be 'auto', got '%s'", EncodingAuto)
	}
}

func TestUTF8Validation(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		isValid  bool
	}{
		{"valid ASCII", []byte("Hello World"), true},
		{"valid UTF-8 Chinese", []byte("你好世界"), true},
		{"valid UTF-8 Korean", []byte("안녕하세요"), true},
		{"valid UTF-8 emoji", []byte("Hello 👋 World"), true},
		{"invalid UTF-8", []byte{0xff, 0xfe}, false},
		{"invalid UTF-8 sequence", []byte{0xc3, 0x28}, false},
		{"empty", []byte(""), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := utf8.Valid(tt.input)
			if isValid != tt.isValid {
				t.Errorf("expected utf8.Valid() = %v, got %v for input %v", tt.isValid, isValid, tt.input)
			}
		})
	}
}

func TestLogLineStruct(t *testing.T) {
	now := time.Now()
	line := LogLine{
		TargetID:  "test-id",
		Timestamp: now,
		Content:   "test content",
		Type:      LogTypeLog,
	}

	if line.TargetID != "test-id" {
		t.Errorf("expected TargetID 'test-id', got '%s'", line.TargetID)
	}
	if line.Timestamp != now {
		t.Errorf("expected timestamp %v, got %v", now, line.Timestamp)
	}
	if line.Content != "test content" {
		t.Errorf("expected content 'test content', got '%s'", line.Content)
	}
	if line.Type != LogTypeLog {
		t.Errorf("expected type LOG, got %s", line.Type)
	}
}

func TestSSHConfigStruct(t *testing.T) {
	cfg := SSHConfig{
		Host:     "example.com:22",
		User:     "admin",
		Password: "secret",
		KeyPath:  "/path/to/key",
	}

	if cfg.Host != "example.com:22" {
		t.Errorf("expected host 'example.com:22', got '%s'", cfg.Host)
	}
	if cfg.User != "admin" {
		t.Errorf("expected user 'admin', got '%s'", cfg.User)
	}
	if cfg.Password != "secret" {
		t.Errorf("expected password 'secret', got '%s'", cfg.Password)
	}
	if cfg.KeyPath != "/path/to/key" {
		t.Errorf("expected keyPath '/path/to/key', got '%s'", cfg.KeyPath)
	}
}

func TestSSHConstants(t *testing.T) {
	if SSHReconnectDelay != 3*time.Second {
		t.Errorf("expected SSHReconnectDelay to be 3s, got %v", SSHReconnectDelay)
	}
	if SSHDialTimeout != 10*time.Second {
		t.Errorf("expected SSHDialTimeout to be 10s, got %v", SSHDialTimeout)
	}
}
