package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// SlackNotifier handles sending alerts to Slack with throttling
type SlackNotifier struct {
	webhookURL string
	throttler  *Throttler
	client     *http.Client
	enabled    bool
}

// NewSlackNotifier creates a new Slack notifier with throttling
func NewSlackNotifier(webhookURL string, enabled bool, throttleConfig ThrottleConfig) *SlackNotifier {
	return &SlackNotifier{
		webhookURL: webhookURL,
		throttler:  NewThrottler(throttleConfig),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		enabled: enabled,
	}
}

// SendAlert sends an error alert to Slack if not throttled
// Returns true if the alert was sent, false if throttled or disabled
func (sn *SlackNotifier) SendAlert(targetID, targetName, content, color string) (bool, error) {
	if !sn.enabled {
		return false, nil
	}

	// Check throttling
	if !sn.throttler.ShouldAlert(targetID) {
		return false, nil // Throttled - not an error, just skipped
	}

	// Create payload
	payload := CreateSlackPayload(targetID, targetName, content, color)

	// Marshal to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return false, fmt.Errorf("failed to marshal Slack payload: %w", err)
	}

	// Send HTTP POST request
	resp, err := sn.client.Post(sn.webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, fmt.Errorf("failed to send Slack webhook: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("Slack webhook returned status %d: %s", resp.StatusCode, string(body))
	}

	return true, nil
}

// GetThrottleStats returns throttling statistics for a target
func (sn *SlackNotifier) GetThrottleStats(targetID string) (lastAlert time.Time, count int, exists bool) {
	return sn.throttler.GetStats(targetID)
}

// ResetThrottle clears throttling state for a target
func (sn *SlackNotifier) ResetThrottle(targetID string) {
	sn.throttler.Reset(targetID)
}

// ResetAllThrottles clears all throttling state
func (sn *SlackNotifier) ResetAllThrottles() {
	sn.throttler.ResetAll()
}
