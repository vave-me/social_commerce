package domain

import (
	"time"

	"middleman/internal/ddd"
)

// Recording Event Names
const (
	RecordingCreatedEvent           = "recordings.RecordingCreated"
	RecordingMetadataSetEvent       = "recordings.RecordingMetadataSet"
	RecordingContentMetadataSetEvent = "recordings.RecordingContentMetadataSet"
	RecordingAccessLevelSetEvent    = "recordings.RecordingAccessLevelSet"
	RecordingPublishedEvent         = "recordings.RecordingPublished"
	RecordingUnpublishedEvent       = "recordings.RecordingUnpublished"
	RecordingViewedEvent            = "recordings.RecordingViewed"
	RecordingRatedEvent             = "recordings.RecordingRated"
	RecordingDeletedEvent           = "recordings.RecordingDeleted"
	RecordingMetadataUpdatedEvent   = "recordings.RecordingMetadataUpdated"
)

// Recording Events

type RecordingCreated struct {
	ddd.Event
	RecordingID string
	StreamID    string
	Title       string
	Description string
	Duration    int
	FileSize    int64
}

type RecordingMetadataSet struct {
	ddd.Event
	RecordingID string
	VideoCodec  string
	AudioCodec  string
	Resolution  string
	Bitrate     int
}

type RecordingContentMetadataSet struct {
	ddd.Event
	RecordingID string
	Language    string
	Subtitles   []string
	Tags        []string
	Categories  []string
}

type RecordingAccessLevelSet struct {
	ddd.Event
	RecordingID string
	AccessLevel string
	Price       float64
	ValidUntil  *time.Time
}

type RecordingPublished struct {
	ddd.Event
	RecordingID string
	PublishedAt time.Time
}

type RecordingUnpublished struct {
	ddd.Event
	RecordingID   string
	UnpublishedAt time.Time
	Reason        string
}

type RecordingMetadataUpdated struct {
	ddd.Event
	RecordingID string
	Title       string
	Description string
	Thumbnail   string
}

type RecordingViewed struct {
	ddd.Event
	RecordingID string
	Views       int64
}

type RecordingRated struct {
	ddd.Event
	RecordingID   string
	Likes         int64
	Dislikes      int64
	AverageRating float64
}

// Recording Snapshots

type RecordingV1 struct {
	StreamID      string
	Title         string
	Description   string
	Thumbnail     string
	Duration      int
	FileSize      int64
	FilePath      string
	VideoCodec    string
	AudioCodec    string
	Resolution    string
	Bitrate       int
	Language      string
	Subtitles     []string
	Tags          []string
	Categories    []string
	AccessLevel   string
	Price         float64
	ValidUntil    *time.Time
	Status        string
	PublishedAt   *time.Time
	UnpublishedAt *time.Time
	Views         int64
	Likes         int64
	Dislikes      int64
	WatchTime     int64
	AverageRating float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (RecordingV1) SnapshotName() string { return "streams.RecordingV1" }