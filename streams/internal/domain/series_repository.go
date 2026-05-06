package domain

import "context"

// SeriesRepository is the aggregate repository for Series (Event Store)
type SeriesRepository interface {
	// Load retrieves a series aggregate by ID from the event store
	Load(ctx context.Context, id string) (*Series, error)
	
	// Save persists a series aggregate to the event store
	Save(ctx context.Context, series *Series) error
}