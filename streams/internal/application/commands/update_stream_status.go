package commands

import (
	"context"
	"fmt"
	"time"
	
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

// UpdateStreamStatus command updates the status of a stream
type UpdateStreamStatus struct {
	StreamID string
	Status   string
	Error    string // Optional error message for failed states
}

type UpdateStreamStatusHandler struct {
	streams   domain.StreamRepository
	catalog   domain.StreamCatalogRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewUpdateStreamStatusHandler(
	streams domain.StreamRepository,
	catalog domain.StreamCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) UpdateStreamStatusHandler {
	return UpdateStreamStatusHandler{
		streams:   streams,
		catalog:   catalog,
		publisher: publisher,
	}
}

func (h UpdateStreamStatusHandler) UpdateStreamStatus(ctx context.Context, cmd UpdateStreamStatus) error {
	fmt.Printf("[STREAMS-APP] UpdateStreamStatus command - ID: %s, Status: %s\n", cmd.StreamID, cmd.Status)
	
	// Map the status string to domain.StreamStatus
	var status domain.StreamStatus
	switch cmd.Status {
	case "draft":
		status = domain.StreamStatusDraft
	case "published":
		status = domain.StreamStatusPublished
	case "archived":
		status = domain.StreamStatusArchived
	case "transcoding":
		status = domain.StreamStatusProcessing
	case "ready":
		status = domain.StreamStatusPublished
	case "transcode_failed", "error":
		status = domain.StreamStatusError
	default:
		status = domain.StreamStatusDraft
	}
	
	// Update the catalog status
	if err := h.catalog.UpdateStreamStatus(ctx, cmd.StreamID, status); err != nil {
		fmt.Printf("[STREAMS-APP] UpdateStreamStatus ERROR updating catalog: %v\n", err)
		return err
	}
	
	// Publish a status changed event
	event := ddd.NewEvent("StreamStatusChanged", map[string]interface{}{
		"stream_id": cmd.StreamID,
		"status":    cmd.Status,
		"error":     cmd.Error,
		"timestamp": time.Now(),
	})
	
	if err := h.publisher.Publish(ctx, event); err != nil {
		fmt.Printf("[STREAMS-APP] UpdateStreamStatus ERROR publishing event: %v\n", err)
		return err
	}
	
	fmt.Printf("[STREAMS-APP] UpdateStreamStatus SUCCESS - Stream %s status updated to %s\n", cmd.StreamID, cmd.Status)
	return nil
}