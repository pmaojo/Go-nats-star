// @kthulu:library:wapikit
package wapikit

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Message represents a simplified WhatsApp message
type Message struct {
	ID   string `json:"id"`
	To   string `json:"to"`
	Body string `json:"body"`
}

var (
	ErrTransient = errors.New("transient error")
	ErrPermanent = errors.New("permanent error")
)

// ParseJSON simulates parsing a webhook payload
func ParseJSON(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, fmt.Errorf("invalid json: %w", err)
	}
	return &msg, nil
}

// SendDirect simulates sending a message to WhatsApp API
// It simulates errors based on the message body content for testing purposes.
func SendDirect(msg Message) error {
	if strings.Contains(msg.Body, "transient") {
		return fmt.Errorf("simulated HTTP 429: %w", ErrTransient)
	}
	if strings.Contains(msg.Body, "permanent") {
		return fmt.Errorf("simulated HTTP 400: %w", ErrPermanent)
	}
	// Success
	return nil
}

// IsTransient returns true if the error is temporary (should retry)
func IsTransient(err error) bool {
	return errors.Is(err, ErrTransient)
}

// IsPermanent returns true if the error is fatal (should not retry)
func IsPermanent(err error) bool {
	return errors.Is(err, ErrPermanent)
}
