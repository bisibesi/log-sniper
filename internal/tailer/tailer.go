package tailer

import (
	"io"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/transform"
)

// LogLineType represents the type of log line
type LogLineType string

const (
	// LogTypeLog represents a normal log line
	LogTypeLog LogLineType = "LOG"
	// LogTypeStatus represents a system status message (connection status, errors, etc.)
	LogTypeStatus LogLineType = "STATUS"
)

// LogLine represents a single line from a log source
type LogLine struct {
	TargetID  string      `json:"targetId"`  // Unique identifier for the log source
	Timestamp time.Time   `json:"timestamp"` // Time when the line was captured
	Content   string      `json:"content"`   // Actual log content
	Type      LogLineType `json:"type"`      // Type of log line (LOG or STATUS)
}

// LogReader is the interface that all log readers must implement
type LogReader interface {
	// Start begins reading logs and sends them to the provided channel.
	// This method should be non-blocking and run in a goroutine.
	// It returns an error if the reader fails to start.
	Start(outChan chan<- LogLine) error

	// Stop gracefully stops the log reader and cleans up resources.
	// It should close any open connections and stop sending to the channel.
	Stop() error
}

// EncodingType represents the character encoding of a log stream
type EncodingType string

const (
	// EncodingUTF8 represents UTF-8 encoding
	EncodingUTF8 EncodingType = "utf8"
	// EncodingEUCKR represents EUC-KR (Korean) encoding
	EncodingEUCKR EncodingType = "euc-kr"
	// EncodingAuto represents automatic detection
	EncodingAuto EncodingType = "auto"
)

// DetectEncoding reads the first 512 bytes from a reader and detects if it's UTF-8 or EUC-KR.
// It returns the detected encoding type.
// Note: This function reads from the reader, so you may need to recreate the reader afterward.
func DetectEncoding(reader io.Reader) (EncodingType, error) {
	// Read first 512 bytes for analysis
	buf := make([]byte, 512)
	n, err := reader.Read(buf)
	if err != nil && err != io.EOF {
		return EncodingUTF8, err
	}

	// Check if valid UTF-8
	if utf8.Valid(buf[:n]) {
		return EncodingUTF8, nil
	}

	// If not valid UTF-8, assume EUC-KR (Korean encoding)
	return EncodingEUCKR, nil
}

// WrapEncodingReader wraps an io.Reader with the appropriate encoding decoder.
// If encoding is "auto", it will attempt to detect the encoding.
// If encoding is "euc-kr", it will wrap with EUC-KR decoder.
// Otherwise, it returns the original reader (assumes UTF-8).
func WrapEncodingReader(reader io.Reader, encoding EncodingType, sniffBuffer []byte) io.Reader {
	switch encoding {
	case EncodingEUCKR:
		// Wrap with EUC-KR decoder
		return transform.NewReader(reader, korean.EUCKR.NewDecoder())
	case EncodingUTF8:
		// UTF-8 - return as-is
		return reader
	case EncodingAuto:
		// Auto-detect based on sniff buffer
		if len(sniffBuffer) > 0 && !utf8.Valid(sniffBuffer) {
			// Not valid UTF-8, assume EUC-KR
			return transform.NewReader(reader, korean.EUCKR.NewDecoder())
		}
		// Valid UTF-8 or empty buffer - return as-is
		return reader
	default:
		// Unknown encoding - default to UTF-8 (no transformation)
		return reader
	}
}

// CreateStatusLine creates a system status log line (for connection events, errors, etc.)
func CreateStatusLine(targetID, content string) LogLine {
	return LogLine{
		TargetID:  targetID,
		Timestamp: time.Now(),
		Content:   content,
		Type:      LogTypeStatus,
	}
}

// CreateLogLine creates a normal log line
func CreateLogLine(targetID, content string) LogLine {
	return LogLine{
		TargetID:  targetID,
		Timestamp: time.Now(),
		Content:   content,
		Type:      LogTypeLog,
	}
}
