package commands

import (
	"context"
	"fmt"
	"time"
	
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

// UpdateStreamTranscoding updates stream with transcoded versions information
type UpdateStreamTranscoding struct {
	StreamID  string
	Qualities []string
	Duration  float64
}

type UpdateStreamTranscodingHandler struct {
	streams   domain.StreamRepository
	catalog   domain.StreamCatalogRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewUpdateStreamTranscodingHandler(
	streams domain.StreamRepository,
	catalog domain.StreamCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) UpdateStreamTranscodingHandler {
	return UpdateStreamTranscodingHandler{
		streams:   streams,
		catalog:   catalog,
		publisher: publisher,
	}
}

func (h UpdateStreamTranscodingHandler) UpdateStreamTranscoding(ctx context.Context, cmd UpdateStreamTranscoding) error {
	fmt.Printf("[STREAMS-APP] UpdateStreamTranscoding command - ID: %s, Qualities: %v, Duration: %.2f\n", 
		cmd.StreamID, cmd.Qualities, cmd.Duration)
	
	// Load the stream
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		fmt.Printf("[STREAMS-APP] UpdateStreamTranscoding ERROR loading stream: %v\n", err)
		return err
	}
	
	// Update stream duration
	stream.Duration = int64(cmd.Duration)
	
	// Save the updated stream
	if err := h.streams.Save(ctx, stream); err != nil {
		fmt.Printf("[STREAMS-APP] UpdateStreamTranscoding ERROR saving stream: %v\n", err)
		return err
	}
	
	// Update catalog to published status since transcoding is complete
	if err := h.catalog.UpdateStreamStatus(ctx, cmd.StreamID, domain.StreamStatusPublished); err != nil {
		fmt.Printf("[STREAMS-APP] UpdateStreamTranscoding ERROR updating catalog status: %v\n", err)
		return err
	}
	
	// Publish transcoding completed event
	event := ddd.NewEvent("StreamTranscodingCompleted", map[string]interface{}{
		"stream_id":  cmd.StreamID,
		"qualities":  cmd.Qualities,
		"duration":   cmd.Duration,
		"timestamp":  time.Now(),
	})
	
	if err := h.publisher.Publish(ctx, event); err != nil {
		fmt.Printf("[STREAMS-APP] UpdateStreamTranscoding ERROR publishing event: %v\n", err)
		return err
	}
	
	fmt.Printf("[STREAMS-APP] UpdateStreamTranscoding SUCCESS - Stream %s transcoding updated\n", cmd.StreamID)
	return nil
}