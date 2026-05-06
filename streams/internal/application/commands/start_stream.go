package commands

import (
	"context"
	"fmt"
	"time"
	
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

// StartStream command for starting a stream (generic, not just live)
type StartStream struct {
	StreamID  string
	UserID    string
	StartedAt time.Time
}

type StartStreamHandler struct {
	streams   domain.StreamRepository
	catalog   domain.StreamCatalogRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewStartStreamHandler(
	streams domain.StreamRepository,
	catalog domain.StreamCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) StartStreamHandler {
	return StartStreamHandler{
		streams:   streams,
		catalog:   catalog,
		publisher: publisher,
	}
}

func (h StartStreamHandler) StartStream(ctx context.Context, cmd StartStream) error {
	fmt.Printf("[STREAMS-APP] StartStream command - StreamID: %s, UserID: %s\n", cmd.StreamID, cmd.UserID)
	
	// Load the stream
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		fmt.Printf("[STREAMS-APP] StartStream ERROR loading stream: %v\n", err)
		return err
	}
	
	// Update stream status to live/active
	stream.Status = domain.StreamStatusPublished
	
	// Save the stream
	if err := h.streams.Save(ctx, stream); err != nil {
		fmt.Printf("[STREAMS-APP] StartStream ERROR saving stream: %v\n", err)
		return err
	}
	
	// Update catalog status
	if err := h.catalog.UpdateStreamStatus(ctx, cmd.StreamID, domain.StreamStatusPublished); err != nil {
		fmt.Printf("[STREAMS-APP] StartStream ERROR updating catalog: %v\n", err)
		return err
	}
	
	// Publish stream started event
	event := ddd.NewEvent("StreamStarted", map[string]interface{}{
		"stream_id":  cmd.StreamID,
		"user_id":    cmd.UserID,
		"started_at": cmd.StartedAt,
		"timestamp":  time.Now(),
	})
	
	if err := h.publisher.Publish(ctx, event); err != nil {
		fmt.Printf("[STREAMS-APP] StartStream ERROR publishing event: %v\n", err)
		return err
	}
	
	fmt.Printf("[STREAMS-APP] StartStream SUCCESS - Stream %s started by user %s\n", cmd.StreamID, cmd.UserID)
	return nil
}