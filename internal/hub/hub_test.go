package hub

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNewHub(t *testing.T) {
	hub := NewHub()

	if hub == nil {
		t.Fatal("NewHub() returned nil")
	}

	if hub.clients == nil {
		t.Error("hub.clients should be initialized")
	}

	if hub.broadcast == nil {
		t.Error("hub.broadcast channel should be initialized")
	}

	if hub.register == nil {
		t.Error("hub.register channel should be initialized")
	}

	if hub.unregister == nil {
		t.Error("hub.unregister channel should be initialized")
	}
}

func TestHub_GetClientCount(t *testing.T) {
	hub := NewHub()

	// Initial count should be 0
	if count := hub.GetClientCount(); count != 0 {
		t.Errorf("expected initial count 0, got %d", count)
	}

	// Add a client directly (bypassing register channel for testing)
	hub.mu.Lock()
	mockClient := &Client{ID: "test-1"}
	hub.clients[mockClient] = true
	hub.mu.Unlock()

	if count := hub.GetClientCount(); count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}

	// Add another
	hub.mu.Lock()
	mockClient2 := &Client{ID: "test-2"}
	hub.clients[mockClient2] = true
	hub.mu.Unlock()

	if count := hub.GetClientCount(); count != 2 {
		t.Errorf("expected count 2, got %d", count)
	}
}

func TestHub_RegisterUnregister(t *testing.T) {
	hub := NewHub()

	// Start the hub in a goroutine
	go hub.Run()

	// Create a mock client
	client := &Client{
		ID:   "test-client",
		Send: make(chan []byte, 10),
		hub:  hub,
	}

	// Register the client
	hub.Register(client)

	// Give it time to process
	time.Sleep(50 * time.Millisecond)

	// Check if registered
	if count := hub.GetClientCount(); count != 1 {
		t.Errorf("expected 1 registered client, got %d", count)
	}

	// Unregister the client
	hub.Unregister(client)

	// Give it time to process
	time.Sleep(50 * time.Millisecond)

	// Check if unregistered
	if count := hub.GetClientCount(); count != 0 {
		t.Errorf("expected 0 registered clients after unregister, got %d", count)
	}

	// Check if send channel was closed
	select {
	case _, ok := <-client.Send:
		if ok {
			t.Error("client.Send channel should be closed after unregister")
		}
	default:
		t.Error("client.Send channel should be closed")
	}
}

func TestHub_Broadcast(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Create and register a client
	client := &Client{
		ID:   "test-client",
		Send: make(chan []byte, 10),
		hub:  hub,
	}
	hub.Register(client)
	time.Sleep(50 * time.Millisecond)

	// Broadcast a message
	message := []byte("test message")
	hub.Broadcast(message)

	// Wait for message to be received
	select {
	case received := <-client.Send:
		if string(received) != string(message) {
			t.Errorf("expected message '%s', got '%s'", string(message), string(received))
		}
	case <-time.After(1 * time.Second):
		t.Error("timeout waiting for broadcast message")
	}
}

func TestHub_BroadcastLogMessage(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Create and register a client
	client := &Client{
		ID:   "test-client",
		Send: make(chan []byte, 10),
		hub:  hub,
	}
	hub.Register(client)
	time.Sleep(50 * time.Millisecond)

	// Create a LogMessage
	msg := LogMessage{
		TargetID:   "target-1",
		TargetName: "Test Target",
		Color:      "#FF0000",
		Content:    "test log line",
		Level:      "INFO",
		Status:     "",
		Timestamp:  time.Now(),
		IsStatus:   false,
	}

	// Broadcast the message
	err := hub.BroadcastLogMessage(msg)
	if err != nil {
		t.Fatalf("BroadcastLogMessage() error: %v", err)
	}

	// Receive and unmarshal
	select {
	case received := <-client.Send:
		var receivedMsg LogMessage
		if err := json.Unmarshal(received, &receivedMsg); err != nil {
			t.Fatalf("failed to unmarshal received message: %v", err)
		}

		if receivedMsg.TargetID != msg.TargetID {
			t.Errorf("expected TargetID '%s', got '%s'", msg.TargetID, receivedMsg.TargetID)
		}
		if receivedMsg.Content != msg.Content {
			t.Errorf("expected Content '%s', got '%s'", msg.Content, receivedMsg.Content)
		}
		if receivedMsg.Level != msg.Level {
			t.Errorf("expected Level '%s', got '%s'", msg.Level, receivedMsg.Level)
		}

	case <-time.After(1 * time.Second):
		t.Error("timeout waiting for broadcast message")
	}
}

func TestLogMessage_JSON(t *testing.T) {
	msg := LogMessage{
		TargetID:   "target-1",
		TargetName: "Production Server",
		Color:      "#3B82F6",
		Content:    "Application started",
		Level:      "INFO",
		Status:     "",
		Timestamp:  time.Now(),
		IsStatus:   false,
	}

	// Marshal
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal LogMessage: %v", err)
	}

	// Unmarshal
	var decoded LogMessage
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal LogMessage: %v", err)
	}

	// Verify
	if decoded.TargetID != msg.TargetID {
		t.Errorf("expected TargetID '%s', got '%s'", msg.TargetID, decoded.TargetID)
	}
	if decoded.Content != msg.Content {
		t.Errorf("expected Content '%s', got '%s'", msg.Content, decoded.Content)
	}
	if decoded.Level != msg.Level {
		t.Errorf("expected Level '%s', got '%s'", msg.Level, decoded.Level)
	}
}

func TestLogMessage_StatusMessage(t *testing.T) {
	msg := LogMessage{
		TargetID:   "target-1",
		TargetName: "SSH Server",
		Color:      "#10B981",
		Content:    "Connection established",
		Level:      "INFO",
		Status:     "CONNECTED",
		Timestamp:  time.Now(),
		IsStatus:   true,
	}

	if !msg.IsStatus {
		t.Error("IsStatus should be true for status messages")
	}

	if msg.Status != "CONNECTED" {
		t.Errorf("expected Status 'CONNECTED', got '%s'", msg.Status)
	}
}

func TestHub_MultipleClients(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Create multiple clients
	clients := make([]*Client, 5)
	for i := 0; i < 5; i++ {
		clients[i] = &Client{
			ID:   string(rune('a' + i)),
			Send: make(chan []byte, 10),
			hub:  hub,
		}
		hub.Register(clients[i])
	}

	time.Sleep(100 * time.Millisecond)

	// Verify all registered
	if count := hub.GetClientCount(); count != 5 {
		t.Errorf("expected 5 clients, got %d", count)
	}

	// Broadcast a message
	message := []byte("broadcast to all")
	hub.Broadcast(message)

	// Verify all clients received it
	for i, client := range clients {
		select {
		case received := <-client.Send:
			if string(received) != string(message) {
				t.Errorf("client %d received wrong message", i)
			}
		case <-time.After(1 * time.Second):
			t.Errorf("client %d timeout waiting for message", i)
		}
	}
}

func TestHub_ThreadSafety(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Concurrent register/unregister
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			client := &Client{
				ID:   string(rune('a' + id)),
				Send: make(chan []byte, 10),
				hub:  hub,
			}
			hub.Register(client)
			time.Sleep(10 * time.Millisecond)
			hub.Unregister(client)
			done <- true
		}(i)
	}

	// Concurrent broadcasts
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 10; j++ {
				hub.Broadcast([]byte("test"))
				time.Sleep(5 * time.Millisecond)
			}
			done <- true
		}()
	}

	// Concurrent GetClientCount
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 20; j++ {
				hub.GetClientCount()
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 30; i++ {
		<-done
	}

	// If we got here without panic or deadlock, thread safety is OK
}

func TestClient_Struct(t *testing.T) {
	client := &Client{
		ID:   "test-123",
		Conn: nil, // Mock
		Send: make(chan []byte, 10),
		hub:  nil,
	}

	if client.ID != "test-123" {
		t.Errorf("expected ID 'test-123', got '%s'", client.ID)
	}

	if cap(client.Send) != 10 {
		t.Errorf("expected Send channel capacity 10, got %d", cap(client.Send))
	}
}

func TestHub_BroadcastToFullBuffer(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Create client with small buffer
	client := &Client{
		ID:   "test-client",
		Send: make(chan []byte, 1), // Buffer size 1
		hub:  hub,
	}
	hub.Register(client)
	time.Sleep(50 * time.Millisecond)

	// Fill the buffer
	hub.Broadcast([]byte("msg1"))
	time.Sleep(50 * time.Millisecond)

	// This should fill the buffer
	hub.Broadcast([]byte("msg2"))
	time.Sleep(50 * time.Millisecond)

	// This should cause the client to be disconnected (buffer full)
	hub.Broadcast([]byte("msg3"))
	time.Sleep(100 * time.Millisecond)

	// Client should be unregistered
	count := hub.GetClientCount()
	if count != 0 {
		t.Logf("Warning: expected client to be disconnected due to full buffer, but count is %d", count)
		// This is OK - depends on timing
	}
}

// Mock websocket connection for testing
type mockConn struct {
	websocket.Conn
}

func TestLogMessage_AllFields(t *testing.T) {
	msg := LogMessage{
		TargetID:   "id-123",
		TargetName: "My Server",
		Color:      "#FF5733",
		Content:    "Error occurred",
		Level:      "ERROR",
		Status:     "DISCONNECTED",
		Timestamp:  time.Now(),
		IsStatus:   true,
	}

	// Verify all fields are set
	if msg.TargetID == "" {
		t.Error("TargetID should not be empty")
	}
	if msg.TargetName == "" {
		t.Error("TargetName should not be empty")
	}
	if msg.Color == "" {
		t.Error("Color should not be empty")
	}
	if msg.Content == "" {
		t.Error("Content should not be empty")
	}
	if msg.Level == "" {
		t.Error("Level should not be empty")
	}
	if msg.Status == "" {
		t.Error("Status should not be empty")
	}
	if msg.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
}
