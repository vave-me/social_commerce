package queries

import (
	"context"
	"fmt"
	"middleman/streams/internal/domain"
)

type GetCatalog struct {
	UserSellerID string
	Page         int64
	PageSize     int64
	SortBy       string
	SortOrder    string
}

type GetCatalogHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetCatalogHandler(catalog domain.StreamCatalogRepository) GetCatalogHandler {
	return GetCatalogHandler{catalog: catalog}
}

func (h GetCatalogHandler) GetCatalog(ctx context.Context, query GetCatalog) ([]*domain.CatalogStream, int64, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 {
		query.PageSize = 10
	}
	if query.SortBy == "" {
		query.SortBy = "name"
	}
	if query.SortOrder != "asc" && query.SortOrder != "desc" {
		query.SortOrder = "asc"
	}
	
	fmt.Printf("[STREAMS-APP] GetCatalog query - Page: %d, PageSize: %d, SortBy: %s, Order: %s\n", 
		query.Page, query.PageSize, query.SortBy, query.SortOrder)
	
	streams, total, err := h.catalog.GetStreams(ctx, query.Page, query.PageSize, query.SortBy, query.SortOrder)
	if err != nil {
		fmt.Printf("[STREAMS-APP] GetCatalog ERROR: %v\n", err)
		return nil, 0, err
	}
	
	fmt.Printf("[STREAMS-APP] GetCatalog SUCCESS - Found %d streams (total: %d)\n", len(streams), total)
	return streams, total, nil
}