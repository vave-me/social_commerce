package domain

import (
	"context"
	"time"
)

// CatalogStream represents a stream in the catalog (read model) - matches products pattern
type CatalogStream struct {
	ID            string
	Name          string
	Description   string
	UserID        string
	CategoryID    string
	StreamType    StreamType
	Tags          []string
	Status        StreamStatus
	StreamURL     string
	ThumbnailURL  string
	Duration      int64 // seconds
	ViewCount     int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
	PublishedAt   *time.Time
	DeletedAt     *time.Time
}

// StreamCatalogRepository defines catalog operations - matches products pattern exactly
type StreamCatalogRepository interface {
	AddStream(ctx context.Context, id, name, description, userID, categoryID string, streamType StreamType, tags []string, status StreamStatus) error
	Find(ctx context.Context, streamID string) (*CatalogStream, error)
	UpdateStream(ctx context.Context, streamID string, name, description string, tags []string) error
	RemoveStream(ctx context.Context, streamID string) error
	GetStreams(ctx context.Context, page, pageSize int64, sortBy, sortOrder string) ([]*CatalogStream, int64, error)
	GetStreamsByUser(ctx context.Context, userID string, page, pageSize int64, sortBy, sortOrder string) ([]*CatalogStream, int64, error)
	GetStreamsByCategory(ctx context.Context, categoryID string, page, pageSize int64, sortBy, sortOrder string) ([]*CatalogStream, int64, error)
	UpdateStreamStatus(ctx context.Context, streamID string, status StreamStatus) error
	ArchiveStream(ctx context.Context, streamID string, userID string) error
	IncrementViewCount(ctx context.Context, streamID string) error
	UpdateRating(ctx context.Context, streamID string, rating float64) error

	GetStreamsWithFilters(ctx context.Context,
		name string, userID string, status string,
		categoryID string, tags []string,
		minDuration, maxDuration int64,
		page, pageSize int64,
		sortBy, sortOrder string) ([]*CatalogStream, int64, error)

	// User-specific queries
	GetContinueWatching(ctx context.Context, userID string, limit int) ([]*CatalogStream, error)
	GetRecommended(ctx context.Context, userID string, limit int) ([]*CatalogStream, error)

	// Catalog queries
	GetCatalog(ctx context.Context, filters CatalogFilters) (*StreamCatalog, error)
	GetUserCatalog(ctx context.Context, userID string, filters CatalogFilters) (*StreamCatalog, error)
	GetTrendingStreams(ctx context.Context, limit int, period string) ([]*CatalogStream, error)
	SearchRecordings(ctx context.Context, criteria RecordingSearchCriteria) ([]*Recording, int64, error)
}

// LiveStreamCatalogRepository defines catalog operations for live streams
type LiveStreamCatalogRepository interface {
	// Basic operations
	AddLiveStream(ctx context.Context, id, title, homeTeam, awayTeam, competition, userID string, status LiveStreamStatus) error
	FindLiveStream(ctx context.Context, streamID string) (*LiveStreamCatalogItem, error)
	UpdateLiveStream(ctx context.Context, streamID string, updates map[string]interface{}) error
	RemoveLiveStream(ctx context.Context, streamID string) error

	// Query operations
	GetActiveLiveStreams(ctx context.Context, limit, offset int) ([]*LiveStreamCatalogItem, error)
	CountActiveLiveStreams(ctx context.Context) (int64, error)
	GetLiveStreamsByCompetition(ctx context.Context, competition string, limit, offset int) ([]*LiveStreamCatalogItem, error)
}

// LiveStreamCatalogItem represents a live stream in the catalog
type LiveStreamCatalogItem struct {
	ID                 string
	Title              string
	HomeTeam           string
	AwayTeam           string
	Competition        string
	Stadium            string
	Status             LiveStreamStatus
	UserID             string
	ScheduledStartTime time.Time
	ActualStartTime    *time.Time
	ViewerCount        int
	PeakViewerCount    int
	StreamQuality      string
	ThumbnailURL       string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// CatalogFilters for filtering catalog results
type CatalogFilters struct {
	Category      string
	StreamType    StreamType
	Tags          []string
	MinDuration   int64
	MaxDuration   int64
	SortBy        string
	SortOrder     string
}

// StreamCatalog represents a catalog of streams
type StreamCatalog struct {
	Streams    []*CatalogStream
	TotalCount int64
	Page       int
	PageSize   int
}

// StreamCatalogItem for simplified catalog display
type StreamCatalogItem struct {
	ID           string
	Title        string
	ThumbnailURL string
	Duration     int64
	ViewCount    int64
}

// LiveStreamCatalog represents a catalog of live streams
type LiveStreamCatalog struct {
	LiveStreams []*LiveStreamCatalogItem
	TotalCount  int64
	Page        int
	PageSize    int
}
