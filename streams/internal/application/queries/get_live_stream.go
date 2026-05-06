package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetLiveStream struct {
	StreamID string
}

type GetLiveStreamHandler struct {
	liveCatalog domain.LiveStreamCatalogRepository
}

func NewGetLiveStreamHandler(liveCatalog domain.LiveStreamCatalogRepository) GetLiveStreamHandler {
	return GetLiveStreamHandler{
		liveCatalog: liveCatalog,
	}
}

func (h GetLiveStreamHandler) GetLiveStream(ctx context.Context, query GetLiveStream) (*domain.LiveStreamCatalogItem, error) {
	return h.liveCatalog.FindLiveStream(ctx, query.StreamID)
}