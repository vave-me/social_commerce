package domain

import "context"

// RecordingRepository is the aggregate repository for Recording (Event Store)
type RecordingRepository interface {
	// Load retrieves a recording aggregate by ID from the event store
	Load(ctx context.Context, id string) (*Recording, error)
	
	// Save persists a recording aggregate to the event store
	Save(ctx context.Context, recording *Recording) error
}