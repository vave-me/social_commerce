package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetUserStreams struct {
	UserID string
}

type GetUserStreamsHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetUserStreamsHandler(catalog domain.StreamCatalogRepository) GetUserStreamsHandler {
	return GetUserStreamsHandler{catalog: catalog}
}

func (h GetUserStreamsHandler) GetUserStreams(ctx context.Context, query GetUserStreams) ([]*domain.CatalogStream, error) {
	// Get user's streams from catalog
	streams, _, err := h.catalog.GetStreamsByUser(ctx, query.UserID, 1, 100, "created_at", "desc")
	return streams, err
}