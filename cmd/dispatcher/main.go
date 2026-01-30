// @kthulu:service:dispatcher
package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	internalNats "whatsapp-arch/internal/nats"
	"whatsapp-arch/pkg/wapikit"
)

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

		// Fast Path: Try Direct Send
		err = wapikit.SendDirect(msg)
		if err == nil {
			log.Printf("Fast path success for msg ID: %s", msg.ID)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Sent"))
			return
		}

		// Handle Errors
		if wapikit.IsPermanent(err) {
			log.Printf("Permanent error for msg ID: %s: %v", msg.ID, err)
			http.Error(w, "Permanent Error", http.StatusBadRequest)
			return
		}

		if wapikit.IsTransient(err) {
			log.Printf("Transient error for msg ID: %s: %v. Queuing for retry.", msg.ID, err)

			// Publish to Retry Queue
			_, pubErr := js.Publish(context.Background(), internalNats.SubjectOutboundRetry, body)
			if pubErr != nil {
				log.Printf("CRITICAL: Failed to publish to retry queue: %v", pubErr)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte("Queued for retry"))
			return
		}

		http.Error(w, "Unknown Error", http.StatusInternalServerError)
	})

	log.Println("Dispatcher listening on :8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}
