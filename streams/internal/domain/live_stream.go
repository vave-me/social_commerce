package domain

import (
	"fmt"
	"math"
	"middleman/internal/ddd"
	"middleman/internal/es"
	"sync"
	"time"

	"github.com/stackus/errors"
)

const LiveStreamAggregate = "streams.LiveStream"

var (
	ErrStreamNotLive            = errors.Wrap(errors.ErrBadRequest, "stream is not live")
	ErrStreamAlreadyLive        = errors.Wrap(errors.ErrBadRequest, "stream is already live")
	ErrInvalidStreamingProtocol = errors.Wrap(errors.ErrBadRequest, "invalid streaming protocol")
	ErrInvalidBitrate           = errors.Wrap(errors.ErrBadRequest, "invalid bitrate configuration")
	ErrMaxConcurrentViewers     = errors.Wrap(errors.ErrBadRequest, "maximum concurrent viewers reached")
	ErrStreamingServerError     = errors.Wrap(errors.ErrInternalServerError, "streaming server error")
	ErrInvalidDRMConfig         = errors.Wrap(errors.ErrBadRequest, "invalid DRM configuration")
	ErrGeoBlocked               = errors.Wrap(errors.ErrForbidden, "content is geo-blocked in your region")
)

// Additional streaming protocol constants (StreamingProtocol type is defined in events.go)
const (
	ProtocolHLS    StreamingProtocol = "HLS"    // HTTP Live Streaming (Apple)
	ProtocolDASH   StreamingProtocol = "DASH"   // Dynamic Adaptive Streaming over HTTP
	ProtocolWebRTC StreamingProtocol = "WebRTC" // For ultra-low latency
	ProtocolRTMP   StreamingProtocol = "RTMP"   // Real-Time Messaging Protocol (input)
	ProtocolSRT    StreamingProtocol = "SRT"    // Secure Reliable Transport
)

// LiveStreamStatus represents the current status of a live stream
type LiveStreamStatus string

const (
	LiveStreamStatusScheduled LiveStreamStatus = "scheduled"
	LiveStreamStatusStarting  LiveStreamStatus = "starting"
	LiveStreamStatusLive      LiveStreamStatus = "live"
	LiveStreamStatusEnding    LiveStreamStatus = "ending"
	LiveStreamStatusEnded     LiveStreamStatus = "ended"
	LiveStreamStatusError     LiveStreamStatus = "error"
	LiveStreamStatusCancelled LiveStreamStatus = "cancelled"
)

// StreamingQualityProfile represents different quality profiles for adaptive streaming
type StreamingQualityProfile struct {
	Name       string
	Resolution string // e.g., "1920x1080"
	Bitrate    int    // in kbps
	Framerate  int    // fps
	Codec      string // e.g., "h264", "h265"
}

// CDNEndpointConfig extends the base CDNEndpoint with additional fields
type CDNEndpointConfig struct {
	CDNEndpoint
	EdgeNodes []string // List of edge node URLs
	Active    bool
}

// DRMConfig represents Digital Rights Management configuration
type DRMConfig struct {
	Provider       string // e.g., "Widevine", "FairPlay", "PlayReady"
	LicenseURL     string
	CertificateURL string
	Headers        map[string]string
	Enabled        bool
}

// LiveStreamStatistics tracks real-time statistics
type LiveStreamStatistics struct {
	CurrentViewers     int64
	PeakViewers        int64
	TotalViews         int64
	TotalUniqueViewers int64 // Added for compatibility
	AverageDuration    int64 // in seconds
	BufferingEvents    int64
	BitrateChanges     int64
	ErrorCount         int64
	BandwidthConsumed  int64 // in MB
	LastUpdated        time.Time
}

// Type aliases for compatibility
type StreamQualityProfile = StreamingQualityProfile
type StreamStatistics = LiveStreamStatistics

// GeoRestriction represents geographical restrictions for content
type GeoRestriction struct {
	Type        string   // "allow" or "deny"
	Countries   []string // ISO country codes
	CountryCode string   // Single country code for compatibility
	Allowed     bool     // Whether access is allowed
}

// CameraAngle represents different camera angles for multi-angle streaming
type CameraAngle struct {
	ID          string
	Name        string
	StreamURL   string
	IsDefault   bool
	AngleID     string // Alias for ID
	AngleName   string // Alias for Name
	Description string // Description of the camera angle
}

// Money represents a monetary value with currency
type Money struct {
	Amount   int64  // in smallest currency unit (e.g., cents)
	Currency string // ISO currency code
}

// AdBreak represents an ad break configuration
type AdBreak struct {
	ID       string
	Time     int64  // seconds from start
	Duration int    // seconds
	Type     string // "pre-roll", "mid-roll", "post-roll"
}

// QualityMetrics tracks quality-related metrics
type QualityMetrics struct {
	AverageBitrate   int64
	DroppedFrames    int64
	BufferUnderruns  int64
	StartupTime      int64 // milliseconds
	RebufferingRatio float64
	LastUpdated      time.Time
}

// ViewerSession represents an individual viewer session
type ViewerSession struct {
	SessionID       string
	UserID          string
	StartTime       time.Time
	EndTime         *time.Time
	Duration        int64 // seconds
	Quality         string
	BufferEvents    int
	Location        string
	QualityChanges  int
	BufferingEvents int
}

// LiveStreamV1 represents version 1 of the LiveStream snapshot
type LiveStreamV1 struct {
	// Basic Information
	Title        string
	Description  string
	EventType    string // "football_match", "basketball_game", etc.
	Status       LiveStreamStatus
	UserSellerID string // ID of the user/seller who owns the stream
	CategoryID   string // Category ID for stream classification

	// Match Information (for sports events)
	HomeTeam    string
	AwayTeam    string
	Competition string // e.g., "Premier League", "Champions League"
	Season      string // e.g., "2023/24"
	MatchDay    int
	Stadium     string

	// Timing
	ScheduledStartTime time.Time
	ActualStartTime    *time.Time
	ScheduledEndTime   time.Time
	ActualEndTime      *time.Time
	PreShowDuration    time.Duration
	PostShowDuration   time.Duration

	// Streaming Configuration
	StreamingProtocols []StreamingProtocol
	QualityProfiles    []StreamQualityProfile
	AdaptiveBitrate    bool
	LowLatencyMode     bool
	DVREnabled         bool
	DVRWindowMinutes   int

	// CDN Configuration
	CDNEndpoints    map[string]CDNEndpoint // CDN name -> endpoint
	PrimaryCDN      string
	FailoverEnabled bool

	// Security & DRM
	DRMConfigs          map[string]DRMConfig // DRM type -> config
	RequiresDRM         bool
	TokenAuthentication bool
	GeoRestrictions     []GeoRestriction

	// Ingest Configuration
	IngestProtocol  string // RTMP, SRT, etc.
	IngestURL       string
	BackupIngestURL string
	StreamKey       string

	// Output URLs
	ManifestURLs    map[string]string // protocol -> URL
	PreviewImageURL string
	ThumbnailURL    string

	// Interactive Features
	ChatEnabled        bool
	PollsEnabled       bool
	BettingIntegration bool
	StatsOverlay       bool
	MultiAngleViews    []CameraAngle

	// Monetization
	RequiresSubscription bool
	SubscriptionTiers    []string
	PPVPrice             *Money
	AdInsertionEnabled   bool
	MidrollAdBreaks      []AdBreak

	// Analytics & Metrics
	Statistics           StreamStatistics
	QualityMetrics       QualityMetrics
	ViewerSessions       []ViewerSession
	MaxConcurrentViewers int

	// Technical Details
	MaxBitrate       int // in kbps
	BufferSize       int // in seconds
	ChunkDuration    int // in seconds
	KeyFrameInterval int // in seconds

	// Recording
	RecordingEnabled bool
	RecordingURL     string
	RecordingFormat  string // "mp4", "ts", etc.

	// Metadata
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SnapshotName implements es.Snapshot
func (s LiveStreamV1) SnapshotName() string {
	return "LiveStreamV1"
}

// LiveStream represents a live streaming event (e.g., football match)
type LiveStream struct {
	es.Aggregate

	// Basic Information
	Title        string
	Description  string
	EventType    string // "football_match", "basketball_game", etc.
	Status       LiveStreamStatus
	UserSellerID string // ID of the user/seller who owns the stream
	CategoryID   string // Category ID for stream classification

	// Match Information (for sports events)
	HomeTeam    string
	AwayTeam    string
	Competition string // e.g., "Premier League", "Champions League"
	Season      string
	MatchDay    int
	Stadium     string

	// Scheduling
	ScheduledStartTime time.Time
	ActualStartTime    time.Time
	ScheduledEndTime   time.Time
	ActualEndTime      time.Time
	PreShowDuration    int // minutes before match
	PostShowDuration   int // minutes after match

	// Streaming Configuration
	StreamingProtocols []StreamingProtocol
	QualityProfiles    []StreamingQualityProfile
	AdaptiveBitrate    bool
	LowLatencyMode     bool // For near real-time streaming
	DVREnabled         bool // Allow rewinding during live stream
	DVRWindowMinutes   int  // How far back users can rewind

	// CDN Configuration
	CDNEndpoints    []CDNEndpointConfig
	PrimaryCDN      string
	FailoverEnabled bool

	// DRM and Security
	DRMConfigs          map[string]DRMConfig // Provider -> Config
	RequiresDRM         bool
	TokenAuthentication bool
	GeoRestrictions     []string // List of allowed country codes
	DRMKeyID            string   // Content key ID for DRM

	// Ingestion Settings
	IngestProtocol  StreamingProtocol
	IngestURL       string
	BackupIngestURL string
	StreamKey       string

	// Playback URLs
	ManifestURLs    map[StreamingProtocol]string // Protocol -> URL
	PreviewImageURL string
	ThumbnailURL    string

	// Interactive Features
	ChatEnabled        bool
	PollsEnabled       bool
	BettingIntegration bool
	StatsOverlay       bool
	MultiAngleViews    bool

	// Monetization
	RequiresSubscription bool
	SubscriptionTiers    []string
	PPVPrice             int64 // Pay-per-view price in cents
	AdInsertionEnabled   bool
	MidrollAdBreaks      []int // Timestamps for ad breaks

	// Analytics and Monitoring
	Statistics       LiveStreamStatistics
	QualityMetrics   map[string]float64       // Metric name -> value
	ViewerSessions   map[string]ViewerSession // SessionID -> Session
	viewerSessionsMu sync.RWMutex             // Protects concurrent access to ViewerSessions

	// Technical Metadata
	MaxConcurrentViewers int
	MaxBitrate           int // in kbps
	BufferSize           int // in seconds
	ChunkDuration        int // in seconds (for HLS/DASH)
	KeyFrameInterval     int // in seconds

	// Recording
	RecordingEnabled bool
	RecordingURL     string
	RecordingFormat  string // "mp4", "ts"

	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ClientInfo contains viewer client information
type ClientInfo struct {
	UserAgent     string
	IP            string
	Country       string
	City          string
	ISP           string
	DeviceType    string // "mobile", "desktop", "tv", "tablet"
	OS            string
	Browser       string
	PlayerVersion string
	Device        string // Alias for DeviceType
	Resolution    string // Display resolution
}

var _ interface {
	es.EventApplier
	es.Snapshotter
} = (*LiveStream)(nil)

func NewLiveStream(id string) *LiveStream {
	return &LiveStream{
		Aggregate:          es.NewAggregate(id, LiveStreamAggregate),
		StreamingProtocols: []StreamingProtocol{},
		QualityProfiles:    []StreamingQualityProfile{},
		CDNEndpoints:       []CDNEndpointConfig{},
		DRMConfigs:         make(map[string]DRMConfig),
		ManifestURLs:       make(map[StreamingProtocol]string),
		ViewerSessions:     make(map[string]ViewerSession),
		QualityMetrics:     make(map[string]float64),
		Statistics:         LiveStreamStatistics{},
	}
}

// Key implements registry.Registerable
func (LiveStream) Key() string { return LiveStreamAggregate }

// InitLiveStream initializes a new live stream for a sports event
func (ls *LiveStream) InitLiveStream(
	userID, title, description, eventType string,
	homeTeam, awayTeam, competition, season string,
	matchDay int, stadium string,
	scheduledStart, scheduledEnd time.Time,
) (ddd.Event, error) {
	if title == "" {
		return nil, errors.Wrap(errors.ErrBadRequest, "stream title cannot be blank")
	}
	if scheduledStart.After(scheduledEnd) {
		return nil, errors.Wrap(errors.ErrBadRequest, "invalid schedule times")
	}

	// Set the UserSellerID on the aggregate
	ls.UserSellerID = userID

	eventPayload := &LiveStreamCreated{
		StreamID:    ls.ID(),
		Title:       title,
		HomeTeam:    homeTeam,
		AwayTeam:    awayTeam,
		Competition: competition,
		Stadium:     stadium,
		UserID:      userID,
		ScheduledStartTime: scheduledStart,
	}
	ls.AddEvent(LiveStreamCreatedEvent, eventPayload)
	return ddd.NewEvent(LiveStreamCreatedEvent, eventPayload), nil
}

// ConfigureStreaming sets up the streaming configuration
func (ls *LiveStream) ConfigureStreaming(
	protocols []StreamingProtocol,
	qualityProfiles []StreamingQualityProfile,
	adaptiveBitrate, lowLatency, dvrEnabled bool,
	dvrWindow int,
) (ddd.Event, error) {
	if len(protocols) == 0 {
		return nil, ErrInvalidStreamingProtocol
	}
	if len(qualityProfiles) == 0 {
		return nil, ErrInvalidBitrate
	}

	// Convert protocols and quality profiles to strings for the event
	var protocolStrings []string
	for _, p := range protocols {
		protocolStrings = append(protocolStrings, string(p))
	}

	var qualityStrings []string
	for _, q := range qualityProfiles {
		qualityStrings = append(qualityStrings, q.Name)
	}

	ls.AddEvent(LiveStreamConfiguredEvent, &LiveStreamConfigured{
		StreamID:           ls.ID(),
		StreamingProtocols: protocolStrings,
		QualityProfiles:    qualityStrings,
		AdaptiveBitrate:    adaptiveBitrate,
		LowLatencyMode:     lowLatency,
	})
	return ddd.NewEvent(LiveStreamConfiguredEvent, ls), nil
}

// AddCDNEndpoint adds a single CDN endpoint
func (ls *LiveStream) AddCDNEndpoint(endpoint CDNEndpoint) (ddd.Event, error) {
	if ls.CDNEndpoints == nil {
		ls.CDNEndpoints = []CDNEndpointConfig{}
	}
	// Convert CDNEndpoint to CDNEndpointConfig
	endpointConfig := CDNEndpointConfig{
		CDNEndpoint: endpoint,
		EdgeNodes:   []string{},
		Active:      true,
	}
	// Check if provider already exists and update it
	found := false
	for i, ep := range ls.CDNEndpoints {
		if ep.Provider == endpoint.Provider {
			ls.CDNEndpoints[i] = endpointConfig
			found = true
			break
		}
	}
	if !found {
		ls.CDNEndpoints = append(ls.CDNEndpoints, endpointConfig)
	}
	return nil, nil
}

// ConfigureCDN sets up CDN endpoints (simplified for now)
func (ls *LiveStream) ConfigureCDN(
	endpoints []CDNEndpointConfig,
	primaryCDN string,
	failoverEnabled bool,
) (ddd.Event, error) {
	if len(endpoints) == 0 {
		return nil, errors.Wrap(errors.ErrBadRequest, "at least one CDN endpoint required")
	}

	// Verify primary CDN exists in endpoints
	found := false
	for _, ep := range endpoints {
		if ep.Provider == primaryCDN {
			found = true
			break
		}
	}
	if !found {
		return nil, errors.Wrap(errors.ErrBadRequest, "primary CDN not found in endpoints")
	}
	// Simplified - just store the configuration without event
	ls.CDNEndpoints = endpoints
	ls.PrimaryCDN = primaryCDN
	ls.FailoverEnabled = failoverEnabled
	return nil, nil
}

// ConfigureDRM sets up Digital Rights Management (simplified for now)
func (ls *LiveStream) ConfigureDRM(configs map[string]DRMConfig, required bool) (ddd.Event, error) {
	if required && len(configs) == 0 {
		return nil, ErrInvalidDRMConfig
	}
	// Simplified - just store the configuration without event
	ls.DRMConfigs = configs
	ls.RequiresDRM = required
	return nil, nil
}

// SetIngestionConfig configures the stream ingestion (simplified for now)
func (ls *LiveStream) SetIngestionConfig(
	protocol StreamingProtocol,
	ingestURL, backupURL, streamKey string,
) (ddd.Event, error) {
	if ingestURL == "" || streamKey == "" {
		return nil, errors.Wrap(errors.ErrBadRequest, "invalid ingestion configuration")
	}
	// Simplified - just store the configuration without event
	ls.IngestProtocol = protocol
	ls.IngestURL = ingestURL
	ls.BackupIngestURL = backupURL
	ls.StreamKey = streamKey
	return nil, nil
}

// StartStream transitions the stream to live status
func (ls *LiveStream) StartStream() (ddd.Event, error) {
	if ls.Status == LiveStreamStatusLive {
		return nil, ErrStreamAlreadyLive
	}
	if ls.Status != LiveStreamStatusScheduled && ls.Status != LiveStreamStatusStarting {
		return nil, errors.Wrap(errors.ErrBadRequest, "stream cannot be started from current status")
	}

	ls.AddEvent(LiveStreamStartedEvent, &LiveStreamStarted{
		StreamID: ls.ID(),
		UserID:   ls.UserSellerID,
	})
	return ddd.NewEvent(LiveStreamStartedEvent, ls), nil
}

// EndStream transitions the stream to ended status
func (ls *LiveStream) EndStream() (ddd.Event, error) {
	if ls.Status != LiveStreamStatusLive {
		return nil, ErrStreamNotLive
	}

	duration := int64(0)
	if !ls.ActualStartTime.IsZero() {
		duration = int64(time.Since(ls.ActualStartTime).Seconds())
	}

	ls.AddEvent(LiveStreamStoppedEvent, &LiveStreamStopped{
		StreamID:       ls.ID(),
		UserID:         ls.UserSellerID,
		StoppedAt:      time.Now(),
		Duration:       time.Duration(duration) * time.Second,
		TotalViewers:   int(ls.Statistics.TotalUniqueViewers),
		PeakViewers:    int(ls.Statistics.PeakViewers),
		AverageQuality: "1080p", // Default quality
	})
	return ddd.NewEvent(LiveStreamStoppedEvent, ls), nil
}

// AddViewer adds a new viewer to the stream (compatibility method)
func (ls *LiveStream) AddViewer(viewerID, sessionID, country, device, resolution string) (ddd.Event, error) {
	clientInfo := ClientInfo{
		UserAgent:  device,
		IP:         "", // Not provided in this method signature
		Country:    country,
		Device:     device,
		Resolution: resolution,
	}
	return ls.AddViewerSession(sessionID, viewerID, clientInfo, "")
}

// AddViewerSession records a new viewer joining the stream
func (ls *LiveStream) AddViewerSession(
	sessionID, userID string,
	clientInfo ClientInfo,
	cdnNode string,
) (ddd.Event, error) {
	if ls.Status != LiveStreamStatusLive {
		return nil, ErrStreamNotLive
	}
	if ls.MaxConcurrentViewers > 0 && int(ls.Statistics.CurrentViewers) >= ls.MaxConcurrentViewers {
		return nil, ErrMaxConcurrentViewers
	}

	// Update viewer count
	ls.Statistics.CurrentViewers++

	ls.AddEvent(ViewerJoinedEvent, &ViewerJoined{
		StreamID:    ls.ID(),
		ViewerID:    userID,
		SessionID:   sessionID,
		ViewerCount: int(ls.Statistics.CurrentViewers),
	})
	return ddd.NewEvent(ViewerJoinedEvent, ls), nil
}

// RemoveViewer removes a viewer from the stream (compatibility method)
func (ls *LiveStream) RemoveViewer(sessionID string) (ddd.Event, error) {
	return ls.RemoveViewerSession(sessionID)
}

// UpdateHealth updates the stream health metrics
func (ls *LiveStream) UpdateHealth(health StreamHealth) (ddd.Event, error) {
	if ls.Status != LiveStreamStatusLive {
		return nil, ErrStreamNotLive
	}

	// Initialize quality metrics map if nil
	if ls.QualityMetrics == nil {
		ls.QualityMetrics = make(map[string]float64)
	}

	// Update quality metrics based on health
	ls.QualityMetrics["average_bitrate"] = float64(health.BitrateKbps)
	ls.QualityMetrics["frame_rate"] = float64(health.FrameRate)
	ls.QualityMetrics["dropped_frames"] = float64(health.DroppedFrames)
	ls.QualityMetrics["packet_loss"] = health.PacketLoss
	ls.QualityMetrics["latency"] = float64(health.Latency)
	ls.QualityMetrics["cpu_usage"] = health.CPUUsage
	ls.QualityMetrics["memory_usage"] = health.MemoryUsage
	ls.QualityMetrics["network_bandwidth"] = float64(health.NetworkBandwidth)

	// Create and add event
	event := ddd.NewEvent("streams.HealthUpdated", health)
	ls.AddEvent("streams.HealthUpdated", health)

	return event, nil
}

// RemoveViewerSession records a viewer leaving the stream
func (ls *LiveStream) RemoveViewerSession(sessionID string) (ddd.Event, error) {
	ls.viewerSessionsMu.RLock()
	session, exists := ls.ViewerSessions[sessionID]
	ls.viewerSessionsMu.RUnlock()

	if !exists {
		return nil, errors.Wrap(errors.ErrNotFound, "viewer session not found")
	}

	duration := int64(time.Since(session.StartTime).Seconds())

	// Update viewer count
	if ls.Statistics.CurrentViewers > 0 {
		ls.Statistics.CurrentViewers--
	}

	ls.AddEvent(ViewerLeftEvent, &ViewerLeft{
		StreamID:       ls.ID(),
		ViewerID:       session.UserID,
		SessionID:      sessionID,
		ViewerCount:    int(ls.Statistics.CurrentViewers),
		LeftAt:         time.Now(),
		WatchDuration:  time.Duration(duration) * time.Second,
		AverageQuality: "1080p", // Default quality
	})
	return ddd.NewEvent(ViewerLeftEvent, ls), nil
}

// UpdateStatistics updates the stream statistics (simplified for now)
func (ls *LiveStream) UpdateStatistics(stats LiveStreamStatistics) (ddd.Event, error) {
	// Simplified - just update the statistics without event
	ls.Statistics = stats
	ls.Statistics.LastUpdated = time.Now()
	return nil, nil
}

// RecordQualityMetric records a quality metric for monitoring (simplified for now)
func (ls *LiveStream) RecordQualityMetric(metric string, value float64) (ddd.Event, error) {
	// Simplified - just store the metric without event
	if ls.QualityMetrics == nil {
		ls.QualityMetrics = make(map[string]float64)
	}
	ls.QualityMetrics[metric] = value
	return nil, nil
}

// SetManifestURL sets the manifest URL for a specific protocol (simplified for now)
func (ls *LiveStream) SetManifestURL(protocol StreamingProtocol, url string) (ddd.Event, error) {
	if url == "" {
		return nil, errors.Wrap(errors.ErrBadRequest, "manifest URL cannot be empty")
	}
	// Simplified - just store the URL without event
	if ls.ManifestURLs == nil {
		ls.ManifestURLs = make(map[StreamingProtocol]string)
	}
	ls.ManifestURLs[protocol] = url
	return nil, nil
}

// EnableRecording enables stream recording (simplified for now)
func (ls *LiveStream) EnableRecording(url, format string) (ddd.Event, error) {
	if ls.Status != LiveStreamStatusScheduled && ls.Status != LiveStreamStatusStarting {
		return nil, errors.Wrap(errors.ErrBadRequest, "recording must be enabled before stream starts")
	}
	// Simplified - just store the recording configuration without event
	ls.RecordingEnabled = true
	ls.RecordingURL = url
	ls.RecordingFormat = format
	return nil, nil
}

// ApplyEvent implements es.EventApplier
func (ls *LiveStream) ApplyEvent(event ddd.Event) error {
	switch e := event.Payload().(type) {
	case *LiveStreamCreated:
		// Validate required fields
		if e.Title == "" {
			return errors.Wrap(errors.ErrBadRequest, "title cannot be empty")
		}
		if e.ScheduledStartTime.IsZero() {
			return errors.Wrap(errors.ErrBadRequest, "scheduled start time must be set")
		}

		ls.Title = e.Title
		ls.HomeTeam = e.HomeTeam
		ls.AwayTeam = e.AwayTeam
		ls.Competition = e.Competition
		ls.Stadium = e.Stadium
		ls.UserSellerID = e.UserID
		ls.ScheduledStartTime = e.ScheduledStartTime
		// Set default values for fields not in event
		ls.Status = LiveStreamStatusScheduled
		ls.CreatedAt = event.OccurredAt()
		ls.UpdatedAt = event.OccurredAt()
		// Default scheduled end time to 2 hours after start
		ls.ScheduledEndTime = e.ScheduledStartTime.Add(2 * time.Hour)

	case *LiveStreamConfigured:
		// Handle streaming configuration
		ls.AdaptiveBitrate = e.AdaptiveBitrate
		ls.LowLatencyMode = e.LowLatencyMode
		ls.UpdatedAt = event.OccurredAt()

	case *LiveStreamStarted:
		ls.Status = LiveStreamStatusLive
		ls.ActualStartTime = event.OccurredAt()
		ls.UpdatedAt = event.OccurredAt()

	case *LiveStreamStopped:
		ls.Status = LiveStreamStatusEnded
		ls.ActualEndTime = event.OccurredAt()
		ls.UpdatedAt = event.OccurredAt()

	case *ViewerJoined:
		// Validate viewer join event
		if e.SessionID == "" {
			return errors.Wrap(errors.ErrBadRequest, "session ID cannot be empty")
		}
		if e.ViewerID == "" {
			return errors.Wrap(errors.ErrBadRequest, "viewer ID cannot be empty")
		}

		ls.viewerSessionsMu.Lock()
		// Check if session already exists to prevent duplicate joins
		if _, exists := ls.ViewerSessions[e.SessionID]; exists {
			ls.viewerSessionsMu.Unlock()
			return errors.Wrap(errors.ErrBadRequest, "viewer session already exists")
		}

		ls.ViewerSessions[e.SessionID] = ViewerSession{
			SessionID: e.SessionID,
			UserID:    e.ViewerID,
			StartTime: event.OccurredAt(),
		}
		ls.viewerSessionsMu.Unlock()

		// Update viewer count from event
		ls.Statistics.CurrentViewers = int64(e.ViewerCount)
		ls.Statistics.TotalViews++
		if ls.Statistics.CurrentViewers > ls.Statistics.PeakViewers {
			ls.Statistics.PeakViewers = ls.Statistics.CurrentViewers
		}
		ls.UpdatedAt = event.OccurredAt()

	case *ViewerLeft:
		// Validate viewer left event
		if e.SessionID == "" {
			return errors.Wrap(errors.ErrBadRequest, "session ID cannot be empty")
		}

		ls.viewerSessionsMu.Lock()
		// Check if session exists before deleting
		if _, exists := ls.ViewerSessions[e.SessionID]; exists {
			delete(ls.ViewerSessions, e.SessionID)
		}
		ls.viewerSessionsMu.Unlock()

		// Update viewer count from event
		ls.Statistics.CurrentViewers = int64(e.ViewerCount)
		ls.UpdatedAt = event.OccurredAt()

	default:
		return errors.ErrInternal.Msgf(
			"%T received the event %s with unexpected payload %T",
			ls, event.EventName(), e)
	}
	return nil
}

// ToSnapshot implements es.Snapshotter
func (ls LiveStream) ToSnapshot() es.Snapshot {
	var actualStartTime, actualEndTime *time.Time

	if !ls.ActualStartTime.IsZero() {
		actualStartTime = &ls.ActualStartTime
	}
	if !ls.ActualEndTime.IsZero() {
		actualEndTime = &ls.ActualEndTime
	}

	return LiveStreamV1{
		Title:              ls.Title,
		Description:        ls.Description,
		EventType:          ls.EventType,
		Status:             ls.Status,
		UserSellerID:       ls.UserSellerID,
		CategoryID:         ls.CategoryID,
		HomeTeam:           ls.HomeTeam,
		AwayTeam:           ls.AwayTeam,
		Competition:        ls.Competition,
		Season:             ls.Season,
		MatchDay:           ls.MatchDay,
		Stadium:            ls.Stadium,
		ScheduledStartTime: ls.ScheduledStartTime,
		ActualStartTime:    actualStartTime,
		ScheduledEndTime:   ls.ScheduledEndTime,
		ActualEndTime:      actualEndTime,
		PreShowDuration:    time.Duration(ls.PreShowDuration) * time.Minute,
		PostShowDuration:   time.Duration(ls.PostShowDuration) * time.Minute,
		StreamingProtocols: ls.StreamingProtocols,
		QualityProfiles:    ls.QualityProfiles,
		AdaptiveBitrate:    ls.AdaptiveBitrate,
		LowLatencyMode:     ls.LowLatencyMode,
		DVREnabled:         ls.DVREnabled,
		DVRWindowMinutes:   ls.DVRWindowMinutes,
		// Convert CDNEndpoints from slice to map
		CDNEndpoints:        convertCDNEndpointsToMap(ls.CDNEndpoints),
		PrimaryCDN:          ls.PrimaryCDN,
		FailoverEnabled:     ls.FailoverEnabled,
		DRMConfigs:          ls.DRMConfigs,
		RequiresDRM:         ls.RequiresDRM,
		TokenAuthentication: ls.TokenAuthentication,
		// Convert GeoRestrictions from []string to []GeoRestriction
		GeoRestrictions: convertGeoRestrictions(ls.GeoRestrictions),
		IngestProtocol:  string(ls.IngestProtocol),
		IngestURL:       ls.IngestURL,
		BackupIngestURL: ls.BackupIngestURL,
		StreamKey:       ls.StreamKey,
		// Convert ManifestURLs from map[StreamingProtocol]string to map[string]string
		ManifestURLs:       convertManifestURLs(ls.ManifestURLs),
		PreviewImageURL:    ls.PreviewImageURL,
		ThumbnailURL:       ls.ThumbnailURL,
		ChatEnabled:        ls.ChatEnabled,
		PollsEnabled:       ls.PollsEnabled,
		BettingIntegration: ls.BettingIntegration,
		StatsOverlay:       ls.StatsOverlay,
		// Convert MultiAngleViews from bool to []CameraAngle
		MultiAngleViews:      convertMultiAngleViews(ls.MultiAngleViews),
		RequiresSubscription: ls.RequiresSubscription,
		SubscriptionTiers:    ls.SubscriptionTiers,
		PPVPrice:             convertToMoney(ls.PPVPrice),
		AdInsertionEnabled:   ls.AdInsertionEnabled,
		MidrollAdBreaks:      convertToAdBreaks(ls.MidrollAdBreaks),
		Statistics:           ls.Statistics,
		QualityMetrics:       convertMapToQualityMetrics(ls.QualityMetrics),
		ViewerSessions:       ls.getViewerSessionsList(),
		MaxConcurrentViewers: ls.MaxConcurrentViewers,
		MaxBitrate:           ls.MaxBitrate,
		BufferSize:           ls.BufferSize,
		ChunkDuration:        ls.ChunkDuration,
		KeyFrameInterval:     ls.KeyFrameInterval,
		RecordingEnabled:     ls.RecordingEnabled,
		RecordingURL:         ls.RecordingURL,
		RecordingFormat:      ls.RecordingFormat,
		CreatedAt:            ls.CreatedAt,
		UpdatedAt:            ls.UpdatedAt,
	}
}

// ApplySnapshot implements es.Snapshotter
func (ls *LiveStream) ApplySnapshot(snapshot es.Snapshot) error {
	switch ss := snapshot.(type) {
	case *LiveStreamV1:
		ls.Title = ss.Title
		ls.Description = ss.Description
		ls.EventType = ss.EventType
		ls.Status = ss.Status
		ls.UserSellerID = ss.UserSellerID
		ls.CategoryID = ss.CategoryID
		ls.HomeTeam = ss.HomeTeam
		ls.AwayTeam = ss.AwayTeam
		ls.Competition = ss.Competition
		ls.Season = ss.Season
		ls.MatchDay = ss.MatchDay
		ls.Stadium = ss.Stadium
		ls.ScheduledStartTime = ss.ScheduledStartTime
		if ss.ActualStartTime != nil {
			ls.ActualStartTime = *ss.ActualStartTime
		}
		ls.ScheduledEndTime = ss.ScheduledEndTime
		if ss.ActualEndTime != nil {
			ls.ActualEndTime = *ss.ActualEndTime
		}
		ls.PreShowDuration = int(ss.PreShowDuration / time.Minute)
		ls.PostShowDuration = int(ss.PostShowDuration / time.Minute)
		ls.StreamingProtocols = ss.StreamingProtocols
		ls.QualityProfiles = ss.QualityProfiles
		ls.AdaptiveBitrate = ss.AdaptiveBitrate
		ls.LowLatencyMode = ss.LowLatencyMode
		ls.DVREnabled = ss.DVREnabled
		ls.DVRWindowMinutes = ss.DVRWindowMinutes
		// Convert CDNEndpoints from map to slice
		ls.CDNEndpoints = make([]CDNEndpointConfig, 0, len(ss.CDNEndpoints))
		for _, endpoint := range ss.CDNEndpoints {
			// Convert CDNEndpoint to CDNEndpointConfig
			ls.CDNEndpoints = append(ls.CDNEndpoints, CDNEndpointConfig{
				CDNEndpoint: endpoint,
				EdgeNodes:   []string{},
				Active:      true,
			})
		}
		ls.PrimaryCDN = ss.PrimaryCDN
		ls.FailoverEnabled = ss.FailoverEnabled
		ls.DRMConfigs = ss.DRMConfigs
		ls.RequiresDRM = ss.RequiresDRM
		ls.TokenAuthentication = ss.TokenAuthentication
		// Convert GeoRestrictions from []GeoRestriction to []string
		ls.GeoRestrictions = make([]string, 0, len(ss.GeoRestrictions))
		for _, restriction := range ss.GeoRestrictions {
			ls.GeoRestrictions = append(ls.GeoRestrictions, restriction.CountryCode)
		}
		ls.IngestProtocol = StreamingProtocol(ss.IngestProtocol)
		ls.IngestURL = ss.IngestURL
		ls.BackupIngestURL = ss.BackupIngestURL
		ls.StreamKey = ss.StreamKey
		// Convert ManifestURLs from map[string]string to map[StreamingProtocol]string
		ls.ManifestURLs = make(map[StreamingProtocol]string)
		for protocol, url := range ss.ManifestURLs {
			ls.ManifestURLs[StreamingProtocol(protocol)] = url
		}
		ls.PreviewImageURL = ss.PreviewImageURL
		ls.ThumbnailURL = ss.ThumbnailURL
		ls.ChatEnabled = ss.ChatEnabled
		ls.PollsEnabled = ss.PollsEnabled
		ls.BettingIntegration = ss.BettingIntegration
		ls.StatsOverlay = ss.StatsOverlay
		// MultiAngleViews is bool in LiveStream but []CameraAngle in snapshot
		ls.MultiAngleViews = len(ss.MultiAngleViews) > 0
		ls.RequiresSubscription = ss.RequiresSubscription
		ls.SubscriptionTiers = ss.SubscriptionTiers
		ls.PPVPrice = convertFromMoney(ss.PPVPrice)
		ls.AdInsertionEnabled = ss.AdInsertionEnabled
		ls.MidrollAdBreaks = convertFromAdBreaks(ss.MidrollAdBreaks)
		ls.Statistics = ss.Statistics
		ls.QualityMetrics = convertQualityMetricsToMap(ss.QualityMetrics)
		ls.setViewerSessionsFromList(ss.ViewerSessions)
		ls.MaxConcurrentViewers = ss.MaxConcurrentViewers
		ls.MaxBitrate = ss.MaxBitrate
		ls.BufferSize = ss.BufferSize
		ls.ChunkDuration = ss.ChunkDuration
		ls.KeyFrameInterval = ss.KeyFrameInterval
		ls.RecordingEnabled = ss.RecordingEnabled
		ls.RecordingURL = ss.RecordingURL
		ls.RecordingFormat = ss.RecordingFormat
		ls.CreatedAt = ss.CreatedAt
		ls.UpdatedAt = ss.UpdatedAt

	default:
		return errors.ErrInternal.Msgf(
			"%T received the unexpected snapshot %T", ls, snapshot)
	}
	return nil
}

// HasAccess checks if a user has access to the stream
func (ls *LiveStream) HasAccess(userID string, userTiers []string) bool {
	// Free streams
	if !ls.RequiresSubscription && ls.PPVPrice == 0 {
		return true
	}

	// Check subscription tiers
	if ls.RequiresSubscription {
		for _, required := range ls.SubscriptionTiers {
			for _, userTier := range userTiers {
				if required == userTier {
					return true
				}
			}
		}
	}

	// PPV would need separate purchase check
	return false
}

// IsGeoBlocked checks if the stream is blocked in a country
func (ls *LiveStream) IsGeoBlocked(countryCode string) bool {
	if len(ls.GeoRestrictions) == 0 {
		return false // No restrictions
	}

	for _, allowed := range ls.GeoRestrictions {
		if allowed == countryCode {
			return false
		}
	}
	return true
}

// getViewerSessionsList safely converts the ViewerSessions map to a slice
func (ls *LiveStream) getViewerSessionsList() []ViewerSession {
	ls.viewerSessionsMu.RLock()
	defer ls.viewerSessionsMu.RUnlock()

	sessions := make([]ViewerSession, 0, len(ls.ViewerSessions))
	for _, session := range ls.ViewerSessions {
		sessions = append(sessions, session)
	}
	return sessions
}

// setViewerSessionsFromList safely converts a slice of ViewerSessions to the internal map
func (ls *LiveStream) setViewerSessionsFromList(sessions []ViewerSession) {
	ls.viewerSessionsMu.Lock()
	defer ls.viewerSessionsMu.Unlock()

	ls.ViewerSessions = make(map[string]ViewerSession, len(sessions))
	for _, session := range sessions {
		ls.ViewerSessions[session.SessionID] = session
	}
}

// safeIncrement safely increments an int64 counter with overflow protection
func safeIncrement(counter *int64) {
	if *counter < math.MaxInt64-1 {
		*counter++
	}
}

// safeDecrement safely decrements an int64 counter with underflow protection
func safeDecrement(counter *int64) {
	if *counter > 0 {
		*counter--
	}
}

// Helper functions for type conversions

// convertCDNEndpointsToMap converts []CDNEndpointConfig to map[string]CDNEndpoint
func convertCDNEndpointsToMap(endpoints []CDNEndpointConfig) map[string]CDNEndpoint {
	result := make(map[string]CDNEndpoint)
	for _, endpoint := range endpoints {
		// Extract the base CDNEndpoint from CDNEndpointConfig
		result[endpoint.Provider] = endpoint.CDNEndpoint
	}
	return result
}

// convertGeoRestrictions converts []string to []GeoRestriction
func convertGeoRestrictions(countryCodes []string) []GeoRestriction {
	result := make([]GeoRestriction, 0, len(countryCodes))
	for _, code := range countryCodes {
		result = append(result, GeoRestriction{
			CountryCode: code,
			Allowed:     true,
		})
	}
	return result
}

// convertManifestURLs converts map[StreamingProtocol]string to map[string]string
func convertManifestURLs(urls map[StreamingProtocol]string) map[string]string {
	result := make(map[string]string)
	for protocol, url := range urls {
		result[string(protocol)] = url
	}
	return result
}

// convertMultiAngleViews converts bool to []CameraAngle
func convertMultiAngleViews(enabled bool) []CameraAngle {
	if !enabled {
		return []CameraAngle{}
	}
	// Return a default camera angle when enabled
	return []CameraAngle{
		{
			AngleID:     "main",
			AngleName:   "Main Camera",
			Description: "Main broadcast view",
			IsDefault:   true,
		},
	}
}

// convertToMoney converts int64 cents to Money
func convertToMoney(cents int64) *Money {
	if cents == 0 {
		return nil
	}
	return &Money{
		Amount:   cents,
		Currency: "USD", // Default currency
	}
}

// convertFromMoney converts Money to int64 cents
func convertFromMoney(money *Money) int64 {
	if money == nil {
		return 0
	}
	return money.Amount
}

// convertMapToQualityMetrics converts map[string]float64 to QualityMetrics
func convertMapToQualityMetrics(metrics map[string]float64) QualityMetrics {
	return QualityMetrics{
		AverageBitrate:   int64(metrics["average_bitrate"]),
		DroppedFrames:    int64(metrics["dropped_frames"]),
		BufferUnderruns:  int64(metrics["buffer_underruns"]),
		StartupTime:      int64(metrics["startup_time"]),
		RebufferingRatio: metrics["rebuffering_ratio"],
	}
}

// convertQualityMetricsToMap converts QualityMetrics to map[string]float64
func convertQualityMetricsToMap(metrics QualityMetrics) map[string]float64 {
	return map[string]float64{
		"average_bitrate":   float64(metrics.AverageBitrate),
		"dropped_frames":    float64(metrics.DroppedFrames),
		"buffer_underruns":  float64(metrics.BufferUnderruns),
		"startup_time":      float64(metrics.StartupTime),
		"rebuffering_ratio": metrics.RebufferingRatio,
	}
}

// convertToAdBreaks converts []int timestamps to []AdBreak
func convertToAdBreaks(timestamps []int) []AdBreak {
	if len(timestamps) == 0 {
		return []AdBreak{}
	}

	breaks := make([]AdBreak, 0, len(timestamps))
	for i, timestamp := range timestamps {
		breaks = append(breaks, AdBreak{
			ID:       fmt.Sprintf("ad_%d", i+1),
			Time:     int64(timestamp),
			Duration: 30, // Default 30 seconds
			Type:     "mid-roll",
		})
	}
	return breaks
}

// convertFromAdBreaks converts []AdBreak to []int timestamps
func convertFromAdBreaks(breaks []AdBreak) []int {
	if len(breaks) == 0 {
		return []int{}
	}

	timestamps := make([]int, 0, len(breaks))
	for _, b := range breaks {
		timestamps = append(timestamps, int(b.Time))
	}
	return timestamps
}
