package queries

import (
	"context"

	"middleman/streams/internal/domain"
)

type (
	GetActiveLiveStreams struct {
		Limit  int
		Offset int
		SortBy string // "viewers", "start_time", "title"
		Order  string // "asc", "desc"
	}

	GetActiveLiveStreamsHandler struct {
		catalog domain.LiveStreamCatalogRepository
	}
)

func NewGetActiveLiveStreamsHandler(catalog domain.LiveStreamCatalogRepository) GetActiveLiveStreamsHandler {
	return GetActiveLiveStreamsHandler{
		catalog: catalog,
	}
}

func (h GetActiveLiveStreamsHandler) GetActiveLiveStreams(ctx context.Context, query GetActiveLiveStreams) ([]*domain.LiveStreamCatalogItem, error) {
	// Set defaults
	if query.Limit <= 0 {
		query.Limit = 20
	}
	if query.Limit > 100 {
		query.Limit = 100
	}
	if query.SortBy == "" {
		query.SortBy = "viewers"
	}
	if query.Order == "" {
		query.Order = "desc"
	}

	// Get active streams from catalog
	streams, err := h.catalog.GetActiveLiveStreams(ctx, query.Limit, query.Offset)
	if err != nil {
		return nil, err
	}

	// Sort streams based on criteria
	// In a real implementation, this would be done at the repository level
	// For now, we'll return as-is since sorting should be handled by the database

	return streams, nil
}