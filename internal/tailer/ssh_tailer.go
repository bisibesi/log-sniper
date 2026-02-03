package tailer

import (
	"bufio"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

// SSHConfig holds SSH connection parameters
type SSHConfig struct {
	Host     string
	User     string
	Password string
	KeyPath  string
}

// RemoteTailer reads logs from a remote server via SSH with auto-reconnection
type RemoteTailer struct {
	targetID string
	filePath string
	encoding EncodingType
	sshCfg   SSHConfig

	client   *ssh.Client
	stopChan chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	running  bool
}

const (
	// SSHReconnectDelay is the delay between reconnection attempts
	SSHReconnectDelay = 3 * time.Second
	// SSHDialTimeout is the timeout for SSH connection attempts
	SSHDialTimeout = 10 * time.Second
)

// NewRemoteTailer creates a new SSH-based remote tailer
func NewRemoteTailer(targetID, filePath string, encoding EncodingType, sshCfg SSHConfig) *RemoteTailer {
	return &RemoteTailer{
		targetID: targetID,
		filePath: filePath,
		encoding: encoding,
		sshCfg:   sshCfg,
		stopChan: make(chan struct{}),
	}
}

// Start begins tailing the remote file with auto-reconnection
func (rt *RemoteTailer) Start(outChan chan<- LogLine) error {
	rt.mu.Lock()
	if rt.running {
		rt.mu.Unlock()
		return fmt.Errorf("tailer already running")
	}
	rt.running = true
	rt.mu.Unlock()

	// Start the watchdog loop in a goroutine
	rt.wg.Add(1)
	go rt.watchdogLoop(outChan)

	return nil
}

// Stop stops the SSH tailer and closes connections
func (rt *RemoteTailer) Stop() error {
	rt.mu.Lock()
	if !rt.running {
		rt.mu.Unlock()
		return nil
	}
	rt.running = false
	rt.mu.Unlock()

	// Signal stop
	close(rt.stopChan)

	// Close SSH client if connected
	rt.mu.Lock()
	if rt.client != nil {
		rt.client.Close()
		rt.client = nil
	}
	rt.mu.Unlock()

	// Wait for goroutine to finish
	rt.wg.Wait()

	return nil
}

// watchdogLoop is the main reconnection loop that handles connection failures
func (rt *RemoteTailer) watchdogLoop(outChan chan<- LogLine) {
	defer rt.wg.Done()

	for {
		select {
		case <-rt.stopChan:
			return
		default:
			// Attempt to connect and tail
			err := rt.connectAndTail(outChan)

			// If we get here, connection was lost or failed
			rt.mu.Lock()
			shouldRetry := rt.running
			rt.mu.Unlock()

			if !shouldRetry {
				return
			}

			// Send disconnect status
			if err != nil {
				outChan <- CreateStatusLine(rt.targetID, fmt.Sprintf("DISCONNECTED: %v", err))
			} else {
				outChan <- CreateStatusLine(rt.targetID, "DISCONNECTED: Connection lost")
			}

			// Wait before retry
			select {
			case <-rt.stopChan:
				return
			case <-time.After(SSHReconnectDelay):
				outChan <- CreateStatusLine(rt.targetID, "Attempting to reconnect...")
			}
		}
	}
}

// connectAndTail establishes SSH connection and tails the remote file
func (rt *RemoteTailer) connectAndTail(outChan chan<- LogLine) error {
	// Create SSH client config
	config, err := rt.createSSHConfig()
	if err != nil {
		return fmt.Errorf("failed to create SSH config: %w", err)
	}

	// Connect to SSH server
	client, err := ssh.Dial("tcp", rt.sshCfg.Host, config)
	if err != nil {
		return fmt.Errorf("failed to connect to SSH server: %w", err)
	}

	rt.mu.Lock()
	rt.client = client
	rt.mu.Unlock()

	defer func() {
		rt.mu.Lock()
		if rt.client != nil {
			rt.client.Close()
			rt.client = nil
		}
		rt.mu.Unlock()
	}()

	// Send connected status
	outChan <- CreateStatusLine(rt.targetID, fmt.Sprintf("CONNECTED: %s", rt.sshCfg.Host))

	// Create session for tail command
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	// Get stdout pipe
	stdout, err := session.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	// Execute tail -F command (follow with retry on file rotation)
	cmd := fmt.Sprintf("tail -F %s 2>&1", rt.filePath)
	if err := session.Start(cmd); err != nil {
		return fmt.Errorf("failed to start tail command: %w", err)
	}

	// Detect encoding from first chunk
	encodingToUse := rt.encoding
	if rt.encoding == EncodingAuto {
		// Read first chunk for encoding detection
		buf := make([]byte, 512)
		n, _ := stdout.Read(buf)
		detected, _ := DetectEncoding(bufio.NewReader(strings.NewReader(string(buf[:n]))))
		encodingToUse = detected
		outChan <- CreateStatusLine(rt.targetID, fmt.Sprintf("Detected encoding: %s", encodingToUse))
	}

	// Wrap reader with encoding decoder if needed
	reader := WrapEncodingReader(stdout, encodingToUse, nil)
	scanner := bufio.NewScanner(reader)

	// Read lines until connection is lost or stopped
	for {
		select {
		case <-rt.stopChan:
			return nil
		default:
			if scanner.Scan() {
				line := scanner.Text()
				outChan <- CreateLogLine(rt.targetID, line)
			} else {
				// Check for errors
				if err := scanner.Err(); err != nil {
					return fmt.Errorf("scanner error: %w", err)
				}
				// EOF reached
				return nil
			}
		}
	}
}

// createSSHConfig creates an SSH client configuration
func (rt *RemoteTailer) createSSHConfig() (*ssh.ClientConfig, error) {
	config := &ssh.ClientConfig{
		User:            rt.sshCfg.User,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // TODO: Use proper host key verification in production
		Timeout:         SSHDialTimeout,
	}

	// Use password or key-based authentication
	if rt.sshCfg.Password != "" {
		config.Auth = []ssh.AuthMethod{
			ssh.Password(rt.sshCfg.Password),
		}
	} else if rt.sshCfg.KeyPath != "" {
		key, err := rt.loadPrivateKey(rt.sshCfg.KeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load private key: %w", err)
		}
		config.Auth = []ssh.AuthMethod{
			ssh.PublicKeys(key),
		}
	} else {
		return nil, fmt.Errorf("either password or key path must be provided")
	}

	return config, nil
}

// loadPrivateKey loads an SSH private key from file
func (rt *RemoteTailer) loadPrivateKey(keyPath string) (ssh.Signer, error) {
	// This is a placeholder - in production, you'd read the key file
	// and parse it with ssh.ParsePrivateKey()
	return nil, fmt.Errorf("private key loading not yet implemented")
}
