package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetStreamsByCategory struct {
	CategoryID string
	Page       int64
	PageSize   int64
	SortBy     string
	SortOrder  string
}

type GetStreamsByCategoryHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetStreamsByCategoryHandler(catalog domain.StreamCatalogRepository) GetStreamsByCategoryHandler {
	return GetStreamsByCategoryHandler{catalog: catalog}
}

func (h GetStreamsByCategoryHandler) GetStreamsByCategory(ctx context.Context, query GetStreamsByCategory) ([]*domain.CatalogStream, int64, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 {
		query.PageSize = 10
	}
	if query.SortBy == "" {
		query.SortBy = "created_at"
	}
	if query.SortOrder != "asc" && query.SortOrder != "desc" {
		query.SortOrder = "desc"
	}

	return h.catalog.GetStreamsByCategory(ctx, query.CategoryID, query.Page, query.PageSize, query.SortBy, query.SortOrder)
}