package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetStreams struct {
	Page      int64  // Page number for pagination
	PageSize  int64  // Number of items per page
	SortBy    string // Field to sort by (e.g., "created_at", "name", "view_count")
	SortOrder string // "asc" for ascending, "desc" for descending
}

type GetStreamsHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetStreamsHandler(catalog domain.StreamCatalogRepository) GetStreamsHandler {
	return GetStreamsHandler{catalog: catalog}
}

func (h GetStreamsHandler) GetStreams(ctx context.Context, query GetStreams) ([]*domain.CatalogStream, int64, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 {
		query.PageSize = 10
	}
	if query.SortBy == "" {
		query.SortBy = "created_at" // Default sorting field
	}
	if query.SortOrder != "asc" && query.SortOrder != "desc" {
		query.SortOrder = "desc" // Default sorting order
	}

	return h.catalog.GetStreams(ctx, query.Page, query.PageSize, query.SortBy, query.SortOrder)
}