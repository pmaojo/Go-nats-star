// @kthulu:service:ingress
package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	internalNats "whatsapp-arch/internal/nats"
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

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusInternalServerError)
			return
		}

		// Verify signature
		secret := os.Getenv("APP_SECRET")
		if secret != "" {
			sig := r.Header.Get("X-Hub-Signature-256")
			if sig == "" {
				http.Error(w, "Missing signature", http.StatusUnauthorized)
				return
			}

			// Extract hash from "sha256=..."
			parts := strings.Split(sig, "=")
			if len(parts) != 2 || parts[0] != "sha256" {
				http.Error(w, "Invalid signature format", http.StatusUnauthorized)
				return
			}

			expectedMAC := hmac.New(sha256.New, []byte(secret))
			expectedMAC.Write(body)
			expectedSig := hex.EncodeToString(expectedMAC.Sum(nil))

			if !hmac.Equal([]byte(parts[1]), []byte(expectedSig)) {
				log.Printf("Signature mismatch. Got: %s, Expected: %s", parts[1], expectedSig)
				http.Error(w, "Invalid signature", http.StatusUnauthorized)
				return
			}
		}

		// Publish to NATS
		_, err = js.Publish(context.Background(), internalNats.SubjectInbound, body)
		if err != nil {
			log.Printf("Failed to publish: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Println("Ingress listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
