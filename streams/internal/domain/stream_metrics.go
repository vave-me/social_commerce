package domain

import (
	"context"
	"time"
)

// StreamMetrics contains comprehensive metrics for a live stream
type StreamMetrics struct {
	StreamID       string
	StartTime      time.Time
	EndTime        time.Time
	CurrentViewers int
	PeakViewers    int
	TotalViews     int64
	AverageViewDuration time.Duration
	
	// Quality metrics
	QualityMetrics QualityMetrics
	
	// Performance metrics
	PerformanceMetrics PerformanceMetrics
	
	// Viewer distribution
	ViewersByCountry map[string]int
	ViewersByDevice  map[string]int
	ViewersByQuality map[string]int
	
	// Error metrics
	ErrorCount   int
	ErrorRate    float64
	CommonErrors map[string]int
	
	// Engagement metrics
	ChatMessages    int
	ChatParticipants int
	Reactions       map[string]int
	
	// Bandwidth metrics
	TotalBandwidth     int64 // bytes
	AverageBandwidth   int64 // bytes/sec
	PeakBandwidth      int64 // bytes/sec
	BandwidthByQuality map[string]int64
}

// PerformanceMetrics contains infrastructure performance metrics
type PerformanceMetrics struct {
	AverageLatency      int     // milliseconds
	P95Latency          int     // milliseconds
	P99Latency          int     // milliseconds
	CPUUsage            float64 // percentage
	MemoryUsage         float64 // percentage
	NetworkBandwidth    int64   // bytes/sec
	TranscodingLatency  int     // milliseconds
	CDNDistributionTime int     // milliseconds
}

// ViewerInfo contains detailed information about a viewer
type ViewerInfo struct {
	SessionID       string
	UserID          string
	StartTime       time.Time
	EndTime         *time.Time
	Duration        int // seconds
	ClientInfo      ClientInfo
	CurrentQuality  string
	QualityChanges  int
	BufferingEvents int
	ErrorCount      int
	PlayerType      string
	IsActive        bool
	
	// Engagement
	ChatMessages int
	Reactions    []string
	
	// Network info
	AverageBandwidth int64   // bytes/sec
	PacketLoss       float64 // percentage
	Latency          int     // milliseconds
}


// CatalogCriteria defines search criteria for catalog
type CatalogCriteria struct {
	Category    string
	StreamType  string // "live", "vod", "all"
	AccessLevel string // "public", "private", "premium", "all"
	Language    string
	Tags        []string
	SortBy      string // "date", "views", "rating", "title"
	Order       string // "asc", "desc"
	Limit       int
	Offset      int
	UserID      string // For personalized results
}

// RecordingSearchCriteria defines search criteria for recordings
type RecordingSearchCriteria struct {
	Query       string
	Tags        []string
	Categories  []string
	Language    string
	MinDuration int
	MaxDuration int
	AccessLevel string
	DateFrom    string
	DateTo      string
	SortBy      string
	Order       string
	Limit       int
	Offset      int
	UserID      string
}


// StreamCatalogCacheRepository defines cached catalog operations
type StreamCatalogCacheRepository interface {
	StreamCatalogRepository
	InvalidateCache(ctx context.Context, key string) error
	WarmCache(ctx context.Context) error
	FindByCriteria(ctx context.Context, criteria CatalogCriteria) ([]*CatalogStream, int64, error)
}