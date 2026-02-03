package parser

import (
	"strings"
	"testing"
	"time"
)

func TestNewErrorPattern(t *testing.T) {
	tests := []struct {
		name     string
		keywords []string
		wantErr  bool
	}{
		{
			name:     "valid keywords",
			keywords: []string{"error", "fatal", "exception"},
			wantErr:  false,
		},
		{
			name:     "empty keywords uses defaults",
			keywords: []string{},
			wantErr:  false,
		},
		{
			name:     "single keyword",
			keywords: []string{"panic"},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ep, err := NewErrorPattern(tt.keywords)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewErrorPattern() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && ep == nil {
				t.Error("expected non-nil ErrorPattern")
			}
			if !tt.wantErr && len(ep.patterns) == 0 {
				t.Error("expected patterns to be populated")
			}
		})
	}
}

func TestErrorPattern_IsError(t *testing.T) {
	ep, _ := NewErrorPattern([]string{"error", "fatal", "exception", "panic"})

	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{
			name:    "contains error lowercase",
			content: "this is an error message",
			want:    true,
		},
		{
			name:    "contains ERROR uppercase",
			content: "THIS IS AN ERROR MESSAGE",
			want:    true,
		},
		{
			name:    "contains fatal",
			content: "fatal: connection lost",
			want:    true,
		},
		{
			name:    "contains exception",
			content: "NullPointerException occurred",
			want:    true,
		},
		{
			name:    "contains panic",
			content: "panic: runtime error",
			want:    true,
		},
		{
			name:    "no error keywords",
			content: "this is a normal log message",
			want:    false,
		},
		{
			name:    "partial match should not trigger",
			content: "correctly processed",
			want:    false,
		},
		{
			name:    "empty string",
			content: "",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ep.IsError(tt.content)
			if got != tt.want {
				t.Errorf("IsError(%q) = %v, want %v", tt.content, got, tt.want)
			}
		})
	}
}

func TestErrorPattern_DetermineLevel(t *testing.T) {
	ep, _ := NewErrorPattern([]string{"error", "fatal"})

	tests := []struct {
		name    string
		content string
		want    LogLevel
	}{
		{
			name:    "error content",
			content: "error occurred",
			want:    LogLevelError,
		},
		{
			name:    "fatal content",
			content: "fatal crash",
			want:    LogLevelError,
		},
		{
			name:    "info content",
			content: "normal log message",
			want:    LogLevelInfo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ep.DetermineLevel(tt.content)
			if got != tt.want {
				t.Errorf("DetermineLevel(%q) = %v, want %v", tt.content, got, tt.want)
			}
		})
	}
}

func TestDefaultThrottleConfig(t *testing.T) {
	config := DefaultThrottleConfig()

	if config.WindowDuration != 60*time.Second {
		t.Errorf("expected WindowDuration 60s, got %v", config.WindowDuration)
	}
	if config.MaxAlertsPerWindow != 1 {
		t.Errorf("expected MaxAlertsPerWindow 1, got %d", config.MaxAlertsPerWindow)
	}
}

func TestThrottler_ShouldAlert(t *testing.T) {
	config := ThrottleConfig{
		WindowDuration:     1 * time.Second,
		MaxAlertsPerWindow: 1,
	}
	throttler := NewThrottler(config)

	// First alert should be allowed
	if !throttler.ShouldAlert("target1") {
		t.Error("first alert should be allowed")
	}

	// Second alert within window should be throttled
	if throttler.ShouldAlert("target1") {
		t.Error("second alert within window should be throttled")
	}

	// Different target should be allowed
	if !throttler.ShouldAlert("target2") {
		t.Error("first alert for different target should be allowed")
	}

	// Wait for window to expire
	time.Sleep(1100 * time.Millisecond)

	// Alert should be allowed after window
	if !throttler.ShouldAlert("target1") {
		t.Error("alert should be allowed after window expires")
	}
}

func TestThrottler_MultipleAlertsPerWindow(t *testing.T) {
	config := ThrottleConfig{
		WindowDuration:     2 * time.Second,
		MaxAlertsPerWindow: 3,
	}
	throttler := NewThrottler(config)

	targetID := "test-target"

	// First 3 alerts should be allowed
	for i := 0; i < 3; i++ {
		if !throttler.ShouldAlert(targetID) {
			t.Errorf("alert %d should be allowed", i+1)
		}
	}

	// 4th alert should be throttled
	if throttler.ShouldAlert(targetID) {
		t.Error("4th alert should be throttled")
	}
}

func TestThrottler_Reset(t *testing.T) {
	config := DefaultThrottleConfig()
	throttler := NewThrottler(config)

	targetID := "target1"

	// Trigger throttling
	throttler.ShouldAlert(targetID)
	if throttler.ShouldAlert(targetID) {
		t.Error("should be throttled")
	}

	// Reset
	throttler.Reset(targetID)

	// Should be allowed again
	if !throttler.ShouldAlert(targetID) {
		t.Error("alert should be allowed after reset")
	}
}

func TestThrottler_ResetAll(t *testing.T) {
	config := DefaultThrottleConfig()
	throttler := NewThrottler(config)

	// Trigger throttling for multiple targets
	throttler.ShouldAlert("target1")
	throttler.ShouldAlert("target2")

	// Reset all
	throttler.ResetAll()

	// Both should be allowed again
	if !throttler.ShouldAlert("target1") {
		t.Error("target1 should be allowed after ResetAll")
	}
	if !throttler.ShouldAlert("target2") {
		t.Error("target2 should be allowed after ResetAll")
	}
}

func TestThrottler_GetStats(t *testing.T) {
	config := DefaultThrottleConfig()
	throttler := NewThrottler(config)

	targetID := "test-target"

	// Initially, target should not exist
	_, _, exists := throttler.GetStats(targetID)
	if exists {
		t.Error("target should not exist initially")
	}

	// Trigger an alert
	throttler.ShouldAlert(targetID)

	// Now it should exist
	lastAlert, count, exists := throttler.GetStats(targetID)
	if !exists {
		t.Error("target should exist after alert")
	}
	if count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}
	if time.Since(lastAlert) > time.Second {
		t.Error("lastAlert timestamp should be recent")
	}
}

func TestCreateSlackPayload(t *testing.T) {
	targetID := "test-id"
	targetName := "Test Target"
	content := "Error: something went wrong"
	color := "#FF0000"

	payload := CreateSlackPayload(targetID, targetName, content, color)

	if !strings.Contains(payload.Text, targetName) {
		t.Errorf("payload text should contain target name, got: %s", payload.Text)
	}

	if len(payload.Attachments) != 1 {
		t.Errorf("expected 1 attachment, got %d", len(payload.Attachments))
	}

	attachment := payload.Attachments[0]
	if attachment.Color != "FF0000" {
		t.Errorf("expected color 'FF0000', got '%s'", attachment.Color)
	}
	if attachment.Text != content {
		t.Errorf("expected text '%s', got '%s'", content, attachment.Text)
	}
	if !strings.Contains(attachment.Title, targetName) {
		t.Errorf("attachment title should contain target name")
	}
}

func TestCreateSlackPayload_ColorWithoutHash(t *testing.T) {
	payload := CreateSlackPayload("id", "name", "content", "FF0000")
	
	if payload.Attachments[0].Color != "FF0000" {
		t.Errorf("color without hash should be preserved, got '%s'", payload.Attachments[0].Color)
	}
}

func TestLogLevelConstants(t *testing.T) {
	if LogLevelInfo != "INFO" {
		t.Errorf("expected LogLevelInfo to be 'INFO', got '%s'", LogLevelInfo)
	}
	if LogLevelError != "ERROR" {
		t.Errorf("expected LogLevelError to be 'ERROR', got '%s'", LogLevelError)
	}
}

func TestThrottler_ThreadSafety(t *testing.T) {
	config := ThrottleConfig{
		WindowDuration:     100 * time.Millisecond,
		MaxAlertsPerWindow: 10,
	}
	throttler := NewThrottler(config)

	// Run concurrent operations
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			targetID := "concurrent-target"
			for j := 0; j < 100; j++ {
				throttler.ShouldAlert(targetID)
				throttler.GetStats(targetID)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// If we got here without panic or deadlock, thread safety is OK
}
