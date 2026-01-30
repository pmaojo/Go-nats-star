package tests

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	internalNats "whatsapp-arch/internal/nats"
	"whatsapp-arch/pkg/wapikit"
)

func TestIntegration(t *testing.T) {
	// Find nats-server
	path, err := exec.LookPath("nats-server")
	if err != nil {
		// Try generic go bin location
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, "go", "bin", "nats-server")
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("nats-server not found")
		}
	}

	// Start NATS Server
	cmd := exec.Command(path, "-js", "-p", "4223")
	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start nats-server: %v", err)
	}
	defer func() {
		cmd.Process.Kill()
		cmd.Wait()
	}()

	// Wait for NATS to be ready
	time.Sleep(2 * time.Second)

	url := "nats://localhost:4223"
	nc, js, err := internalNats.Connect(url)
	if err != nil {
		t.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	if err := internalNats.EnsureStreams(js); err != nil {
		t.Fatalf("Failed to ensure streams: %v", err)
	}

	ctx := context.Background()

	t.Run("Inbound Flow", func(t *testing.T) {
		msg := wapikit.Message{ID: "1", To: "123", Body: "Hello"}
		data, _ := json.Marshal(msg)

		// Publish to Inbound
		_, err := js.Publish(ctx, internalNats.SubjectInbound, data)
		if err != nil {
			t.Fatalf("Failed to publish inbound: %v", err)
		}

		// Verify it's in the stream
		// Create a consumer to fetch it
		cons, err := js.CreateOrUpdateConsumer(ctx, internalNats.StreamInbound, jetstream.ConsumerConfig{
			Durable: "TestInbound",
		})
		if err != nil {
			t.Fatalf("Failed to create consumer: %v", err)
		}

		batch, err := cons.Fetch(1)
		if err != nil {
			t.Fatalf("Failed to fetch message: %v", err)
		}

		var received wapikit.Message
		count := 0
		for m := range batch.Messages() {
			count++
			json.Unmarshal(m.Data(), &received)
			m.Ack()
		}

		if count != 1 {
			t.Errorf("Expected 1 message, got %d", count)
		}

		if received.ID != "1" {
			t.Errorf("Expected ID 1, got %s", received.ID)
		}
	})

	t.Run("Outbound Retry Flow", func(t *testing.T) {
		// Simulate Dispatcher finding a transient error
		msg := wapikit.Message{ID: "2", To: "456", Body: "transient error please"}
		err := wapikit.SendDirect(msg)
		if !wapikit.IsTransient(err) {
			t.Fatalf("Expected transient error, got %v", err)
		}

		// Publish to Retry Stream
		data, _ := json.Marshal(msg)
		_, err = js.Publish(ctx, internalNats.SubjectOutboundRetry, data)
		if err != nil {
			t.Fatalf("Failed to publish retry: %v", err)
		}

		// Consume and verify
		cons, err := js.CreateOrUpdateConsumer(ctx, internalNats.StreamOutboundRetry, jetstream.ConsumerConfig{
			Durable: "TestRetry",
		})
		if err != nil {
			t.Fatalf("Failed to create consumer: %v", err)
		}

		batch, err := cons.Fetch(1)
		if err != nil {
			t.Fatalf("Failed to fetch retry message: %v", err)
		}

		var received wapikit.Message
		count := 0
		for m := range batch.Messages() {
			count++
			json.Unmarshal(m.Data(), &received)
			m.Ack()
		}

		if count != 1 {
			t.Errorf("Expected 1 message, got %d", count)
		}

		if received.ID != "2" {
			t.Errorf("Expected ID 2, got %s", received.ID)
		}
	})
}
