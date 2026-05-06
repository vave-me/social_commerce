package domain

import "time"

// Additional fields and types for LiveStream

// StreamHealth represents the health status of a live stream
type StreamHealth struct {
	BitrateKbps      int
	FrameRate        float64
	DroppedFrames    int64
	PacketLoss       float64
	Latency          int     // milliseconds
	CPUUsage         float64
	MemoryUsage      float64
	NetworkBandwidth int64   // bytes/sec
	LastUpdated      time.Time
}

// ViewerStats represents aggregated viewer statistics
type ViewerStats struct {
	TotalViews      int64
	PeakViewers     int
	AverageViewTime int // seconds
}

// DRMRestrictions defines DRM-related restrictions
type DRMRestrictions struct {
	MaxDevices          int
	MaxConcurrentStreams int
	AllowOfflinePlayback bool
	OfflinePlaybackDays  int
	RequireHDCP         bool
	HDCPVersion         string
}

// Additional LiveStream fields that need to be added to the struct:
// (These are referenced in the methods but not in the main struct)
/*
type LiveStreamExtended struct {
	// Viewer metrics
	ViewerCount         int
	PeakViewerCount     int
	TotalViews          int64
	AverageViewDuration int // seconds
	QualityDistribution map[string]int // quality -> viewer count

	// Health monitoring
	Health              StreamHealth
	
	// DRM
	DRMConfig           DRMConfig
	DRMConfigured       bool
	
	// Recording
	RecordingID         string
	RecordingAutoPublish bool

	// Additional CDN fields
	CDNEndpointsList    []CDNEndpoint // Renamed from CDNEndpoints to avoid conflict

	// Session tracking
	ViewerSessionsMap   map[string]ViewerSession // Renamed from ViewerSessions
	
	// Additional timestamps
	StreamStartedAt     *time.Time
	StreamEndedAt       *time.Time
}
*/