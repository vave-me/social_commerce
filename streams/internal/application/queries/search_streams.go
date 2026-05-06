package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type SearchStreams struct {
	Query   string
	Filters domain.StreamFilters
}

type SearchStreamsHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewSearchStreamsHandler(catalog domain.StreamCatalogRepository) SearchStreamsHandler {
	return SearchStreamsHandler{catalog: catalog}
}

func (h SearchStreamsHandler) SearchStreams(ctx context.Context, query SearchStreams) ([]*domain.CatalogStream, error) {
	// Use GetStreamsWithFilters for searching
	streams, _, err := h.catalog.GetStreamsWithFilters(ctx,
		query.Query, "", "", "", nil,
		query.Filters.MinDuration, query.Filters.MaxDuration,
		1, 100, "relevance", "desc")
	return streams, err
}