// @kthulu:worker:recovery
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/nats-io/nats.go/jetstream"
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

	// Create a consumer for retries with backoff simulation
	consumer, err := js.CreateOrUpdateConsumer(context.Background(), internalNats.StreamOutboundRetry, jetstream.ConsumerConfig{
		Durable:   "RecoveryWorker",
		AckPolicy: jetstream.AckExplicitPolicy,
		MaxDeliver: 5, // Give up after 5 tries
	})
	if err != nil {
		log.Fatalf("Error creating consumer: %v", err)
	}

	cons, err := consumer.Consume(func(msg jetstream.Msg) {
		meta, _ := msg.Metadata()
		attempt := meta.NumDelivered

		log.Printf("Processing retry for msg seq: %d, attempt: %d", meta.Sequence.Stream, attempt)

		// Exponential Backoff Simulation (Simple)
		backoff := time.Duration(1<<attempt) * time.Second
		if backoff > 30*time.Second {
			backoff = 30 * time.Second
		}

		var m wapikit.Message
		if err := json.Unmarshal(msg.Data(), &m); err != nil {
			log.Printf("Invalid JSON in retry: %v", err)
			msg.Term()
			return
		}

		err := wapikit.SendDirect(m)
		if err == nil {
			log.Printf("Retry success for msg ID: %s", m.ID)
			msg.Ack()
			return
		}

		if wapikit.IsPermanent(err) {
			log.Printf("Permanent error in retry for msg ID: %s: %v", m.ID, err)
			msg.Term()
			return
		}

		if wapikit.IsTransient(err) {
			log.Printf("Transient error in retry for msg ID: %s: %v. Nacking with delay.", m.ID, err)
			msg.NakWithDelay(backoff)
			return
		}
	})
	if err != nil {
		log.Fatalf("Error starting consume: %v", err)
	}
	defer cons.Stop()

	log.Println("Recovery Worker started")

	// Wait for signal
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig
}
