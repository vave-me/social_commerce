package queries

import (
	"context"

	"middleman/streams/internal/domain"
)

type (
	SearchRecordings struct {
		Query       string   // Search text
		Tags        []string // Filter by tags
		Categories  []string // Filter by categories
		Language    string   // Filter by language
		MinDuration int      // Minimum duration in seconds
		MaxDuration int      // Maximum duration in seconds
		AccessLevel string   // "public", "private", "premium", "all"
		DateFrom    string   // ISO date string
		DateTo      string   // ISO date string
		SortBy      string   // "relevance", "date", "views", "duration", "title"
		Order       string   // "asc", "desc"
		Limit       int
		Offset      int
		UserID      string   // For personalized results and access control
	}

	SearchRecordingsHandler struct {
		catalog domain.StreamCatalogRepository
	}
)

func NewSearchRecordingsHandler(catalog domain.StreamCatalogRepository) SearchRecordingsHandler {
	return SearchRecordingsHandler{
		catalog: catalog,
	}
}

func (h SearchRecordingsHandler) SearchRecordings(ctx context.Context, query SearchRecordings) ([]*domain.Recording, int64, error) {
	// Set defaults
	if query.Limit <= 0 {
		query.Limit = 20
	}
	if query.Limit > 100 {
		query.Limit = 100
	}
	if query.SortBy == "" {
		if query.Query != "" {
			query.SortBy = "relevance"
		} else {
			query.SortBy = "date"
		}
	}
	if query.Order == "" {
		query.Order = "desc"
	}
	if query.AccessLevel == "" {
		query.AccessLevel = "all"
	}

	// Build search criteria
	criteria := domain.RecordingSearchCriteria{
		Query:       query.Query,
		Tags:        query.Tags,
		Categories:  query.Categories,
		Language:    query.Language,
		MinDuration: query.MinDuration,
		MaxDuration: query.MaxDuration,
		AccessLevel: query.AccessLevel,
		DateFrom:    query.DateFrom,
		DateTo:      query.DateTo,
		SortBy:      query.SortBy,
		Order:       query.Order,
		Limit:       query.Limit,
		Offset:      query.Offset,
		UserID:      query.UserID,
	}

	// Search recordings
	return h.catalog.SearchRecordings(ctx, criteria)
}