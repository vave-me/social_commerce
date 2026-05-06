package queries

import (
	"context"
	"time"

	"middleman/streams/internal/domain"
)

type (
	GetStreamMetrics struct {
		StreamID   string
		TimeRange  string // "1h", "24h", "7d", "30d"
		Interval   string // "1m", "5m", "1h", "1d"
		MetricType string // "viewers", "bandwidth", "quality", "errors", "all"
	}

	GetStreamMetricsHandler struct {
		liveStreams domain.LiveStreamRepository
	}
)

func NewGetStreamMetricsHandler(liveStreams domain.LiveStreamRepository) GetStreamMetricsHandler {
	return GetStreamMetricsHandler{
		liveStreams: liveStreams,
	}
}

func (h GetStreamMetricsHandler) GetStreamMetrics(ctx context.Context, query GetStreamMetrics) (*domain.StreamMetrics, error) {
	// Load the stream to get basic info
	stream, err := h.liveStreams.Load(ctx, query.StreamID)
	if err != nil {
		return nil, err
	}

	// Calculate time range
	endTime := time.Now()
	var startTime time.Time
	switch query.TimeRange {
	case "1h":
		startTime = endTime.Add(-1 * time.Hour)
	case "24h":
		startTime = endTime.Add(-24 * time.Hour)
	case "7d":
		startTime = endTime.Add(-7 * 24 * time.Hour)
	case "30d":
		startTime = endTime.Add(-30 * 24 * time.Hour)
	default:
		startTime = endTime.Add(-1 * time.Hour)
	}

	// Get metrics from stream
	metrics := &domain.StreamMetrics{
		StreamID:       stream.ID(),
		StartTime:      startTime,
		EndTime:        endTime,
		CurrentViewers: int(stream.Statistics.CurrentViewers),
		PeakViewers:    int(stream.Statistics.PeakViewers),
		TotalViews:     stream.Statistics.TotalViews,
		AverageViewDuration: calculateAverageViewDuration(stream),
		
		// Quality metrics
		QualityMetrics: domain.QualityMetrics{
			AverageBitrate:   int64(stream.QualityMetrics["averageBitrate"]),
			DroppedFrames:    int64(stream.QualityMetrics["droppedFrames"]),
			BufferUnderruns:  int64(stream.QualityMetrics["bufferUnderruns"]),
			StartupTime:      int64(stream.QualityMetrics["startupTime"]),
			RebufferingRatio: stream.QualityMetrics["rebufferingRatio"],
			LastUpdated:      time.Now(),
		},
		
		// Performance metrics
		PerformanceMetrics: domain.PerformanceMetrics{
			AverageLatency:   0, // Would come from monitoring system
			CPUUsage:         0, // Would come from monitoring system
			MemoryUsage:      0, // Would come from monitoring system
			NetworkBandwidth: stream.Statistics.BandwidthConsumed,
		},
		
		// Viewer distribution
		ViewersByCountry:   getViewerDistribution(stream, "country"),
		ViewersByDevice:    getViewerDistribution(stream, "device"),
		ViewersByQuality:   make(map[string]int), // Would need to track quality distribution
		
		// Error metrics
		ErrorCount:      0, // Would come from error tracking
		ErrorRate:       0,
		CommonErrors:    make(map[string]int),
	}

	// In a production system, we would fetch detailed metrics from a time-series database
	// like Prometheus or InfluxDB. For now, we return current state from the domain model.

	return metrics, nil
}

func calculateAverageViewDuration(stream *domain.LiveStream) time.Duration {
	if stream.Statistics.TotalViews == 0 {
		return 0
	}
	
	totalDuration := time.Duration(0)
	// Access ViewerSessions map (thread-safe access would be via method in production)
	for _, session := range stream.ViewerSessions {
		if session.EndTime != nil {
			totalDuration += session.EndTime.Sub(session.StartTime)
		} else {
			// Session still active
			totalDuration += time.Since(session.StartTime)
		}
	}
	
	return totalDuration / time.Duration(stream.Statistics.TotalViews)
}

func getViewerDistribution(stream *domain.LiveStream, distributionType string) map[string]int {
	distribution := make(map[string]int)
	
	// For now, return empty distribution
	// In production, this would be populated from viewer analytics
	// ViewerSession doesn't have ClientInfo in this implementation
	
	return distribution
}