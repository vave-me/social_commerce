package commands

import (
	"context"
	"fmt"
	"time"
	
	"middleman/internal/ddd"
)

// RecordViewerMetrics records viewer metrics for analytics
type RecordViewerMetrics struct {
	StreamID       string
	SessionID      string
	UserID         string
	WatchTime      int64
	BufferEvents   int64
	QualityLevel   string
	AverageBitrate float64
}

// RecordViewerMetricsHandler handles the RecordViewerMetrics command
type RecordViewerMetricsHandler struct {
	publisher ddd.EventPublisher[ddd.Event]
	// TODO: Add metrics repository when implemented
}

// NewRecordViewerMetricsHandler creates a new RecordViewerMetricsHandler
func NewRecordViewerMetricsHandler(publisher ddd.EventPublisher[ddd.Event]) RecordViewerMetricsHandler {
	return RecordViewerMetricsHandler{
		publisher: publisher,
	}
}

// RecordViewerMetrics processes the RecordViewerMetrics command
func (h RecordViewerMetricsHandler) RecordViewerMetrics(ctx context.Context, cmd RecordViewerMetrics) error {
	fmt.Printf("[STREAMS-APP] RecordViewerMetrics - StreamID: %s, SessionID: %s, UserID: %s\n", 
		cmd.StreamID, cmd.SessionID, cmd.UserID)
	
	// Validate metrics data
	if cmd.StreamID == "" {
		return fmt.Errorf("stream ID is required")
	}
	if cmd.SessionID == "" {
		return fmt.Errorf("session ID is required")
	}
	
	// TODO: Store metrics in database or metrics system when repository is available
	// For now, just publish an event
	
	// Publish viewer metrics event
	event := ddd.NewEvent("ViewerMetricsRecorded", map[string]interface{}{
		"stream_id":       cmd.StreamID,
		"session_id":      cmd.SessionID,
		"user_id":         cmd.UserID,
		"watch_time":      cmd.WatchTime,
		"buffer_events":   cmd.BufferEvents,
		"quality_level":   cmd.QualityLevel,
		"average_bitrate": cmd.AverageBitrate,
		"timestamp":       time.Now(),
	})
	
	if err := h.publisher.Publish(ctx, event); err != nil {
		fmt.Printf("[STREAMS-APP] RecordViewerMetrics ERROR publishing event: %v\n", err)
		return err
	}
	
	fmt.Printf("[STREAMS-APP] RecordViewerMetrics SUCCESS - Metrics recorded for stream %s\n", cmd.StreamID)
	return nil
}