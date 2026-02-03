package parser

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// LogLevel represents the severity level of a log line
type LogLevel string

const (
	// LogLevelInfo represents normal log messages
	LogLevelInfo LogLevel = "INFO"
	// LogLevelError represents error log messages
	LogLevelError LogLevel = "ERROR"
)

// ErrorPattern holds compiled regex patterns for error detection
type ErrorPattern struct {
	patterns []*regexp.Regexp
}

// NewErrorPattern creates a new error pattern matcher from keywords
func NewErrorPattern(keywords []string) (*ErrorPattern, error) {
	if len(keywords) == 0 {
		// Default error keywords if none provided
		keywords = []string{"error", "fatal", "exception", "panic", "fail"}
	}

	patterns := make([]*regexp.Regexp, 0, len(keywords))
	for _, keyword := range keywords {
		// Case-insensitive regex matching
		pattern, err := regexp.Compile(`(?i)\b` + regexp.QuoteMeta(keyword) + `\b`)
		if err != nil {
			return nil, fmt.Errorf("failed to compile pattern for '%s': %w", keyword, err)
		}
		patterns = append(patterns, pattern)
	}

	return &ErrorPattern{patterns: patterns}, nil
}

// IsError checks if the content matches any error pattern
func (ep *ErrorPattern) IsError(content string) bool {
	for _, pattern := range ep.patterns {
		if pattern.MatchString(content) {
			return true
		}
	}
	return false
}

// DetermineLevel analyzes content and returns the appropriate log level
func (ep *ErrorPattern) DetermineLevel(content string) LogLevel {
	if ep.IsError(content) {
		return LogLevelError
	}
	return LogLevelInfo
}

// ThrottleConfig holds throttling configuration
type ThrottleConfig struct {
	// WindowDuration is the time window for throttling (e.g., 60 seconds)
	WindowDuration time.Duration
	// MaxAlertsPerWindow is the maximum number of alerts allowed per window per target
	MaxAlertsPerWindow int
}

// DefaultThrottleConfig returns the default throttling configuration
func DefaultThrottleConfig() ThrottleConfig {
	return ThrottleConfig{
		WindowDuration:     60 * time.Second,
		MaxAlertsPerWindow: 1,
	}
}

// Throttler manages alert throttling per target
type Throttler struct {
	config        ThrottleConfig
	lastAlertTime map[string]time.Time // targetID -> last alert timestamp
	alertCount    map[string]int       // targetID -> count in current window
	mu            sync.RWMutex
}

// NewThrottler creates a new throttler with the given configuration
func NewThrottler(config ThrottleConfig) *Throttler {
	return &Throttler{
		config:        config,
		lastAlertTime: make(map[string]time.Time),
		alertCount:    make(map[string]int),
	}
}

// ShouldAlert determines if an alert should be sent for the given target
// Returns true if the alert should be sent, false if it should be throttled
func (t *Throttler) ShouldAlert(targetID string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	lastAlert, exists := t.lastAlertTime[targetID]

	if !exists {
		// First alert for this target
		t.lastAlertTime[targetID] = now
		t.alertCount[targetID] = 1
		return true
	}

	// Check if we're in a new time window
	timeSinceLastAlert := now.Sub(lastAlert)
	if timeSinceLastAlert >= t.config.WindowDuration {
		// New window - reset count
		t.lastAlertTime[targetID] = now
		t.alertCount[targetID] = 1
		return true
	}

	// Within same window - check if we've exceeded limit
	count := t.alertCount[targetID]
	if count >= t.config.MaxAlertsPerWindow {
		// Throttled - too many alerts in this window
		return false
	}

	// Still within limits
	t.alertCount[targetID] = count + 1
	t.lastAlertTime[targetID] = now
	return true
}

// Reset clears the throttling state for a specific target
func (t *Throttler) Reset(targetID string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.lastAlertTime, targetID)
	delete(t.alertCount, targetID)
}

// ResetAll clears all throttling state
func (t *Throttler) ResetAll() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.lastAlertTime = make(map[string]time.Time)
	t.alertCount = make(map[string]int)
}

// GetStats returns throttling statistics for a target
func (t *Throttler) GetStats(targetID string) (lastAlert time.Time, count int, exists bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	lastAlert, exists = t.lastAlertTime[targetID]
	if exists {
		count = t.alertCount[targetID]
	}
	return
}

// SlackPayload represents a Slack webhook message
type SlackPayload struct {
	Text        string            `json:"text"`
	Attachments []SlackAttachment `json:"attachments,omitempty"`
}

// SlackAttachment represents a Slack message attachment
type SlackAttachment struct {
	Color  string `json:"color"`
	Title  string `json:"title"`
	Text   string `json:"text"`
	Footer string `json:"footer,omitempty"`
	Ts     int64  `json:"ts,omitempty"`
}

// CreateSlackPayload creates a formatted Slack payload for an error
func CreateSlackPayload(targetID, targetName, content, color string) SlackPayload {
	// Convert hex color to Slack color (remove # if present)
	slackColor := strings.TrimPrefix(color, "#")

	return SlackPayload{
		Text: fmt.Sprintf("🚨 Error detected in *%s*", targetName),
		Attachments: []SlackAttachment{
			{
				Color:  slackColor,
				Title:  fmt.Sprintf("Target: %s (%s)", targetName, targetID),
				Text:   content,
				Footer: "Log Sniper Alert",
				Ts:     time.Now().Unix(),
			},
		},
	}
}
