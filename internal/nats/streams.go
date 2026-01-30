// @kthulu:infrastructure:nats-streams
package nats

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

const (
	StreamInbound        = "whatsapp_inbound"
	SubjectInbound       = "whatsapp.inbound"
	StreamOutboundRetry  = "whatsapp_outbound_retry"
	SubjectOutboundRetry = "whatsapp.outbound.retry"
	StreamOutboundSent   = "whatsapp_outbound_sent"
	SubjectOutboundSent  = "whatsapp.outbound.sent"
)

func EnsureStreams(js jetstream.JetStream) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Inbound Stream: File Store
	_, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     StreamInbound,
		Subjects: []string{SubjectInbound},
		Storage:  jetstream.FileStorage,
	})
	if err != nil {
		return fmt.Errorf("failed to create inbound stream: %w", err)
	}
	log.Printf("Stream %s ensured", StreamInbound)

	// Outbound Retry Stream: File Store, Limits
	// This serves as the "Queue" for overflow/retries.
	_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     StreamOutboundRetry,
		Subjects: []string{SubjectOutboundRetry},
		Storage:  jetstream.FileStorage,
		Retention: jetstream.WorkQueuePolicy,
		MaxMsgs:  100000, // Increased limit for production safety
	})
	if err != nil {
		return fmt.Errorf("failed to create outbound retry stream: %w", err)
	}
	log.Printf("Stream %s ensured", StreamOutboundRetry)

	// Outbound Sent Stream: File Store (Log of Success)
	// This stores the record of successfully sent messages (Fast Path).
	_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     StreamOutboundSent,
		Subjects: []string{SubjectOutboundSent},
		Storage:  jetstream.FileStorage,
		// We might want retention policy here eventually (e.g., limits),
		// but for now keeping it persistent.
	})
	if err != nil {
		return fmt.Errorf("failed to create outbound sent stream: %w", err)
	}
	log.Printf("Stream %s ensured", StreamOutboundSent)

	return nil
}
