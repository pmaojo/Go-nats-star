// @kthulu:service:dispatcher
package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"

	internalNats "whatsapp-arch/internal/nats"
	"whatsapp-arch/pkg/wapikit"
)

// Global state for Queue Health
var queueIsEmpty atomic.Bool

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	nc, js, err := internalNats.Connect(natsURL)
	if err != nil {
		log.Fatalf("Error connecting to NATS: %v", err)
	}
	defer nc.Close()

	if err := internalNats.EnsureStreams(js); err != nil {
		log.Fatalf("Error ensuring streams: %v", err)
	}

	// 1. Initialize Rate Limiter (80 req/s)
	// Burst of 80 allows for immediate processing of a second's worth of traffic.
	limiter := rate.NewLimiter(rate.Limit(80), 80)

	// 2. Start Background Queue Monitor
	// Checks if the "retry" queue has pending messages.
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			stream, err := js.Stream(ctx, internalNats.StreamOutboundRetry)
			cancel()

			if err != nil {
				log.Printf("Monitor Warning: Failed to get stream handle: %v", err)
				// Fail safe: If we can't check, assume queue is NOT empty to prevent overflow
				queueIsEmpty.Store(false)
				continue
			}

			// We need to call Info() to get the state
			ctxInfo, cancelInfo := context.WithTimeout(context.Background(), 2*time.Second)
			info, err := stream.Info(ctxInfo)
			cancelInfo()

			if err != nil {
				log.Printf("Monitor Warning: Failed to get stream info: %v", err)
				queueIsEmpty.Store(false)
				continue
			}

			if info.State.Msgs == 0 {
				queueIsEmpty.Store(true)
			} else {
				queueIsEmpty.Store(false)
			}
		}
	}()

	http.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusInternalServerError)
			return
		}

		var msg wapikit.Message
		if err := json.Unmarshal(body, &msg); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// --- DECISION LOGIC ---

		// Condition 1: Queue Must be Empty ("Green State")
		isGreen := queueIsEmpty.Load()

		// Condition 2: Rate Limit must be satisfied (Allow returns true if token available)
		isUnderLimit := limiter.Allow()

		useFastPath := isGreen && isUnderLimit

		if useFastPath {
			// --- FAST PATH ---
			err = wapikit.SendDirect(msg)
			if err == nil {
				// Success!
				// Requirement: Persist log to NATS ("Zero Loss" record)
				// We publish to the "Sent" stream.
				_, pubErr := js.Publish(context.Background(), internalNats.SubjectOutboundSent, body)
				if pubErr != nil {
					log.Printf("CRITICAL: Message %s sent but failed to persist log: %v", msg.ID, pubErr)
					http.Error(w, "Internal Server Error (Log Persistence Failed)", http.StatusInternalServerError)
					return
				}

				log.Printf("Fast path success & logged for msg ID: %s", msg.ID)
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("Sent"))
				return
			}
			log.Printf("Fast path failed for msg ID: %s: %v. Falling back to queue.", msg.ID, err)
		}

		// --- QUEUE PATH ---
		_, pubErr := js.Publish(context.Background(), internalNats.SubjectOutboundRetry, body)
		if pubErr != nil {
			log.Printf("CRITICAL: Failed to publish to retry queue: %v", pubErr)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		if useFastPath {
			w.Write([]byte("Queued for retry (Fast Path failed)"))
		} else {
			w.Write([]byte("Queued (Rate Limited or Backlog)"))
		}
	})

	log.Println("Dispatcher listening on :8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}
