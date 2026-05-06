package domain

import (
	"fmt"
	"time"

	"middleman/internal/ddd"
	"middleman/internal/es"
)

const RecordingAggregate = "streams.Recording"

// Key implements the registry.Registrable interface
func (Recording) Key() string { return RecordingAggregate }

type Recording struct {
	es.Aggregate
	StreamID    string
	Title       string
	Description string
	Thumbnail   string
	Duration    int   // seconds
	FileSize    int64 // bytes
	FilePath    string
	
	// Technical metadata
	VideoCodec string
	AudioCodec string
	Resolution string
	Bitrate    int // kbps
	
	// Content metadata
	Language   string
	Subtitles  []string
	Tags       []string
	Categories []string
	
	// Access control
	AccessLevel string  // "public", "private", "premium"
	Price       float64 // for premium content
	ValidUntil  *time.Time
	
	// Publishing
	Status        string // "draft", "published", "unpublished"
	PublishedAt   *time.Time
	UnpublishedAt *time.Time
	
	// Statistics
	Views         int64
	Likes         int64
	Dislikes      int64
	WatchTime     int64 // total seconds watched
	AverageRating float64
	
	// Timestamps
	CreatedAt time.Time
	UpdatedAt time.Time
}

var _ interface {
	es.EventApplier
	es.Snapshotter
} = (*Recording)(nil)

func NewRecording(id, streamID, title, description string, duration int, fileSize int64) (*Recording, error) {
	if id == "" {
		return nil, ErrMissingRecordingID
	}
	if streamID == "" {
		return nil, ErrMissingStreamID
	}
	if title == "" {
		return nil, ErrMissingTitle
	}
	if duration <= 0 {
		return nil, ErrInvalidDuration
	}
	if fileSize <= 0 {
		return nil, ErrInvalidFileSize
	}

	recording := &Recording{
		Aggregate:   es.NewAggregate(id, RecordingAggregate),
		StreamID:    streamID,
		Title:       title,
		Description: description,
		Duration:    duration,
		FileSize:    fileSize,
		Status:      "draft",
		AccessLevel: "public",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	recording.AddEvent(RecordingCreatedEvent, &RecordingCreated{
		RecordingID: id,
		StreamID:    streamID,
		Title:       title,
		Description: description,
		Duration:    duration,
		FileSize:    fileSize,
	})

	return recording, nil
}

func (r *Recording) SetVideoMetadata(videoCodec, audioCodec, resolution string, bitrate int) {
	r.VideoCodec = videoCodec
	r.AudioCodec = audioCodec
	r.Resolution = resolution
	r.Bitrate = bitrate
	r.UpdatedAt = time.Now()

	r.AddEvent(RecordingMetadataSetEvent, &RecordingMetadataSet{
		RecordingID: r.ID(),
		VideoCodec:  videoCodec,
		AudioCodec:  audioCodec,
		Resolution:  resolution,
		Bitrate:     bitrate,
	})
}

func (r *Recording) SetContentMetadata(language string, subtitles, tags, categories []string) {
	r.Language = language
	r.Subtitles = subtitles
	r.Tags = tags
	r.Categories = categories
	r.UpdatedAt = time.Now()

	r.AddEvent(RecordingContentMetadataSetEvent, &RecordingContentMetadataSet{
		RecordingID: r.ID(),
		Language:    language,
		Subtitles:   subtitles,
		Tags:        tags,
		Categories:  categories,
	})
}

func (r *Recording) SetAccessLevel(level string, price float64, validUntil *time.Time) error {
	if level != "public" && level != "private" && level != "premium" {
		return ErrInvalidAccessLevel
	}
	if level == "premium" && price <= 0 {
		return ErrInvalidPrice
	}
	if level != "premium" && price > 0 {
		return ErrPriceNotAllowed
	}

	r.AccessLevel = level
	r.Price = price
	r.ValidUntil = validUntil
	r.UpdatedAt = time.Now()

	r.AddEvent(RecordingAccessLevelSetEvent, &RecordingAccessLevelSet{
		RecordingID: r.ID(),
		AccessLevel: level,
		Price:       price,
		ValidUntil:  validUntil,
	})

	return nil
}

func (r *Recording) Publish() error {
	if r.Status == "published" {
		return ErrAlreadyPublished
	}

	r.Status = "published"
	now := time.Now()
	r.PublishedAt = &now
	r.UpdatedAt = now

	r.AddEvent(RecordingPublishedEvent, &RecordingPublished{
		RecordingID: r.ID(),
		PublishedAt: now,
	})

	return nil
}

func (r *Recording) Unpublish(reason string) error {
	if r.Status != "published" {
		return ErrNotPublished
	}

	r.Status = "unpublished"
	now := time.Now()
	r.UnpublishedAt = &now
	r.UpdatedAt = now

	r.AddEvent(RecordingUnpublishedEvent, &RecordingUnpublished{
		RecordingID:   r.ID(),
		UnpublishedAt: now,
		Reason:        reason,
	})

	return nil
}

func (r *Recording) UpdateMetadata(title, description, thumbnail *string) {
	if title != nil && *title != "" {
		r.Title = *title
	}
	if description != nil {
		r.Description = *description
	}
	if thumbnail != nil {
		r.Thumbnail = *thumbnail
	}
	r.UpdatedAt = time.Now()

	r.AddEvent(RecordingMetadataUpdatedEvent, &RecordingMetadataUpdated{
		RecordingID: r.ID(),
		Title:       r.Title,
		Description: r.Description,
		Thumbnail:   r.Thumbnail,
	})
}

func (r *Recording) IncrementViews() {
	r.Views++
	r.UpdatedAt = time.Now()

	r.AddEvent(RecordingViewedEvent, &RecordingViewed{
		RecordingID: r.ID(),
		Views:       r.Views,
	})
}

func (r *Recording) UpdateRating(likes, dislikes int64, averageRating float64) {
	r.Likes = likes
	r.Dislikes = dislikes
	r.AverageRating = averageRating
	r.UpdatedAt = time.Now()

	r.AddEvent(RecordingRatedEvent, &RecordingRated{
		RecordingID:   r.ID(),
		Likes:         likes,
		Dislikes:      dislikes,
		AverageRating: averageRating,
	})
}

func (r *Recording) CanAccess(userID string) bool {
	// Public recordings are accessible to all
	if r.AccessLevel == "public" && r.Status == "published" {
		return true
	}

	// Private recordings need specific user permissions (would check ACL)
	if r.AccessLevel == "private" {
		// In production, check user permissions
		return false
	}

	// Premium recordings need payment verification
	if r.AccessLevel == "premium" {
		// In production, check if user has paid
		if r.ValidUntil != nil && time.Now().After(*r.ValidUntil) {
			return false
		}
		// Check payment status
		return false
	}

	return false
}


// Implement es.EventApplier
func (r *Recording) ApplyEvent(event ddd.Event) error {
	switch e := event.(type) {
	case *RecordingCreated:
		r.StreamID = e.StreamID
		r.Title = e.Title
		r.Description = e.Description
		r.Duration = e.Duration
		r.FileSize = e.FileSize
		r.Status = "draft"
		r.CreatedAt = e.OccurredAt()

	case *RecordingMetadataSet:
		r.VideoCodec = e.VideoCodec
		r.AudioCodec = e.AudioCodec
		r.Resolution = e.Resolution
		r.Bitrate = e.Bitrate

	case *RecordingContentMetadataSet:
		r.Language = e.Language
		r.Subtitles = e.Subtitles
		r.Tags = e.Tags
		r.Categories = e.Categories

	case *RecordingAccessLevelSet:
		r.AccessLevel = e.AccessLevel
		r.Price = e.Price
		r.ValidUntil = e.ValidUntil

	case *RecordingPublished:
		r.Status = "published"
		r.PublishedAt = &e.PublishedAt

	case *RecordingUnpublished:
		r.Status = "unpublished"
		r.UnpublishedAt = &e.UnpublishedAt

	case *RecordingMetadataUpdated:
		r.Title = e.Title
		r.Description = e.Description
		r.Thumbnail = e.Thumbnail

	case *RecordingViewed:
		r.Views = e.Views

	case *RecordingRated:
		r.Likes = e.Likes
		r.Dislikes = e.Dislikes
		r.AverageRating = e.AverageRating

	default:
		return fmt.Errorf("unknown event type: %T", e)
	}

	r.UpdatedAt = event.OccurredAt()
	return nil
}

// Implement es.SnapshotApplier
func (r *Recording) ApplySnapshot(snapshot es.Snapshot) error {
	switch s := snapshot.(type) {
	case *RecordingV1:
		r.StreamID = s.StreamID
		r.Title = s.Title
		r.Description = s.Description
		r.Thumbnail = s.Thumbnail
		r.Duration = s.Duration
		r.FileSize = s.FileSize
		r.FilePath = s.FilePath
		r.VideoCodec = s.VideoCodec
		r.AudioCodec = s.AudioCodec
		r.Resolution = s.Resolution
		r.Bitrate = s.Bitrate
		r.Language = s.Language
		r.Subtitles = s.Subtitles
		r.Tags = s.Tags
		r.Categories = s.Categories
		r.AccessLevel = s.AccessLevel
		r.Price = s.Price
		r.ValidUntil = s.ValidUntil
		r.Status = s.Status
		r.PublishedAt = s.PublishedAt
		r.UnpublishedAt = s.UnpublishedAt
		r.Views = s.Views
		r.Likes = s.Likes
		r.Dislikes = s.Dislikes
		r.WatchTime = s.WatchTime
		r.AverageRating = s.AverageRating
		r.CreatedAt = s.CreatedAt
		r.UpdatedAt = s.UpdatedAt

	default:
		return fmt.Errorf("unknown snapshot type: %T", s)
	}

	return nil
}

func (r *Recording) ToSnapshot() es.Snapshot {
	return &RecordingV1{
		StreamID:      r.StreamID,
		Title:         r.Title,
		Description:   r.Description,
		Thumbnail:     r.Thumbnail,
		Duration:      r.Duration,
		FileSize:      r.FileSize,
		FilePath:      r.FilePath,
		VideoCodec:    r.VideoCodec,
		AudioCodec:    r.AudioCodec,
		Resolution:    r.Resolution,
		Bitrate:       r.Bitrate,
		Language:      r.Language,
		Subtitles:     r.Subtitles,
		Tags:          r.Tags,
		Categories:    r.Categories,
		AccessLevel:   r.AccessLevel,
		Price:         r.Price,
		ValidUntil:    r.ValidUntil,
		Status:        r.Status,
		PublishedAt:   r.PublishedAt,
		UnpublishedAt: r.UnpublishedAt,
		Views:         r.Views,
		Likes:         r.Likes,
		Dislikes:      r.Dislikes,
		WatchTime:     r.WatchTime,
		AverageRating: r.AverageRating,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}