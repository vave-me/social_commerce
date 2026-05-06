package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetStream struct {
	ID string
}

type GetStreamHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetStreamHandler(catalog domain.StreamCatalogRepository) GetStreamHandler {
	return GetStreamHandler{catalog: catalog}
}

func (h GetStreamHandler) GetStream(ctx context.Context, query GetStream) (*domain.CatalogStream, error) {
	return h.catalog.Find(ctx, query.ID)
}