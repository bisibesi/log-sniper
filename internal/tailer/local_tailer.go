package tailer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/nxadm/tail"
)

// LocalTailer reads logs from a local file with support for file rotation
type LocalTailer struct {
	targetID string
	filePath string
	encoding EncodingType

	tail     *tail.Tail
	stopChan chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	running  bool
}

// NewLocalTailer creates a new local file tailer
func NewLocalTailer(targetID, filePath string, encoding EncodingType) *LocalTailer {
	return &LocalTailer{
		targetID: targetID,
		filePath: filePath,
		encoding: encoding,
		stopChan: make(chan struct{}),
	}
}

// Start begins tailing the local file and sends lines to the output channel
func (lt *LocalTailer) Start(outChan chan<- LogLine) error {
	lt.mu.Lock()
	if lt.running {
		lt.mu.Unlock()
		return fmt.Errorf("tailer already running")
	}
	lt.running = true
	lt.mu.Unlock()

	// Check if file exists
	if _, err := os.Stat(lt.filePath); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", lt.filePath)
	}

	// Perform encoding detection if set to auto
	encodingToUse := lt.encoding
	if lt.encoding == EncodingAuto {
		detected, err := lt.detectFileEncoding()
		if err != nil {
			// Log error but continue with UTF-8 as default
			outChan <- CreateStatusLine(lt.targetID, fmt.Sprintf("Encoding detection failed, using UTF-8: %v", err))
			encodingToUse = EncodingUTF8
		} else {
			encodingToUse = detected
			outChan <- CreateStatusLine(lt.targetID, fmt.Sprintf("Detected encoding: %s", encodingToUse))
		}
	}

	// Configure tail with follow mode and file rotation detection
	config := tail.Config{
		Follow:    true,                                          // Continue watching file for new lines
		ReOpen:    true,                                          // Reopen file if it's rotated
		MustExist: true,                                          // File must exist to start
		Poll:      false,                                         // Use inotify instead of polling
		Location:  &tail.SeekInfo{Offset: 0, Whence: io.SeekEnd}, // Start at end
	}

	t, err := tail.TailFile(lt.filePath, config)
	if err != nil {
		lt.mu.Lock()
		lt.running = false
		lt.mu.Unlock()
		return fmt.Errorf("failed to tail file: %w", err)
	}

	lt.tail = t

	// Send initial status
	outChan <- CreateStatusLine(lt.targetID, fmt.Sprintf("Started tailing: %s", lt.filePath))

	// Start reading in goroutine
	lt.wg.Add(1)
	go lt.readLines(outChan, encodingToUse)

	return nil
}

// Stop stops the tailer and cleans up resources
func (lt *LocalTailer) Stop() error {
	lt.mu.Lock()
	if !lt.running {
		lt.mu.Unlock()
		return nil
	}
	lt.running = false
	lt.mu.Unlock()

	// Signal stop
	close(lt.stopChan)

	// Stop the tail
	if lt.tail != nil {
		if err := lt.tail.Stop(); err != nil {
			return fmt.Errorf("failed to stop tail: %w", err)
		}
	}

	// Wait for goroutine to finish
	lt.wg.Wait()

	return nil
}

// readLines continuously reads lines from the tail and sends them to the output channel
func (lt *LocalTailer) readLines(outChan chan<- LogLine, encoding EncodingType) {
	defer lt.wg.Done()

	for {
		select {
		case <-lt.stopChan:
			return
		case line, ok := <-lt.tail.Lines:
			if !ok {
				// Channel closed
				return
			}

			if line.Err != nil {
				// Send error as status line
				outChan <- CreateStatusLine(lt.targetID, fmt.Sprintf("Error reading line: %v", line.Err))
				continue
			}

			// Process the line with encoding if needed
			content := line.Text
			if encoding == EncodingEUCKR {
				// Note: The tail library already gives us strings, so if we need EUC-KR conversion,
				// we'd need to handle it differently. For now, we'll send as-is.
				// In a production system, you might want to read raw bytes instead.
			}

			// Send log line
			outChan <- CreateLogLine(lt.targetID, content)
		}
	}
}

// detectFileEncoding reads the first 512 bytes to detect encoding
func (lt *LocalTailer) detectFileEncoding() (EncodingType, error) {
	file, err := os.Open(lt.filePath)
	if err != nil {
		return EncodingUTF8, fmt.Errorf("failed to open file for encoding detection: %w", err)
	}
	defer file.Close()

	// Read first 512 bytes
	buf := make([]byte, 512)
	_, err = file.Read(buf)
	if err != nil && err != io.EOF {
		return EncodingUTF8, fmt.Errorf("failed to read file: %w", err)
	}

	// Use DetectEncoding function with buffered reader over the buffer
	encoding, err := DetectEncoding(bufio.NewReader(file))
	if err != nil {
		return EncodingUTF8, fmt.Errorf("encoding detection failed: %w", err)
	}
	return encoding, nil
}
