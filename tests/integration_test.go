// @kthulu:test:integration
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	internalNats "whatsapp-arch/internal/nats"
	"whatsapp-arch/pkg/wapikit"
)

const (
	DispatcherURL = "http://localhost:8081/send"
	NatsURL       = "nats://localhost:4222"
)

func TestDispatcher_ZeroLoss_HybridFlow(t *testing.T) {
	// 1. Setup NATS connection
	nc, err := nats.Connect(NatsURL)
	if err != nil {
		t.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatalf("Failed to init JetStream: %v", err)
	}

	// Purge streams to start fresh
	ctx := context.Background()
	_ = js.DeleteStream(ctx, internalNats.StreamOutboundRetry)
	_ = js.DeleteStream(ctx, internalNats.StreamOutboundSent)

	// Re-ensure streams (Dispatcher does this on startup, but we need them clean now)
	if err := internalNats.EnsureStreams(js); err != nil {
		t.Fatalf("Failed to ensure streams: %v", err)
	}

	// Helper to send request
	sendMsg := func(id, body string) int {
		msg := wapikit.Message{ID: id, Body: body, To: "123"}
		payload, _ := json.Marshal(msg)
		resp, err := http.Post(DispatcherURL, "application/json", bytes.NewBuffer(payload))
		if err != nil {
			// If dispatcher is overwhelmed, it might drop connection, but we just want to know it happened
			return 0
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	t.Log("Waiting for Dispatcher to initialize and detect Green State...")
	time.Sleep(2 * time.Second)

	t.Log("Starting Test Phase 1: Fast Path Success")

	code := sendMsg("msg-fast-1", "hello world")
	if code != 200 {
		t.Errorf("Expected 200 OK, got %d", code)
	}

	time.Sleep(100 * time.Millisecond)
	sSent, _ := js.Stream(ctx, internalNats.StreamOutboundSent)
	infoSent, _ := sSent.Info(ctx)
	if infoSent.State.Msgs != 1 {
		t.Errorf("Expected 1 message in 'sent' stream, got %d", infoSent.State.Msgs)
	}

	t.Log("Starting Test Phase 2: Massive Rate Limit Overflow")

	// Phase 2: Burst (Rate > 80)
	// We send 1000 messages to ensure we exceed 80/sec easily.

	var wg sync.WaitGroup
	burstCount := 1000
	wg.Add(burstCount)

	for i := 0; i < burstCount; i++ {
		go func(idx int) {
			defer wg.Done()
			sendMsg(fmt.Sprintf("burst-%d", idx), "burst")
		}(i)
	}

	wg.Wait()
	// Give it a moment to finish processing everything
	time.Sleep(2 * time.Second)

	// Refresh Info
	infoSent, _ = sSent.Info(ctx)

	sRetry, _ := js.Stream(ctx, internalNats.StreamOutboundRetry)
	infoRetry, _ := sRetry.Info(ctx)

	t.Logf("Sent Stream Count: %d (Fast Path Successes)", infoSent.State.Msgs)
	t.Logf("Retry Stream Count: %d (Queued Overflow)", infoRetry.State.Msgs)

	if infoRetry.State.Msgs == 0 {
		t.Error("Expected some messages to be queued due to rate limit, got 0")
	}

	t.Log("Starting Test Phase 3: Queue Not Empty (Red State)")

	// Phase 3: Queue Not Empty
	// We MUST have messages in 'retry' stream now.
	// The Dispatcher monitor runs every 500ms. Wait for it to detect "Red State".
	time.Sleep(1 * time.Second)

	prevRetryCount := infoRetry.State.Msgs
	sendMsg("msg-red-state", "hello red")

	// Verify 'retry' count increased by 1
	infoRetryAfter, _ := sRetry.Info(ctx)

	if infoRetryAfter.State.Msgs != prevRetryCount + 1 {
		t.Errorf("Expected retry stream to increase by 1 (Red State), but it didn't. Before: %d, After: %d", prevRetryCount, infoRetryAfter.State.Msgs)
	}
}
