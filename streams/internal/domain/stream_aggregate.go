package domain

import (
	"time"
	
	"middleman/internal/ddd"
	"middleman/internal/es"
	
	"github.com/stackus/errors"
)

const StreamAggregate = "streams.Stream"

var (
	ErrStreamNameIsBlank      = errors.Wrap(errors.ErrBadRequest, "the stream name cannot be blank")
	ErrStreamAlreadyPublished = errors.Wrap(errors.ErrBadRequest, "stream is already published")
	ErrStreamNotDraft         = errors.Wrap(errors.ErrBadRequest, "stream is not in draft status")
	ErrInvalidStreamDuration  = errors.Wrap(errors.ErrBadRequest, "invalid stream duration")
	ErrInvalidStreamPrice     = errors.Wrap(errors.ErrBadRequest, "invalid stream price")
)

// Stream aggregate - matches products pattern exactly
type Stream struct {
	es.Aggregate
	Name          string
	Description   string
	UserID        string
	CategoryID    string
	StreamType    StreamType
	Status        StreamStatus
	Tags          []string
	ThumbnailURL  string
	StreamURL     string
	Duration      int64 // seconds
	ViewCount     int64
	ContentRating ContentRating
	AccessType    AccessType
	RentalPrice   int64 // cents
	PurchasePrice int64 // cents
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

var _ interface {
	es.EventApplier
	es.Snapshotter
} = (*Stream)(nil)

func NewStream(id string) *Stream {
	return &Stream{
		Aggregate: es.NewAggregate(id, StreamAggregate),
	}
}

func (Stream) Key() string { return StreamAggregate }

// InitStream initializes a new stream - matches products InitProduct pattern
func (s *Stream) InitStream(
	id, name, description, userID, categoryID string,
	streamType StreamType,
	tags []string,
) (ddd.Event, error) {
	if name == "" {
		return nil, ErrStreamNameIsBlank
	}
	
	s.AddEvent(StreamCreatedEvent, &StreamCreated{
		Name:        name,
		Description: description,
		UserID:      userID,
		CategoryID:  categoryID,
		StreamType:  streamType,
		Tags:        tags,
		Status:      StreamStatusDraft,
	})
	
	return ddd.NewEvent(StreamCreatedEvent, s), nil
}

// UpdateStream updates stream details
func (s *Stream) UpdateStream(name, description string, tags []string, thumbnailURL string) (ddd.Event, error) {
	if name == "" {
		return nil, ErrStreamNameIsBlank
	}
	
	s.AddEvent(StreamUpdatedEvent, &StreamUpdated{
		Name:         name,
		Description:  description,
		Tags:         tags,
		ThumbnailURL: thumbnailURL,
	})
	
	return ddd.NewEvent(StreamUpdatedEvent, s), nil
}

// PublishStream publishes the stream
func (s *Stream) PublishStream() (ddd.Event, error) {
	if s.Status != StreamStatusDraft {
		return nil, ErrStreamAlreadyPublished
	}
	
	s.AddEvent(StreamPublishedEvent, &StreamPublished{
		StreamID: s.ID(),
		UserID:   s.UserID,
	})
	
	return ddd.NewEvent(StreamPublishedEvent, s), nil
}

// ArchiveStream archives the stream
func (s *Stream) ArchiveStream(userID, reason string) (ddd.Event, error) {
	s.AddEvent(StreamArchivedEvent, &StreamArchived{
		StreamID: s.ID(),
		UserID:   userID,
		Reason:   reason,
	})
	
	return ddd.NewEvent(StreamArchivedEvent, s), nil
}

// SetPricing sets stream pricing
func (s *Stream) SetPricing(rentalPrice, purchasePrice int64) (ddd.Event, error) {
	if rentalPrice < 0 || purchasePrice < 0 {
		return nil, ErrInvalidStreamPrice
	}
	
	s.AddEvent(StreamPriceSetEvent, &StreamPriceSet{
		RentalPrice:   rentalPrice,
		PurchasePrice: purchasePrice,
	})
	
	return ddd.NewEvent(StreamPriceSetEvent, s), nil
}

// GrantUserAccess grants access to a user
func (s *Stream) GrantUserAccess(userID string, accessType AccessType, expiresAt *time.Time) (ddd.Event, error) {
	s.AddEvent(UserAccessGrantedEvent, &UserAccessGranted{
		UserID:     userID,
		StreamID:   s.ID(),
		AccessType: accessType,
		ExpiresAt:  expiresAt,
	})
	
	return ddd.NewEvent(UserAccessGrantedEvent, s), nil
}

// UpdateWatchProgress updates user's watch progress
func (s *Stream) UpdateWatchProgress(userID string, progress int64, completed bool) (ddd.Event, error) {
	s.AddEvent(WatchProgressUpdatedEvent, &WatchProgressUpdated{
		UserID:    userID,
		StreamID:  s.ID(),
		Progress:  progress,
		Completed: completed,
	})
	
	return ddd.NewEvent(WatchProgressUpdatedEvent, s), nil
}

// ApplyEvent applies events to the aggregate
func (s *Stream) ApplyEvent(event ddd.Event) error {
	switch e := event.Payload().(type) {
	case *StreamCreated:
		s.Name = e.Name
		s.Description = e.Description
		s.UserID = e.UserID
		s.CategoryID = e.CategoryID
		s.StreamType = e.StreamType
		s.Tags = e.Tags
		s.Status = e.Status
		s.ThumbnailURL = e.ThumbnailURL
		s.Duration = e.Duration
		s.CreatedAt = event.OccurredAt()
		s.UpdatedAt = event.OccurredAt()
		
	case *StreamUpdated:
		s.Name = e.Name
		s.Description = e.Description
		s.Tags = e.Tags
		s.ThumbnailURL = e.ThumbnailURL
		s.UpdatedAt = event.OccurredAt()
		
	case *StreamPublished:
		s.Status = StreamStatusPublished
		s.UpdatedAt = event.OccurredAt()
		
	case *StreamArchived:
		s.Status = StreamStatusArchived
		s.UpdatedAt = event.OccurredAt()
		
	case *StreamPriceSet:
		s.RentalPrice = e.RentalPrice
		s.PurchasePrice = e.PurchasePrice
		s.UpdatedAt = event.OccurredAt()
		
	case *UserAccessGranted:
		// Access is tracked separately
		s.UpdatedAt = event.OccurredAt()
		
	case *WatchProgressUpdated:
		// Progress is tracked separately
		s.UpdatedAt = event.OccurredAt()
		
	case *StreamViewed:
		s.ViewCount = e.ViewCount
		s.UpdatedAt = event.OccurredAt()
		
	case *StreamRated:
		// Rating is tracked separately
		s.UpdatedAt = event.OccurredAt()
		
	default:
		return errors.ErrInternal.Msgf("%T received unexpected event %s with payload %T", s, event.EventName(), e)
	}
	return nil
}

// ApplySnapshot applies a snapshot to the aggregate
func (s *Stream) ApplySnapshot(snapshot es.Snapshot) error {
	switch ss := snapshot.(type) {
	case *StreamV1:
		s.Name = ss.Name
		s.Description = ss.Description
		s.UserID = ss.UserID
		s.CategoryID = ss.CategoryID
		s.StreamType = ss.StreamType
		s.Status = ss.Status
		s.Tags = ss.Tags
		s.ThumbnailURL = ss.ThumbnailURL
		s.StreamURL = ss.StreamURL
		s.Duration = ss.Duration
		s.ViewCount = ss.ViewCount
		s.ContentRating = ss.ContentRating
		s.AccessType = ss.AccessType
		s.RentalPrice = ss.RentalPrice
		s.PurchasePrice = ss.PurchasePrice
		s.CreatedAt = ss.CreatedAt
		s.UpdatedAt = ss.UpdatedAt
		
	default:
		return errors.ErrInternal.Msgf("%T received unexpected snapshot %T", s, snapshot)
	}
	
	return nil
}

// ToSnapshot returns a snapshot of the aggregate
func (s Stream) ToSnapshot() es.Snapshot {
	return StreamV1{
		Name:          s.Name,
		Description:   s.Description,
		UserID:        s.UserID,
		CategoryID:    s.CategoryID,
		StreamType:    s.StreamType,
		Status:        s.Status,
		Tags:          s.Tags,
		ThumbnailURL:  s.ThumbnailURL,
		StreamURL:     s.StreamURL,
		Duration:      s.Duration,
		ViewCount:     s.ViewCount,
		ContentRating: s.ContentRating,
		AccessType:    s.AccessType,
		RentalPrice:   s.RentalPrice,
		PurchasePrice: s.PurchasePrice,
		CreatedAt:     s.CreatedAt,
		UpdatedAt:     s.UpdatedAt,
	}
}

// StreamV1 snapshot
type StreamV1 struct {
	Name          string
	Description   string
	UserID        string
	CategoryID    string
	StreamType    StreamType
	Status        StreamStatus
	Tags          []string
	ThumbnailURL  string
	StreamURL     string
	Duration      int64
	ViewCount     int64
	ContentRating ContentRating
	AccessType    AccessType
	RentalPrice   int64
	PurchasePrice int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (StreamV1) SnapshotName() string { return "StreamV1" }