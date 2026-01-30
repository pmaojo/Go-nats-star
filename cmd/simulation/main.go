package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	internalNats "whatsapp-arch/internal/nats"
	"whatsapp-arch/pkg/wapikit"
)

// Statistics
var (
	requestsSent   atomic.Int64
	responses200   atomic.Int64 // Fast Path
	responsesOther atomic.Int64 // Queued or Error
	errors         atomic.Int64
	httpClient     *http.Client

	// Flags
	dispatcherURL string
	natsURL       string
	mode          string
	rps           int
	duration      time.Duration
)

func main() {
	flag.StringVar(&dispatcherURL, "url", "http://localhost:8081/send", "Dispatcher URL")
	flag.StringVar(&natsURL, "nats", "nats://localhost:4222", "NATS URL")
	flag.StringVar(&mode, "mode", "scenario", "Mode: 'scenario' (default phases) or 'stress' (constant load)")
	flag.IntVar(&rps, "rps", 1000, "Requests Per Second (for stress mode)")
	flag.DurationVar(&duration, "duration", 10*time.Second, "Duration (for stress mode)")
	flag.Parse()

	// Calculate MaxIdleConns based on RPS or default
	maxConns := 100
	if mode == "stress" && rps > 50 {
		maxConns = rps * 2
	} else if mode == "scenario" {
		maxConns = 2000 // Enough for the 1000 RPS peak
	}

	// Initialize HTTP Client with timeout and connection pooling settings
	httpClient = &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        maxConns,
			MaxIdleConnsPerHost: maxConns,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	// 0. Connect to NATS to monitor queues
	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatalf("Failed to init JetStream: %v", err)
	}

	// 1. Start Monitor
	go monitor(js)

	if mode == "stress" {
		log.Printf("=== Starting STRESS Mode (Target: %d RPS, Duration: %s) ===", rps, duration)
		runPhase("Stress Test", rps, duration)
	} else {
		// 2. Simulation Phases
		log.Println("=== Starting Hard Concurrency & Peaks Simulation (Scenario Mode) ===")

		// Phase 1: Warmup (50 req/s for 2s)
		runPhase("Warmup", 50, 2*time.Second)

		// Phase 2: Peak 1 (400 req/s for 5s) - Should overflow 80 req/s limit
		runPhase("PEAK 1 (Hard)", 400, 5*time.Second)

		// Phase 3: Cooldown (10 req/s for 5s) - Allow drain
		runPhase("Cooldown", 10, 5*time.Second)

		// Phase 4: Peak 2 (1000 req/s for 5s) - Extreme
		runPhase("PEAK 2 (Extreme)", 1000, 5*time.Second)
	}

	// Final Drain (wait until queue empty)
	log.Println("Waiting for queue to drain...")
	waitUntilDrain(js)

	log.Println("=== Simulation Complete ===")
}

func runPhase(name string, rps int, duration time.Duration) {
	log.Printf(">>> Starting Phase: %s (Target: %d RPS, Duration: %s)", name, rps, duration)

	// Calculate tick duration and batch size
	// We want to avoid tickers firing too fast (e.g. < 1ms).
	// Let's target a tick every 10ms (100 ticks per second).

	ticksPerSecond := 100
	batchSize := 1

	if rps > ticksPerSecond {
		batchSize = rps / ticksPerSecond
		if batchSize < 1 {
			batchSize = 1
		}
	} else {
		ticksPerSecond = rps
	}

	tickDuration := time.Second / time.Duration(ticksPerSecond)

	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	timeout := time.After(duration)
	var wg sync.WaitGroup

	for {
		select {
		case <-timeout:
			wg.Wait()
			log.Printf("<<< Finished Phase: %s", name)
			return
		case <-ticker.C:
			for i := 0; i < batchSize; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					sendRequest()
				}()
			}
		}
	}
}

func sendRequest() {
	msg := wapikit.Message{
		ID:   fmt.Sprintf("sim-%d", rand.Int63()),
		Body: "load-test",
		To:   "12345",
	}
	payload, _ := json.Marshal(msg)

	requestsSent.Add(1)
	resp, err := httpClient.Post(dispatcherURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		errors.Add(1)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	sBody := string(body)

	if sBody == "Sent" {
		responses200.Add(1)
	} else {
		responsesOther.Add(1)
	}
}

func monitor(js jetstream.JetStream) {
	ctx := context.Background()
	ticker := time.NewTicker(1 * time.Second)
	for range ticker.C {
		sRetry, _ := js.Stream(ctx, internalNats.StreamOutboundRetry)
		var queued uint64 = 0
		if sRetry != nil {
			info, _ := sRetry.Info(ctx)
			if info != nil {
				queued = info.State.Msgs
			}
		}

		log.Printf("[MONITOR] Total Sent: %d | FastPath (Success): %d | Queued/Retry: %d | Errors: %d | NATS Queue Depth: %d",
			requestsSent.Load(), responses200.Load(), responsesOther.Load(), errors.Load(), queued)
	}
}

func waitUntilDrain(js jetstream.JetStream) {
	ctx := context.Background()
	for {
		time.Sleep(1 * time.Second)
		sRetry, _ := js.Stream(ctx, internalNats.StreamOutboundRetry)
		if sRetry == nil {
			continue
		}
		info, _ := sRetry.Info(ctx)
		// We consider it drained if messages are 0.
		if info.State.Msgs == 0 {
			return
		}
	}
}
