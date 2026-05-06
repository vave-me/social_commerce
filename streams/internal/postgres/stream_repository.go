package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/streams/internal/domain"
)

// StreamRepository is a wrapper around the event sourcing aggregate repository
type StreamRepository struct {
	repo es.AggregateRepository[*domain.Stream]
}

// NewStreamRepository creates a new stream repository
func NewStreamRepository(repo es.AggregateRepository[*domain.Stream]) *StreamRepository {
	return &StreamRepository{repo: repo}
}

// Load retrieves a stream aggregate by ID from the event store
func (r *StreamRepository) Load(ctx context.Context, id string) (*domain.Stream, error) {
	return r.repo.Load(ctx, id)
}

// Save persists a stream aggregate to the event store
func (r *StreamRepository) Save(ctx context.Context, stream *domain.Stream) error {
	return r.repo.Save(ctx, stream)
}