package postgres

import (
	"context"
	"middleman/internal/es"
	"middleman/streams/internal/domain"
)

// RecordingRepository is a wrapper around the event sourcing aggregate repository
type RecordingRepository struct {
	repo es.AggregateRepository[*domain.Recording]
}

// NewRecordingRepository creates a new recording repository
func NewRecordingRepository(repo es.AggregateRepository[*domain.Recording]) *RecordingRepository {
	return &RecordingRepository{repo: repo}
}

// Load retrieves a recording aggregate by ID from the event store
func (r *RecordingRepository) Load(ctx context.Context, id string) (*domain.Recording, error) {
	return r.repo.Load(ctx, id)
}

// Save persists a recording aggregate to the event store
func (r *RecordingRepository) Save(ctx context.Context, recording *domain.Recording) error {
	return r.repo.Save(ctx, recording)
}