package handlers

import (
	"context"

	"middleman/internal/ddd"
	"middleman/internal/di"
	"middleman/streams/internal/domain"
)

// catalogHandlers listens to domain events and updates the Catalog DB
type catalogHandlers[T ddd.Event] struct {
	catalog     domain.StreamCatalogRepository
	liveCatalog domain.LiveStreamCatalogRepository
}

var _ ddd.EventHandler[ddd.Event] = (*catalogHandlers[ddd.Event])(nil)

func NewCatalogHandlers(
	catalog domain.StreamCatalogRepository,
	liveCatalog domain.LiveStreamCatalogRepository,
) ddd.EventHandler[ddd.Event] {
	return catalogHandlers[ddd.Event]{
		catalog:     catalog,
		liveCatalog: liveCatalog,
	}
}

func RegisterCatalogHandlers(subscriber ddd.EventSubscriber[ddd.Event], handlers ddd.EventHandler[ddd.Event]) {
	subscriber.Subscribe(handlers,
		// Stream events
		domain.StreamCreatedEvent,
		domain.StreamUpdatedEvent,
		domain.StreamPublishedEvent,
		domain.StreamArchivedEvent,
		domain.StreamDeletedEvent,
		domain.StreamPriceSetEvent,
		domain.StreamViewedEvent,
		domain.StreamRatedEvent,

		// Live stream events
		domain.LiveStreamCreatedEvent,
		domain.LiveStreamStartedEvent,
		domain.LiveStreamStoppedEvent,
		domain.LiveStreamConfiguredEvent,
		domain.ViewerJoinedEvent,
		domain.ViewerLeftEvent,
	)
}

func RegisterCatalogHandlersTx(container di.Container) {
	handlers := ddd.EventHandlerFunc[ddd.Event](func(ctx context.Context, event ddd.Event) error {
		catalogHandlers := di.Get(ctx, "catalogHandlers").(ddd.EventHandler[ddd.Event])
		return catalogHandlers.HandleEvent(ctx, event)
	})
	subscriber := container.Get("domainDispatcher").(*ddd.EventDispatcher[ddd.Event])

	RegisterCatalogHandlers(subscriber, handlers)
}

func (h catalogHandlers[T]) HandleEvent(ctx context.Context, event T) error {
	switch event.EventName() {
	// Stream catalog events
	case domain.StreamCreatedEvent:
		return h.onStreamCreated(ctx, event)
	case domain.StreamUpdatedEvent:
		return h.onStreamUpdated(ctx, event)
	case domain.StreamPublishedEvent:
		return h.onStreamPublished(ctx, event)
	case domain.StreamArchivedEvent:
		return h.onStreamArchived(ctx, event)
	case domain.StreamDeletedEvent:
		return h.onStreamDeleted(ctx, event)
	case domain.StreamPriceSetEvent:
		return h.onStreamPriceSet(ctx, event)
	case domain.StreamViewedEvent:
		return h.onStreamViewed(ctx, event)
	case domain.StreamRatedEvent:
		return h.onStreamRated(ctx, event)

	// Live stream catalog events
	case domain.LiveStreamCreatedEvent:
		return h.onLiveStreamCreated(ctx, event)
	case domain.LiveStreamStartedEvent:
		return h.onLiveStreamStarted(ctx, event)
	case domain.LiveStreamStoppedEvent:
		return h.onLiveStreamStopped(ctx, event)
	case domain.LiveStreamConfiguredEvent:
		return h.onLiveStreamConfigured(ctx, event)
	case domain.ViewerJoinedEvent:
		return h.onViewerJoined(ctx, event)
	case domain.ViewerLeftEvent:
		return h.onViewerLeft(ctx, event)
	}

	return nil
}

// ---------------------------------------------------------------------------
// STREAM CATALOG HANDLERS
// ---------------------------------------------------------------------------

func (h catalogHandlers[T]) onStreamCreated(ctx context.Context, event ddd.Event) error {
	stream := event.Payload().(*domain.Stream)
	return h.catalog.AddStream(
		ctx,
		stream.ID(),
		stream.Name,
		stream.Description,
		stream.UserID,
		stream.CategoryID,
		stream.StreamType,
		stream.Tags,
		stream.Status,
	)
}

func (h catalogHandlers[T]) onStreamUpdated(ctx context.Context, event ddd.Event) error {
	stream := event.Payload().(*domain.Stream)
	return h.catalog.UpdateStream(
		ctx,
		stream.ID(),
		stream.Name,
		stream.Description,
		stream.Tags,
	)
}

func (h catalogHandlers[T]) onStreamPublished(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamPublished)
	return h.catalog.UpdateStreamStatus(
		ctx,
		payload.StreamID,
		domain.StreamStatusPublished,
	)
}

func (h catalogHandlers[T]) onStreamArchived(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamArchived)
	return h.catalog.ArchiveStream(
		ctx,
		payload.StreamID,
		payload.UserID,
	)
}

func (h catalogHandlers[T]) onStreamDeleted(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamDeleted)
	return h.catalog.RemoveStream(ctx, payload.StreamID)
}

func (h catalogHandlers[T]) onStreamPriceSet(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamPriceSet)
	// Update pricing in catalog if needed
	// For now, this might be handled differently based on your catalog structure
	_ = payload
	return nil
}

func (h catalogHandlers[T]) onStreamViewed(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamViewed)
	return h.catalog.IncrementViewCount(ctx, payload.StreamID)
}

func (h catalogHandlers[T]) onStreamRated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamRated)
	return h.catalog.UpdateRating(ctx, payload.StreamID, payload.Rating)
}

// ---------------------------------------------------------------------------
// LIVE STREAM CATALOG HANDLERS
// ---------------------------------------------------------------------------

func (h catalogHandlers[T]) onLiveStreamCreated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.LiveStreamCreated)
	return h.liveCatalog.AddLiveStream(
		ctx,
		payload.StreamID,
		payload.Title,
		payload.HomeTeam,
		payload.AwayTeam,
		payload.Competition,
		payload.UserID,
		domain.LiveStreamStatusScheduled,
	)
}

func (h catalogHandlers[T]) onLiveStreamStarted(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.LiveStreamStarted)
	updates := map[string]interface{}{
		"status":            domain.LiveStreamStatusLive,
		"actual_start_time": event.OccurredAt(),
	}
	return h.liveCatalog.UpdateLiveStream(ctx, payload.StreamID, updates)
}

func (h catalogHandlers[T]) onLiveStreamStopped(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.LiveStreamStopped)
	updates := map[string]interface{}{
		"status":          domain.LiveStreamStatusEnded,
		"actual_end_time": event.OccurredAt(),
		"duration":        payload.Duration,
	}
	return h.liveCatalog.UpdateLiveStream(ctx, payload.StreamID, updates)
}

func (h catalogHandlers[T]) onLiveStreamConfigured(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.LiveStreamConfigured)
	updates := map[string]interface{}{
		"adaptive_bitrate": payload.AdaptiveBitrate,
		"low_latency_mode": payload.LowLatencyMode,
	}
	return h.liveCatalog.UpdateLiveStream(ctx, payload.StreamID, updates)
}

func (h catalogHandlers[T]) onViewerJoined(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.ViewerJoined)
	// Increment viewer count
	// This might need a specific method in the catalog repository
	updates := map[string]interface{}{
		"viewer_count": "viewer_count + 1", // This would need special handling
	}
	return h.liveCatalog.UpdateLiveStream(ctx, payload.StreamID, updates)
}

func (h catalogHandlers[T]) onViewerLeft(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.ViewerLeft)
	// Decrement viewer count
	updates := map[string]interface{}{
		"viewer_count": "viewer_count - 1", // This would need special handling
	}
	return h.liveCatalog.UpdateLiveStream(ctx, payload.StreamID, updates)
}
