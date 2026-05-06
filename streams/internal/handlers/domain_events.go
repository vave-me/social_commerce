package handlers

import (
	"context"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"middleman/internal/am"
	"middleman/internal/ddd"
	"middleman/internal/errorsotel"
	"middleman/streams/internal/domain"
	"middleman/streams/streamspb"
	"time"
)

type domainHandlers[T ddd.Event] struct {
	publisher am.EventPublisher
}

var _ ddd.EventHandler[ddd.Event] = (*domainHandlers[ddd.Event])(nil)

func NewDomainEventHandlers(publisher am.EventPublisher) ddd.EventHandler[ddd.Event] {
	return &domainHandlers[ddd.Event]{
		publisher: publisher,
	}
}

func RegisterDomainEventHandlers(subscriber ddd.EventSubscriber[ddd.Event], handlers ddd.EventHandler[ddd.Event]) {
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
		domain.UserAccessGrantedEvent,
		domain.UserAccessRevokedEvent,
		domain.WatchProgressUpdatedEvent,
		
		// Live stream events
		domain.LiveStreamCreatedEvent,
		domain.LiveStreamStartedEvent,
		domain.LiveStreamStoppedEvent,
		domain.LiveStreamConfiguredEvent,
		domain.ViewerJoinedEvent,
		domain.ViewerLeftEvent,
	)
}

func (h domainHandlers[T]) HandleEvent(ctx context.Context, event T) (err error) {

	span := trace.SpanFromContext(ctx)
	defer func(started time.Time) {
		if err != nil {
			span.AddEvent(
				"Encountered an error handling domain event",
				trace.WithAttributes(errorsotel.ErrAttrs(err)...),
			)
		}
		span.AddEvent("Handled domain event", trace.WithAttributes(
			attribute.Int64("TookMS", time.Since(started).Milliseconds()),
		))
	}(time.Now())

	span.AddEvent("Handling domain event", trace.WithAttributes(
		attribute.String("Event", event.EventName()),
	))
	
	switch event.EventName() {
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
	case domain.UserAccessGrantedEvent:
		return h.onUserAccessGranted(ctx, event)
	case domain.UserAccessRevokedEvent:
		return h.onUserAccessRevoked(ctx, event)
	case domain.WatchProgressUpdatedEvent:
		return h.onWatchProgressUpdated(ctx, event)
		
	// Live stream events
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

func (h domainHandlers[T]) onStreamCreated(ctx context.Context, event ddd.Event) error {
	stream := event.Payload().(*domain.Stream)
	return h.publisher.Publish(ctx, streamspb.StreamAggregateChannel,
		ddd.NewEvent(streamspb.StreamCreatedEvent, &streamspb.StreamCreated{
			StreamId:    stream.ID(),
			Title:       stream.Name,
			Description: stream.Description,
			StreamType:  string(stream.StreamType),
			StreamUrl:   stream.StreamURL,
			AccessType:  string(stream.AccessType),
		}),
	)
}

func (h domainHandlers[T]) onStreamUpdated(ctx context.Context, event ddd.Event) error {
	// StreamUpdated proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onStreamPublished(ctx context.Context, event ddd.Event) error {
	stream := event.Payload().(*domain.Stream)
	return h.publisher.Publish(ctx, streamspb.StreamAggregateChannel,
		ddd.NewEvent(streamspb.StreamPublishedEvent, &streamspb.StreamPublished{
			StreamId: stream.ID(),
		}),
	)
}

func (h domainHandlers[T]) onStreamArchived(ctx context.Context, event ddd.Event) error {
	stream := event.Payload().(*domain.Stream)
	return h.publisher.Publish(ctx, streamspb.StreamAggregateChannel,
		ddd.NewEvent(streamspb.StreamArchivedEvent, &streamspb.StreamArchived{
			StreamId: stream.ID(),
		}),
	)
}

func (h domainHandlers[T]) onStreamDeleted(ctx context.Context, event ddd.Event) error {
	// StreamDeleted proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onStreamPriceSet(ctx context.Context, event ddd.Event) error {
	// StreamPriceSet proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onStreamViewed(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamViewed)
	return h.publisher.Publish(ctx, "streams.events",
		ddd.NewEvent("StreamViewed", &streamspb.StreamViewed{
			StreamId: payload.StreamID,
			UserId:   payload.UserID,
		}),
	)
}

func (h domainHandlers[T]) onStreamRated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.StreamRated)
	return h.publisher.Publish(ctx, "streams.events",
		ddd.NewEvent("StreamRated", &streamspb.StreamRated{
			StreamId: payload.StreamID,
			UserId:   payload.UserID,
			Rating:   int32(payload.Rating),
			IsLike:   payload.IsLike,
		}),
	)
}

func (h domainHandlers[T]) onUserAccessGranted(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.UserAccessGranted)
	return h.publisher.Publish(ctx, "streams.events",
		ddd.NewEvent("UserAccessGranted", &streamspb.UserAccessGranted{
			StreamId:   payload.StreamID,
			UserId:     payload.UserID,
			AccessType: string(payload.AccessType),
		}),
	)
}

func (h domainHandlers[T]) onUserAccessRevoked(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.UserAccessRevoked)
	return h.publisher.Publish(ctx, "streams.events",
		ddd.NewEvent("UserAccessRevoked", &streamspb.UserAccessRevoked{
			StreamId: payload.StreamID,
			UserId:   payload.UserID,
		}),
	)
}

func (h domainHandlers[T]) onWatchProgressUpdated(ctx context.Context, event ddd.Event) error {
	payload := event.Payload().(*domain.WatchProgressUpdated)
	return h.publisher.Publish(ctx, "streams.events",
		ddd.NewEvent("WatchProgressUpdated", &streamspb.WatchProgressUpdated{
			StreamId:  payload.StreamID,
			UserId:    payload.UserID,
			Progress:  payload.Progress,
			Completed: payload.Completed,
		}),
	)
}

func (h domainHandlers[T]) onLiveStreamCreated(ctx context.Context, event ddd.Event) error {
	// LiveStreamCreated proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onLiveStreamStarted(ctx context.Context, event ddd.Event) error {
	// LiveStreamStarted proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onLiveStreamStopped(ctx context.Context, event ddd.Event) error {
	// LiveStreamStopped proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onLiveStreamConfigured(ctx context.Context, event ddd.Event) error {
	// LiveStreamConfigured proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onViewerJoined(ctx context.Context, event ddd.Event) error {
	// ViewerJoined proto event doesn't exist, skip publishing
	return nil
}

func (h domainHandlers[T]) onViewerLeft(ctx context.Context, event ddd.Event) error {
	// ViewerLeft proto event doesn't exist, skip publishing
	return nil
}