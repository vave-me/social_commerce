package domain

import (
	"context"
)

// StreamRepository defines the interface for stream aggregate persistence (Event Store)
// This follows the Event Sourcing pattern exactly like products
type StreamRepository interface {
	// Load retrieves a stream aggregate by ID from the event store
	Load(ctx context.Context, streamID string) (*Stream, error)
	
	// Save persists a stream aggregate to the event store
	Save(ctx context.Context, stream *Stream) error
}


// StreamFilters for advanced stream searching
type StreamFilters struct {
	StreamType     StreamType
	MinDuration    int64
	MaxDuration    int64
	ContentRating  []ContentRating
	Genre          []string
	Language       string
	Country        string
	Studio         string
	AccessType     AccessType
	MinRating      float64
	ReleasedAfter  string
	ReleasedBefore string
	SortBy         string // "relevance", "date", "rating", "views"
	SortOrder      string // "asc", "desc"
}

// NOTE: StreamCatalogRepository, StreamCatalog, and CatalogFilters are defined in stream_catalog_repository.go

// StreamSummary represents a summary view of a stream
type StreamSummary struct {
	StreamID      string
	Title         string
	ThumbnailURL  string
	Duration      int64
	ContentRating ContentRating
	AccessType    AccessType
	Rating        float64
	ViewCount     int64
	ReleaseYear   int
	IsNew         bool
	HasAccess     bool // For user-specific catalogs
}

// StreamDetails represents detailed stream information
type StreamDetails struct {
	*Stream
	HasAccess       bool
	WatchProgress   int64
	IsInWatchlist   bool
	UserRating      int
	RelatedStreams  []*StreamSummary
	NextEpisode     *StreamSummary // For series
	PreviousEpisode *StreamSummary // For series
}

// Category represents a content category
type Category struct {
	ID          string
	Name        string
	Slug        string
	StreamCount int
}