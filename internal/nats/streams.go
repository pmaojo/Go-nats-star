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
	StreamInbound       = "whatsapp_inbound"
	SubjectInbound      = "whatsapp.inbound"
	StreamOutboundRetry = "whatsapp_outbound_retry"
	SubjectOutboundRetry = "whatsapp.outbound.retry"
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
	_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     StreamOutboundRetry,
		Subjects: []string{SubjectOutboundRetry},
		Storage:  jetstream.FileStorage,
		MaxMsgs:  10000,
	})
	if err != nil {
		return fmt.Errorf("failed to create outbound retry stream: %w", err)
	}
	log.Printf("Stream %s ensured", StreamOutboundRetry)

	return nil
}
