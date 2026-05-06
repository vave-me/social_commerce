package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/streams/internal/domain"
)

// SeriesRepository is a wrapper around the event sourcing aggregate repository
type SeriesRepository struct {
	repo es.AggregateRepository[*domain.Series]
}

// NewSeriesRepository creates a new series repository
func NewSeriesRepository(repo es.AggregateRepository[*domain.Series]) *SeriesRepository {
	return &SeriesRepository{repo: repo}
}

// Load retrieves a series aggregate by ID from the event store
func (r *SeriesRepository) Load(ctx context.Context, id string) (*domain.Series, error) {
	return r.repo.Load(ctx, id)
}

// Save persists a series aggregate to the event store
func (r *SeriesRepository) Save(ctx context.Context, series *domain.Series) error {
	return r.repo.Save(ctx, series)
}