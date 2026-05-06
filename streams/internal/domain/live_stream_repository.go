package domain

import (
	"context"
)

// LiveStreamRepository defines the interface for live stream aggregate persistence (Event Store)
// This follows the Event Sourcing pattern exactly like products
type LiveStreamRepository interface {
	// Load retrieves a live stream aggregate by ID from the event store
	Load(ctx context.Context, streamID string) (*LiveStream, error)
	
	// Save persists a live stream aggregate to the event store
	Save(ctx context.Context, stream *LiveStream) error
}