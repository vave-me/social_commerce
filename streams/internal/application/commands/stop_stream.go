package commands

import (
	"context"
	"fmt"
	"time"
	
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

// StopStream command for stopping a stream
type StopStream struct {
	StreamID  string
	UserID    string
	StoppedAt time.Time
	Duration  int64 // Duration in seconds
	Reason    string
}

type StopStreamHandler struct {
	streams   domain.StreamRepository
	catalog   domain.StreamCatalogRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewStopStreamHandler(
	streams domain.StreamRepository,
	catalog domain.StreamCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) StopStreamHandler {
	return StopStreamHandler{
		streams:   streams,
		catalog:   catalog,
		publisher: publisher,
	}
}

func (h StopStreamHandler) StopStream(ctx context.Context, cmd StopStream) error {
	fmt.Printf("[STREAMS-APP] StopStream command - StreamID: %s, UserID: %s, Duration: %d\n", 
		cmd.StreamID, cmd.UserID, cmd.Duration)
	
	// Load the stream
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		fmt.Printf("[STREAMS-APP] StopStream ERROR loading stream: %v\n", err)
		return err
	}
	
	// Update stream duration if provided
	if cmd.Duration > 0 {
		stream.Duration = cmd.Duration
	}
	
	// For live streams, we might want to archive them after stopping
	// For VOD, just update the status
	if stream.StreamType == domain.StreamTypeLive {
		stream.Status = domain.StreamStatusArchived
	} else {
		stream.Status = domain.StreamStatusPublished
	}
	
	// Save the stream
	if err := h.streams.Save(ctx, stream); err != nil {
		fmt.Printf("[STREAMS-APP] StopStream ERROR saving stream: %v\n", err)
		return err
	}
	
	// Update catalog status
	if err := h.catalog.UpdateStreamStatus(ctx, cmd.StreamID, stream.Status); err != nil {
		fmt.Printf("[STREAMS-APP] StopStream ERROR updating catalog: %v\n", err)
		return err
	}
	
	// Publish stream stopped event
	event := ddd.NewEvent("StreamStopped", map[string]interface{}{
		"stream_id":  cmd.StreamID,
		"user_id":    cmd.UserID,
		"stopped_at": cmd.StoppedAt,
		"duration":   cmd.Duration,
		"reason":     cmd.Reason,
		"timestamp":  time.Now(),
	})
	
	if err := h.publisher.Publish(ctx, event); err != nil {
		fmt.Printf("[STREAMS-APP] StopStream ERROR publishing event: %v\n", err)
		return err
	}
	
	fmt.Printf("[STREAMS-APP] StopStream SUCCESS - Stream %s stopped\n", cmd.StreamID)
	return nil
}