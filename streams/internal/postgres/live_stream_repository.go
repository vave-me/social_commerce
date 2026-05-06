package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/streams/internal/domain"
)

// LiveStreamRepository is a wrapper around the event sourcing aggregate repository
type LiveStreamRepository struct {
	repo es.AggregateRepository[*domain.LiveStream]
}

// NewLiveStreamRepository creates a new live stream repository
func NewLiveStreamRepository(repo es.AggregateRepository[*domain.LiveStream]) *LiveStreamRepository {
	return &LiveStreamRepository{repo: repo}
}

// Load retrieves a live stream aggregate by ID from the event store
func (r *LiveStreamRepository) Load(ctx context.Context, id string) (*domain.LiveStream, error) {
	return r.repo.Load(ctx, id)
}

// Save persists a live stream aggregate to the event store
func (r *LiveStreamRepository) Save(ctx context.Context, liveStream *domain.LiveStream) error {
	return r.repo.Save(ctx, liveStream)
}