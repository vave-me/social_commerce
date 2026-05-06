package queries

import (
	"context"
	"middleman/streams/internal/domain"
)

type GetStreamsWithFilters struct {
	Filters map[string]interface{}
	Page    int
	Limit   int
}

type GetStreamsWithFiltersHandler struct {
	catalog domain.StreamCatalogRepository
}

func NewGetStreamsWithFiltersHandler(catalog domain.StreamCatalogRepository) GetStreamsWithFiltersHandler {
	return GetStreamsWithFiltersHandler{
		catalog: catalog,
	}
}

func (h GetStreamsWithFiltersHandler) GetStreamsWithFilters(ctx context.Context, query GetStreamsWithFilters) ([]*domain.CatalogStream, int64, error) {
	// Extract filter values from the map
	name := ""
	userID := ""
	status := ""
	categoryID := ""
	tags := []string{}
	minDuration := int64(0)
	maxDuration := int64(999999)
	
	if v, ok := query.Filters["name"].(string); ok {
		name = v
	}
	if v, ok := query.Filters["userID"].(string); ok {
		userID = v
	}
	if v, ok := query.Filters["status"].(string); ok {
		status = v
	}
	if v, ok := query.Filters["categoryID"].(string); ok {
		categoryID = v
	}
	if v, ok := query.Filters["tags"].([]string); ok {
		tags = v
	}
	if v, ok := query.Filters["minDuration"].(int64); ok {
		minDuration = v
	}
	if v, ok := query.Filters["maxDuration"].(int64); ok {
		maxDuration = v
	}
	
	return h.catalog.GetStreamsWithFilters(ctx, 
		name, userID, status, categoryID, tags,
		minDuration, maxDuration,
		int64(query.Page), int64(query.Limit),
		"title", "asc")
}