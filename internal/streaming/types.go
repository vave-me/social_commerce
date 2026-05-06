package streaming

import "time"

// SegmentInfo contains information about a video segment
type SegmentInfo struct {
	// Common fields
	SegmentName    string
	Filename       string
	SequenceNumber int
	Duration       float64
	Timestamp      time.Time
	
	// CDN specific fields
	LocalPath      string
	IsKeyframe     bool
	Bitrate        int64
	Size           int64
}

// StreamStats contains statistics for a stream
type StreamStats struct {
	StreamID        string
	TotalSegments   int64
	TotalBytes      int64
	AverageBitrate  int64
	Duration        float64
	LastUpdated     time.Time
	ViewerCount     int32
	PeakViewerCount int32
	Errors          int32
	Quality         string
}