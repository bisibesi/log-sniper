package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"github.com/user/log-sniper/internal/config"
	"github.com/user/log-sniper/internal/hub"
	"github.com/user/log-sniper/internal/parser"
	"github.com/user/log-sniper/internal/tailer"
)

//go:embed ui
var uiFS embed.FS

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now
	},
}

func main() {
	log.Println("🎯 Log Sniper - Starting up...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	log.Printf("✅ Configuration loaded: %d targets", len(cfg.Targets))

	// Initialize error pattern matcher
	errorKeywords := []string{"error", "fatal", "exception", "panic", "fail"}
	if len(cfg.ErrorKeywords) > 0 {
		errorKeywords = cfg.ErrorKeywords
	}
	errorPattern, err := parser.NewErrorPattern(errorKeywords)
	if err != nil {
		log.Fatalf("Failed to create error pattern: %v", err)
	}
	log.Printf("✅ Error pattern initialized with %d keywords", len(errorKeywords))

	// Initialize Slack notifier
	var slackNotifier *parser.SlackNotifier
	if cfg.Alert.Enabled && cfg.Alert.WebhookURL != "" {
		slackNotifier = parser.NewSlackNotifier(
			cfg.Alert.WebhookURL,
			cfg.Alert.Enabled,
			parser.DefaultThrottleConfig(),
		)
		log.Println("✅ Slack notifier enabled")
	} else {
		log.Println("⚠️  Slack notifier disabled")
	}

	// Initialize WebSocket hub
	wsHub := hub.NewHub()
	go wsHub.Run()
	log.Println("✅ WebSocket hub started")

	// Create central log channel
	logChannel := make(chan tailer.LogLine, 1000)

	// Start log processor
	var processorWg sync.WaitGroup
	processorWg.Add(1)
	go func() {
		defer processorWg.Done()
		processLogs(logChannel, wsHub, errorPattern, slackNotifier, cfg)
	}()
	log.Println("✅ Log processor started")

	// Start tailers for each target
	var tailers []tailer.LogReader
	for _, target := range cfg.Targets {
		var t tailer.LogReader

		// Convert encoding string to EncodingType
		encoding := stringToEncodingType(target.Encoding)

		if target.Type == "local" {
			t = tailer.NewLocalTailer(target.ID, target.Path, encoding)
		} else if target.Type == "ssh" {
			// Convert config.SSHConfig to tailer.SSHConfig
			sshCfg := tailer.SSHConfig{
				Host:     target.SSH.Host,
				User:     target.SSH.User,
				Password: target.SSH.Password,
				KeyPath:  target.SSH.KeyPath,
			}
			t = tailer.NewRemoteTailer(target.ID, target.Path, encoding, sshCfg)
		} else {
			log.Printf("❌ Unknown target type: %s", target.Type)
			continue
		}

		// Start tailer
		err = t.Start(logChannel)
		if err != nil {
			log.Printf("❌ Failed to start tailer for %s: %v", target.Name, err)
			continue
		}

		tailers = append(tailers, t)
		log.Printf("✅ Started %s tailer: %s (%s)", target.Type, target.Name, target.Path)
	}

	if len(tailers) == 0 {
		log.Fatal("❌ No tailers started - exiting")
	}

	// Setup HTTP server
	http.HandleFunc("/", serveUI)
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWebSocket(wsHub, w, r)
	})

	// Start HTTP server in goroutine
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("🚀 Starting HTTP server on %s", addr)
	log.Printf("📊 Dashboard: http://localhost%s", addr)

	go func() {
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("\n🛑 Shutting down...")

	// Stop all tailers
	for i, t := range tailers {
		log.Printf("Stopping tailer %d...", i+1)
		if err := t.Stop(); err != nil {
			log.Printf("Error stopping tailer: %v", err)
		}
	}

	// Close log channel
	close(logChannel)

	// Wait for processor to finish
	processorWg.Wait()

	log.Println("👋 Log Sniper stopped")
}

// processLogs processes incoming log lines and distributes them
func processLogs(
	logChan <-chan tailer.LogLine,
	wsHub *hub.Hub,
	errorPattern *parser.ErrorPattern,
	slackNotifier *parser.SlackNotifier,
	cfg *config.Config,
) {
	// Build target lookup map
	targetMap := make(map[string]*config.TargetConfig)
	for i := range cfg.Targets {
		targetMap[cfg.Targets[i].ID] = &cfg.Targets[i]
	}

	for logLine := range logChan {
		// Get target info
		target, exists := targetMap[logLine.TargetID]
		if !exists {
			log.Printf("⚠️  Unknown target ID: %s", logLine.TargetID)
			continue
		}

		// Determine log level
		level := parser.LogLevelInfo
		if logLine.Type == tailer.LogTypeLog {
			level = errorPattern.DetermineLevel(logLine.Content)
		}

		// Send Slack alert if error and enabled
		if level == parser.LogLevelError && slackNotifier != nil {
			sent, err := slackNotifier.SendAlert(
				logLine.TargetID,
				target.Name,
				logLine.Content,
				target.Color,
			)
			if err != nil {
				log.Printf("⚠️  Slack error: %v", err)
			} else if sent {
				log.Printf("📬 Slack alert sent for %s", target.Name)
			}
		}

		// Determine status
		status := ""
		if logLine.Type == tailer.LogTypeStatus {
			// Extract status from content (CONNECTED/DISCONNECTED)
			if len(logLine.Content) > 0 {
				if logLine.Content == "CONNECTED" {
					status = "CONNECTED"
				} else if len(logLine.Content) > 14 && logLine.Content[:14] == "DISCONNECTED: " {
					status = "DISCONNECTED"
				}
			}
		}

		// Create WebSocket message
		msg := hub.LogMessage{
			TargetID:   logLine.TargetID,
			TargetName: target.Name,
			Color:      target.Color,
			Content:    logLine.Content,
			Level:      string(level),
			Status:     status,
			Timestamp:  logLine.Timestamp,
			IsStatus:   logLine.Type == tailer.LogTypeStatus,
		}

		// Broadcast to WebSocket clients
		if err := wsHub.BroadcastLogMessage(msg); err != nil {
			log.Printf("⚠️  Broadcast error: %v", err)
		}
	}
}

// serveUI serves the embedded UI
func serveUI(w http.ResponseWriter, r *http.Request) {
	// Read embedded file
	data, err := uiFS.ReadFile("ui/index.html")
	if err != nil {
		http.Error(w, "UI not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

// handleWebSocket handles WebSocket connections
func handleWebSocket(wsHub *hub.Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// Create client ID
	clientID := fmt.Sprintf("%s-%d", r.RemoteAddr, time.Now().UnixNano())

	// Create client
	client := &hub.Client{
		ID:   clientID,
		Conn: conn,
		Send: make(chan []byte, 256),
	}

	// Register client
	wsHub.Register(client)

	// Start client pumps
	go client.WritePump()
	go client.ReadPump()

	log.Printf("📡 WebSocket client connected: %s", clientID)
}

// stringToEncodingType converts a string encoding to tailer.EncodingType
func stringToEncodingType(encoding string) tailer.EncodingType {
	switch strings.ToLower(encoding) {
	case "utf-8", "utf8":
		return tailer.EncodingUTF8
	case "euc-kr", "euc_kr", "euckr":
		return tailer.EncodingEUCKR
	default:
		return tailer.EncodingAuto
	}
}
