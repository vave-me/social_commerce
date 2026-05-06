package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetStreamsByUser struct {
	UserID    string
	Page      int64
	PageSize  int64
	SortBy    string
	SortOrder string
}

type GetStreamsByUserHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetStreamsByUserHandler(catalog domain.StreamCatalogRepository) GetStreamsByUserHandler {
	return GetStreamsByUserHandler{catalog: catalog}
}

func (h GetStreamsByUserHandler) GetStreamsByUser(ctx context.Context, query GetStreamsByUser) ([]*domain.CatalogStream, int64, error) {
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

	return h.catalog.GetStreamsByUser(ctx, query.UserID, query.Page, query.PageSize, query.SortBy, query.SortOrder)
}