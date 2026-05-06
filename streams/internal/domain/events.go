package domain

import (
	"time"
)

// StreamingProtocol represents a streaming protocol
type StreamingProtocol string

const (
	StreamingProtocolHLS  StreamingProtocol = "HLS"
	StreamingProtocolDASH StreamingProtocol = "DASH"
	StreamingProtocolRTMP StreamingProtocol = "RTMP"
	StreamingProtocolWebRTC StreamingProtocol = "WebRTC"
)

// CDNEndpoint represents a CDN endpoint for streaming
type CDNEndpoint struct {
	Provider string
	URL      string
	Region   string
}

// ConnectionStatus represents the connection status
type ConnectionStatus string

const (
	ConnectionStatusGood     ConnectionStatus = "good"
	ConnectionStatusFair     ConnectionStatus = "fair"
	ConnectionStatusPoor     ConnectionStatus = "poor"
	ConnectionStatusCritical ConnectionStatus = "critical"
)

// Stream Event Names - matching products pattern
const (
	StreamCreatedEvent            = "streams.StreamCreated"
	StreamUpdatedEvent            = "streams.StreamUpdated"
	StreamPublishedEvent          = "streams.StreamPublished"
	StreamArchivedEvent           = "streams.StreamArchived"
	StreamDeletedEvent            = "streams.StreamDeleted"
	StreamPriceSetEvent           = "streams.StreamPriceSet"
	UserAccessGrantedEvent        = "streams.UserAccessGranted"
	UserAccessRevokedEvent        = "streams.UserAccessRevoked"
	WatchProgressUpdatedEvent     = "streams.WatchProgressUpdated"
	StreamViewedEvent             = "streams.StreamViewed"
	StreamRatedEvent              = "streams.StreamRated"
)

// StreamCreated event
type StreamCreated struct {
	Name          string
	Description   string
	UserID        string
	CategoryID    string
	StreamType    StreamType
	Tags          []string
	Status        StreamStatus
	ThumbnailURL  string
	Duration      int64
}

func (StreamCreated) Key() string { return StreamCreatedEvent }

// StreamUpdated event
type StreamUpdated struct {
	Name         string
	Description  string
	Tags         []string
	ThumbnailURL string
}

func (StreamUpdated) Key() string { return StreamUpdatedEvent }

// StreamPublished event
type StreamPublished struct {
	StreamID string
	UserID   string
}

func (StreamPublished) Key() string { return StreamPublishedEvent }

// StreamArchived event
type StreamArchived struct {
	StreamID string
	UserID   string
	Reason   string
}

func (StreamArchived) Key() string { return StreamArchivedEvent }

// StreamDeleted event
type StreamDeleted struct {
	StreamID string
	UserID   string
}

func (StreamDeleted) Key() string { return StreamDeletedEvent }

// StreamPriceSet event
type StreamPriceSet struct {
	RentalPrice   int64
	PurchasePrice int64
}

func (StreamPriceSet) Key() string { return StreamPriceSetEvent }

// UserAccessGranted event
type UserAccessGranted struct {
	UserID     string
	StreamID   string
	AccessType AccessType
	ExpiresAt  *time.Time
}

func (UserAccessGranted) Key() string { return UserAccessGrantedEvent }

// UserAccessRevoked event
type UserAccessRevoked struct {
	UserID   string
	StreamID string
	Reason   string
}

func (UserAccessRevoked) Key() string { return UserAccessRevokedEvent }

// WatchProgressUpdated event
type WatchProgressUpdated struct {
	UserID    string
	StreamID  string
	Progress  int64 // seconds
	Completed bool
}

func (WatchProgressUpdated) Key() string { return WatchProgressUpdatedEvent }

// StreamViewed event
type StreamViewed struct {
	StreamID  string
	UserID    string
	ViewCount int64
}

func (StreamViewed) Key() string { return StreamViewedEvent }

// StreamRated event
type StreamRated struct {
	StreamID string
	UserID   string
	Rating   float64
	IsLike   bool
}

func (StreamRated) Key() string { return StreamRatedEvent }

// LiveStream Event Names
const (
	LiveStreamCreatedEvent     = "streams.LiveStreamCreated"
	LiveStreamStartedEvent     = "streams.LiveStreamStarted"
	LiveStreamStoppedEvent     = "streams.LiveStreamStopped"
	LiveStreamConfiguredEvent  = "streams.LiveStreamConfigured"
	ViewerJoinedEvent          = "streams.ViewerJoined"
	ViewerLeftEvent            = "streams.ViewerLeft"
	StreamingConfiguredEvent   = "streams.StreamingConfigured"
	StreamQualityChangedEvent  = "streams.StreamQualityChanged"
	StreamHealthUpdatedEvent   = "streams.StreamHealthUpdated"
	CDNEndpointAddedEvent      = "streams.CDNEndpointAdded"
	DRMConfiguredEvent         = "streams.DRMConfigured"
)

// LiveStreamCreated event
type LiveStreamCreated struct {
	StreamID           string
	Title              string
	HomeTeam           string
	AwayTeam           string
	Competition        string
	Stadium            string
	UserID             string
	ScheduledStartTime time.Time
}

func (LiveStreamCreated) Key() string { return LiveStreamCreatedEvent }

// LiveStreamStarted event
type LiveStreamStarted struct {
	StreamID  string
	UserID    string
	StartedAt time.Time
}

func (LiveStreamStarted) Key() string { return LiveStreamStartedEvent }

// LiveStreamStopped event
type LiveStreamStopped struct {
	StreamID       string
	UserID         string
	StoppedAt      time.Time
	Duration       time.Duration
	TotalViewers   int
	PeakViewers    int
	AverageQuality string
}

func (LiveStreamStopped) Key() string { return LiveStreamStoppedEvent }

// LiveStreamConfigured event
type LiveStreamConfigured struct {
	StreamID           string
	StreamingProtocols []string
	QualityProfiles    []string
	AdaptiveBitrate    bool
	LowLatencyMode     bool
}

func (LiveStreamConfigured) Key() string { return LiveStreamConfiguredEvent }

// ViewerJoined event
type ViewerJoined struct {
	StreamID     string
	ViewerID     string
	SessionID    string
	ViewerCount  int
	JoinedAt     time.Time
	IPAddress    string
	UserAgent    string
	Country      string
}

func (ViewerJoined) Key() string { return ViewerJoinedEvent }

// ViewerLeft event
type ViewerLeft struct {
	StreamID      string
	ViewerID      string
	SessionID     string
	ViewerCount   int
	LeftAt        time.Time
	WatchDuration time.Duration
	AverageQuality string
}

func (ViewerLeft) Key() string { return ViewerLeftEvent }

// StreamingConfigured event
type StreamingConfigured struct {
	StreamID        string
	Protocols       []StreamingProtocol
	CDNEndpoints    []CDNEndpoint
	BitrateSettings map[string]int32
}

func (StreamingConfigured) Key() string { return StreamingConfiguredEvent }

// StreamQualityChanged event
type StreamQualityChanged struct {
	StreamID   string
	ViewerID   string
	OldQuality string
	NewQuality string
	ChangedAt  time.Time
	Reason     string
}

func (StreamQualityChanged) Key() string { return StreamQualityChangedEvent }

// StreamHealthUpdated event
type StreamHealthUpdated struct {
	StreamID       string
	Bitrate        int32
	FrameRate      float32
	PacketLossRate float32
	Latency        int32
	BufferHealth   float32
	Status         ConnectionStatus
	UpdatedAt      time.Time
}

func (StreamHealthUpdated) Key() string { return StreamHealthUpdatedEvent }

// CDNEndpointAdded event
type CDNEndpointAdded struct {
	StreamID string
	Provider string
	URL      string
	Region   string
}

func (CDNEndpointAdded) Key() string { return CDNEndpointAddedEvent }

// DRMConfigured event
type DRMConfigured struct {
	StreamID      string
	Provider      string
	ContentID     string
	LicenseServer string
}

func (DRMConfigured) Key() string { return DRMConfiguredEvent }