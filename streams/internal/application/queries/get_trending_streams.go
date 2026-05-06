package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetTrendingStreams struct {
	Limit  int
	Period string // "day", "week", "month"
}

type GetTrendingStreamsHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetTrendingStreamsHandler(catalog domain.StreamCatalogRepository) GetTrendingStreamsHandler {
	return GetTrendingStreamsHandler{catalog: catalog}
}

func (h GetTrendingStreamsHandler) GetTrendingStreams(ctx context.Context, query GetTrendingStreams) ([]*domain.CatalogStream, error) {
	if query.Limit <= 0 {
		query.Limit = 10
	}
	if query.Period == "" {
		query.Period = "week"
	}

	return h.catalog.GetTrendingStreams(ctx, query.Limit, query.Period)
}