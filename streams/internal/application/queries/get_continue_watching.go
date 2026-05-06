package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetContinueWatching struct {
	UserID string
}

type GetContinueWatchingHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetContinueWatchingHandler(catalog domain.StreamCatalogRepository) GetContinueWatchingHandler {
	return GetContinueWatchingHandler{catalog: catalog}
}

func (h GetContinueWatchingHandler) GetContinueWatching(ctx context.Context, query GetContinueWatching) ([]*domain.CatalogStream, error) {
	return h.catalog.GetContinueWatching(ctx, query.UserID, 20)
}