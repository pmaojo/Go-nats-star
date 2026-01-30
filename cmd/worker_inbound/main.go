// @kthulu:worker:inbound
package main

import (
	"context"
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

	// Create a consumer
	consumer, err := js.CreateOrUpdateConsumer(context.Background(), internalNats.StreamInbound, jetstream.ConsumerConfig{
		Durable:   "InboundWorker",
		AckPolicy: jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Fatalf("Error creating consumer: %v", err)
	}

	cons, err := consumer.Consume(func(msg jetstream.Msg) {
		log.Printf("Received inbound message: %s", string(msg.Data()))

		parsed, err := wapikit.ParseJSON(msg.Data())
		if err != nil {
			log.Printf("Error parsing JSON: %v. Terminating message.", err)
			msg.Term() // Don't retry invalid JSON
			return
		}

		log.Printf("Processed message ID: %s, To: %s", parsed.ID, parsed.To)

		// Simulate business logic processing
		time.Sleep(50 * time.Millisecond)

		if err := msg.Ack(); err != nil {
			log.Printf("Error sending Ack: %v", err)
		}
	})
	if err != nil {
		log.Fatalf("Error starting consume: %v", err)
	}
	defer cons.Stop()

	log.Println("Inbound Worker started")

	// Wait for signal
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig
}
