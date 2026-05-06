package queries

import (
	"context"

	"middleman/streams/internal/domain"
)

type (
	GetStreamCatalog struct {
		Category    string
		StreamType  string // "live", "vod", "all"
		AccessLevel string // "public", "private", "premium", "all"
		SortBy      string // "date", "views", "rating", "title"
		Order       string // "asc", "desc"
		Limit       int
		Offset      int
		UserID      string // For personalized results
	}

	GetStreamCatalogHandler struct {
		catalog domain.StreamCatalogCacheRepository
	}
)

func NewGetStreamCatalogHandler(catalog domain.StreamCatalogCacheRepository) GetStreamCatalogHandler {
	return GetStreamCatalogHandler{
		catalog: catalog,
	}
}

func (h GetStreamCatalogHandler) GetStreamCatalog(ctx context.Context, query GetStreamCatalog) ([]*domain.CatalogStream, int64, error) {
	// Set defaults
	if query.Limit <= 0 {
		query.Limit = 20
	}
	if query.Limit > 100 {
		query.Limit = 100
	}
	if query.SortBy == "" {
		query.SortBy = "date"
	}
	if query.Order == "" {
		query.Order = "desc"
	}
	if query.StreamType == "" {
		query.StreamType = "all"
	}
	if query.AccessLevel == "" {
		query.AccessLevel = "all"
	}

	// Build filter criteria
	criteria := domain.CatalogCriteria{
		Category:    query.Category,
		StreamType:  query.StreamType,
		AccessLevel: query.AccessLevel,
		SortBy:      query.SortBy,
		Order:       query.Order,
		Limit:       query.Limit,
		Offset:      query.Offset,
		UserID:      query.UserID,
	}

	// Get catalog items
	return h.catalog.FindByCriteria(ctx, criteria)
}