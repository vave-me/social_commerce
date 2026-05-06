package commands

import (
	"context"
	
	"github.com/stackus/errors"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type StopLiveStream struct {
	StreamID string
	Reason   string
}

type StopLiveStreamHandler struct {
	liveStreams domain.LiveStreamRepository
	publisher   ddd.EventPublisher[ddd.Event]
}

func NewStopLiveStreamHandler(
	liveStreams domain.LiveStreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) StopLiveStreamHandler {
	return StopLiveStreamHandler{
		liveStreams: liveStreams,
		publisher:   publisher,
	}
}

func (h StopLiveStreamHandler) StopLiveStream(ctx context.Context, cmd StopLiveStream) error {
	stream, err := h.liveStreams.Load(ctx, cmd.StreamID)
	if err != nil {
		return errors.Wrap(err, "loading live stream")
	}

	event, err := stream.EndStream()
	if err != nil {
		return errors.Wrap(err, "ending stream")
	}

	// Note: Actual streaming infrastructure would be handled by external service
	// This is just the domain logic for stopping a stream

	if err := h.liveStreams.Save(ctx, stream); err != nil {
		return errors.Wrap(err, "saving live stream")
	}

	// Publish domain event - following products pattern
	return errors.Wrap(h.publisher.Publish(ctx, event), "publishing domain event")
}