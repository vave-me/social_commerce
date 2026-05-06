package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// AnalyticsCollector collects and processes streaming analytics
type AnalyticsCollector struct {
	store       AnalyticsStore
	aggregator  *MetricsAggregator
	logger      zerolog.Logger
	buffer      chan *Event
	workers     int
	flushTicker *time.Ticker
	mu          sync.RWMutex
}

// AnalyticsStore interface for storing analytics data
type AnalyticsStore interface {
	StoreEvent(ctx context.Context, event *Event) error
	StoreMetrics(ctx context.Context, metrics *AggregatedMetrics) error
	GetStreamMetrics(ctx context.Context, streamID string, start, end time.Time) (*StreamMetrics, error)
	GetUserMetrics(ctx context.Context, userID string, start, end time.Time) (*UserMetrics, error)
}

// Event represents an analytics event
type Event struct {
	EventID       string                 `json:"event_id"`
	EventType     EventType              `json:"event_type"`
	Timestamp     time.Time              `json:"timestamp"`
	StreamID      string                 `json:"stream_id"`
	UserID        string                 `json:"user_id"`
	SessionID     string                 `json:"session_id"`
	DeviceID      string                 `json:"device_id"`
	Properties    map[string]interface{} `json:"properties"`
	UserAgent     string                 `json:"user_agent"`
	IPAddress     string                 `json:"ip_address"`
	Country       string                 `json:"country"`
	City          string                 `json:"city"`
	ISP           string                 `json:"isp"`
	ConnectionType string                `json:"connection_type"`
}

// EventType defines types of analytics events
type EventType string

const (
	// Playback events
	EventPlaybackStart     EventType = "playback_start"
	EventPlaybackPause     EventType = "playback_pause"
	EventPlaybackResume    EventType = "playback_resume"
	EventPlaybackStop      EventType = "playback_stop"
	EventPlaybackComplete  EventType = "playback_complete"
	EventPlaybackError     EventType = "playback_error"
	EventPlaybackSeek      EventType = "playback_seek"
	
	// Quality events
	EventQualityChange     EventType = "quality_change"
	EventBufferStart       EventType = "buffer_start"
	EventBufferEnd         EventType = "buffer_end"
	EventBitrateChange     EventType = "bitrate_change"
	
	// Engagement events
	EventEngagementClick   EventType = "engagement_click"
	EventEngagementShare   EventType = "engagement_share"
	EventEngagementLike    EventType = "engagement_like"
	EventEngagementComment EventType = "engagement_comment"
	
	// Technical events
	EventConnectionDrop    EventType = "connection_drop"
	EventConnectionRestore EventType = "connection_restore"
	EventLatencySpike      EventType = "latency_spike"
	EventPacketLoss        EventType = "packet_loss"
	
	// DRM events
	EventDRMLicenseRequest EventType = "drm_license_request"
	EventDRMLicenseGranted EventType = "drm_license_granted"
	EventDRMLicenseDenied  EventType = "drm_license_denied"
	EventDRMLicenseExpired EventType = "drm_license_expired"
)

// StreamMetrics contains aggregated metrics for a stream
type StreamMetrics struct {
	StreamID          string        `json:"stream_id"`
	TotalViews        int64         `json:"total_views"`
	UniqueViewers     int64         `json:"unique_viewers"`
	PeakConcurrent    int64         `json:"peak_concurrent"`
	AvgViewDuration   time.Duration `json:"avg_view_duration"`
	TotalWatchTime    time.Duration `json:"total_watch_time"`
	CompletionRate    float64       `json:"completion_rate"`
	EngagementRate    float64       `json:"engagement_rate"`
	BufferingRate     float64       `json:"buffering_rate"`
	ErrorRate         float64       `json:"error_rate"`
	QualityMetrics    *QualityMetrics `json:"quality_metrics"`
	GeographicMetrics *GeographicMetrics `json:"geographic_metrics"`
	DeviceMetrics     *DeviceMetrics `json:"device_metrics"`
}

// QualityMetrics contains quality-related metrics
type QualityMetrics struct {
	AvgBitrate        int64         `json:"avg_bitrate"`
	PeakBitrate       int64         `json:"peak_bitrate"`
	QualityChanges    int64         `json:"quality_changes"`
	BufferingEvents   int64         `json:"buffering_events"`
	AvgBufferTime     time.Duration `json:"avg_buffer_time"`
	StartupTime       time.Duration `json:"startup_time"`
	RebufferingRatio  float64       `json:"rebuffering_ratio"`
	QualityDistribution map[string]float64 `json:"quality_distribution"`
}

// GeographicMetrics contains geographic distribution metrics
type GeographicMetrics struct {
	CountryDistribution map[string]int64 `json:"country_distribution"`
	CityDistribution    map[string]int64 `json:"city_distribution"`
	ISPDistribution     map[string]int64 `json:"isp_distribution"`
}

// DeviceMetrics contains device-related metrics
type DeviceMetrics struct {
	DeviceTypes    map[string]int64 `json:"device_types"`
	OSDistribution map[string]int64 `json:"os_distribution"`
	BrowserDistribution map[string]int64 `json:"browser_distribution"`
	ConnectionTypes map[string]int64 `json:"connection_types"`
}

// UserMetrics contains user-specific metrics
type UserMetrics struct {
	UserID            string        `json:"user_id"`
	TotalWatchTime    time.Duration `json:"total_watch_time"`
	StreamsWatched    int64         `json:"streams_watched"`
	AvgSessionLength  time.Duration `json:"avg_session_length"`
	FavoriteStreams   []string      `json:"favorite_streams"`
	EngagementScore   float64       `json:"engagement_score"`
	LastActive        time.Time     `json:"last_active"`
	QoEScore          float64       `json:"qoe_score"` // Quality of Experience
}

// MetricsAggregator aggregates raw events into metrics
type MetricsAggregator struct {
	streamMetrics sync.Map // map[string]*StreamMetrics
	userMetrics   sync.Map // map[string]*UserMetrics
	mu            sync.RWMutex
}

// NewAnalyticsCollector creates a new analytics collector
func NewAnalyticsCollector(store AnalyticsStore, logger zerolog.Logger) *AnalyticsCollector {
	return &AnalyticsCollector{
		store:       store,
		aggregator:  NewMetricsAggregator(),
		logger:      logger,
		buffer:      make(chan *Event, 10000),
		workers:     10,
		flushTicker: time.NewTicker(30 * time.Second),
	}
}

// Start starts the analytics collector
func (ac *AnalyticsCollector) Start(ctx context.Context) {
	// Start worker pool
	for i := 0; i < ac.workers; i++ {
		go ac.processEvents(ctx)
	}
	
	// Start aggregation flush
	go ac.flushAggregations(ctx)
	
	// Start cleanup routine
	go ac.cleanup(ctx)
	
	ac.logger.Info().Int("workers", ac.workers).Msg("Analytics collector started")
}

// TrackEvent tracks an analytics event
func (ac *AnalyticsCollector) TrackEvent(event *Event) error {
	select {
	case ac.buffer <- event:
		return nil
	default:
		return fmt.Errorf("analytics buffer full")
	}
}

// TrackPlaybackStart tracks playback start event
func (ac *AnalyticsCollector) TrackPlaybackStart(streamID, userID, sessionID string, properties map[string]interface{}) {
	event := &Event{
		EventID:    generateEventID(),
		EventType:  EventPlaybackStart,
		Timestamp:  time.Now(),
		StreamID:   streamID,
		UserID:     userID,
		SessionID:  sessionID,
		Properties: properties,
	}
	
	ac.TrackEvent(event)
}

// TrackBuffering tracks buffering events
func (ac *AnalyticsCollector) TrackBuffering(streamID, userID, sessionID string, duration time.Duration) {
	event := &Event{
		EventID:   generateEventID(),
		EventType: EventBufferStart,
		Timestamp: time.Now(),
		StreamID:  streamID,
		UserID:    userID,
		SessionID: sessionID,
		Properties: map[string]interface{}{
			"duration_ms": duration.Milliseconds(),
		},
	}
	
	ac.TrackEvent(event)
}

// TrackQualityChange tracks quality change events
func (ac *AnalyticsCollector) TrackQualityChange(streamID, userID, sessionID string, fromQuality, toQuality string, bitrate int64) {
	event := &Event{
		EventID:   generateEventID(),
		EventType: EventQualityChange,
		Timestamp: time.Now(),
		StreamID:  streamID,
		UserID:    userID,
		SessionID: sessionID,
		Properties: map[string]interface{}{
			"from_quality": fromQuality,
			"to_quality":   toQuality,
			"bitrate":      bitrate,
		},
	}
	
	ac.TrackEvent(event)
}

// TrackError tracks playback errors
func (ac *AnalyticsCollector) TrackError(streamID, userID, sessionID string, errorCode string, errorMessage string) {
	event := &Event{
		EventID:   generateEventID(),
		EventType: EventPlaybackError,
		Timestamp: time.Now(),
		StreamID:  streamID,
		UserID:    userID,
		SessionID: sessionID,
		Properties: map[string]interface{}{
			"error_code":    errorCode,
			"error_message": errorMessage,
		},
	}
	
	ac.TrackEvent(event)
}

// processEvents processes events from the buffer
func (ac *AnalyticsCollector) processEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-ac.buffer:
			// Store event
			if err := ac.store.StoreEvent(ctx, event); err != nil {
				ac.logger.Error().Err(err).Msg("Failed to store event")
				continue
			}
			
			// Update aggregations
			ac.aggregator.ProcessEvent(event)
		}
	}
}

// flushAggregations periodically flushes aggregated metrics
func (ac *AnalyticsCollector) flushAggregations(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ac.flushTicker.C:
			ac.flushMetrics(ctx)
		}
	}
}

// flushMetrics flushes aggregated metrics to storage
func (ac *AnalyticsCollector) flushMetrics(ctx context.Context) {
	metrics := ac.aggregator.GetAggregatedMetrics()
	
	for _, streamMetrics := range metrics.Streams {
		if err := ac.store.StoreMetrics(ctx, &AggregatedMetrics{
			Timestamp: time.Now(),
			Stream:    streamMetrics,
		}); err != nil {
			ac.logger.Error().Err(err).Str("stream_id", streamMetrics.StreamID).Msg("Failed to store stream metrics")
		}
	}
	
	ac.logger.Debug().Int("streams", len(metrics.Streams)).Msg("Flushed aggregated metrics")
}

// cleanup performs periodic cleanup tasks
func (ac *AnalyticsCollector) cleanup(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ac.aggregator.Cleanup()
		}
	}
}

// GetStreamMetrics retrieves metrics for a stream
func (ac *AnalyticsCollector) GetStreamMetrics(ctx context.Context, streamID string, start, end time.Time) (*StreamMetrics, error) {
	return ac.store.GetStreamMetrics(ctx, streamID, start, end)
}

// GetUserMetrics retrieves metrics for a user
func (ac *AnalyticsCollector) GetUserMetrics(ctx context.Context, userID string, start, end time.Time) (*UserMetrics, error) {
	return ac.store.GetUserMetrics(ctx, userID, start, end)
}

// GetRealTimeMetrics retrieves real-time metrics for a stream
func (ac *AnalyticsCollector) GetRealTimeMetrics(streamID string) *RealTimeMetrics {
	return ac.aggregator.GetRealTimeMetrics(streamID)
}

// RealTimeMetrics contains real-time streaming metrics
type RealTimeMetrics struct {
	CurrentViewers    int64         `json:"current_viewers"`
	BufferingViewers  int64         `json:"buffering_viewers"`
	AvgBitrate        int64         `json:"avg_bitrate"`
	AvgLatency        time.Duration `json:"avg_latency"`
	PacketLossRate    float64       `json:"packet_loss_rate"`
	QualityDistribution map[string]int64 `json:"quality_distribution"`
	LastUpdated       time.Time     `json:"last_updated"`
}

// AggregatedMetrics contains aggregated metrics
type AggregatedMetrics struct {
	Timestamp time.Time      `json:"timestamp"`
	Stream    *StreamMetrics `json:"stream,omitempty"`
	User      *UserMetrics   `json:"user,omitempty"`
}

// NewMetricsAggregator creates a new metrics aggregator
func NewMetricsAggregator() *MetricsAggregator {
	return &MetricsAggregator{}
}

// ProcessEvent processes an event for aggregation
func (ma *MetricsAggregator) ProcessEvent(event *Event) {
	// Update stream metrics
	ma.updateStreamMetrics(event)
	
	// Update user metrics
	ma.updateUserMetrics(event)
}

// updateStreamMetrics updates stream-level metrics
func (ma *MetricsAggregator) updateStreamMetrics(event *Event) {
	metricsInterface, _ := ma.streamMetrics.LoadOrStore(event.StreamID, &StreamMetrics{
		StreamID:          event.StreamID,
		QualityMetrics:    &QualityMetrics{QualityDistribution: make(map[string]float64)},
		GeographicMetrics: &GeographicMetrics{
			CountryDistribution: make(map[string]int64),
			CityDistribution:    make(map[string]int64),
			ISPDistribution:     make(map[string]int64),
		},
		DeviceMetrics: &DeviceMetrics{
			DeviceTypes:         make(map[string]int64),
			OSDistribution:      make(map[string]int64),
			BrowserDistribution: make(map[string]int64),
			ConnectionTypes:     make(map[string]int64),
		},
	})
	
	metrics := metricsInterface.(*StreamMetrics)
	
	// Update metrics based on event type
	switch event.EventType {
	case EventPlaybackStart:
		metrics.TotalViews++
	case EventBufferStart:
		metrics.QualityMetrics.BufferingEvents++
	case EventPlaybackError:
		metrics.ErrorRate++
	case EventQualityChange:
		metrics.QualityMetrics.QualityChanges++
	}
	
	// Update geographic distribution
	if event.Country != "" {
		metrics.GeographicMetrics.CountryDistribution[event.Country]++
	}
	if event.City != "" {
		metrics.GeographicMetrics.CityDistribution[event.City]++
	}
}

// updateUserMetrics updates user-level metrics
func (ma *MetricsAggregator) updateUserMetrics(event *Event) {
	metricsInterface, _ := ma.userMetrics.LoadOrStore(event.UserID, &UserMetrics{
		UserID:     event.UserID,
		LastActive: time.Now(),
	})
	
	metrics := metricsInterface.(*UserMetrics)
	metrics.LastActive = event.Timestamp
	
	// Update based on event type
	switch event.EventType {
	case EventPlaybackStart:
		// Track unique streams
		if !contains(metrics.FavoriteStreams, event.StreamID) {
			metrics.StreamsWatched++
		}
	case EventEngagementClick, EventEngagementShare, EventEngagementLike:
		metrics.EngagementScore += 1.0
	}
}

// GetAggregatedMetrics returns current aggregated metrics
func (ma *MetricsAggregator) GetAggregatedMetrics() *AllMetrics {
	allMetrics := &AllMetrics{
		Streams: make(map[string]*StreamMetrics),
		Users:   make(map[string]*UserMetrics),
	}
	
	ma.streamMetrics.Range(func(key, value interface{}) bool {
		streamID := key.(string)
		metrics := value.(*StreamMetrics)
		allMetrics.Streams[streamID] = metrics
		return true
	})
	
	ma.userMetrics.Range(func(key, value interface{}) bool {
		userID := key.(string)
		metrics := value.(*UserMetrics)
		allMetrics.Users[userID] = metrics
		return true
	})
	
	return allMetrics
}

// GetRealTimeMetrics retrieves real-time metrics for a stream
func (ma *MetricsAggregator) GetRealTimeMetrics(streamID string) *RealTimeMetrics {
	metricsInterface, ok := ma.streamMetrics.Load(streamID)
	if !ok {
		return nil
	}
	
	metrics := metricsInterface.(*StreamMetrics)
	
	return &RealTimeMetrics{
		CurrentViewers:   metrics.PeakConcurrent, // This would be tracked separately in production
		AvgBitrate:       metrics.QualityMetrics.AvgBitrate,
		PacketLossRate:   0, // Would be calculated from recent events
		LastUpdated:      time.Now(),
	}
}

// Cleanup removes old metrics data
func (ma *MetricsAggregator) Cleanup() {
	// Remove metrics older than retention period
	// This is a simplified version
	ma.streamMetrics = sync.Map{}
	ma.userMetrics = sync.Map{}
}

// AllMetrics contains all aggregated metrics
type AllMetrics struct {
	Streams map[string]*StreamMetrics
	Users   map[string]*UserMetrics
}

// Helper functions

func generateEventID() string {
	return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}