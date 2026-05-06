package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type RemoveStream struct {
	StreamID string
	Reason   string
}

type RemoveStreamHandler struct {
	streams   domain.StreamRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewRemoveStreamHandler(
	streams domain.StreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) RemoveStreamHandler {
	return RemoveStreamHandler{
		streams:   streams,
		publisher: publisher,
	}
}

func (h RemoveStreamHandler) RemoveStream(ctx context.Context, cmd RemoveStream) error {
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	// Streams don't have a Remove method, use ArchiveStream instead
	event, err := stream.ArchiveStream("system", cmd.Reason)
	if err != nil {
		return err
	}

	if err = h.streams.Save(ctx, stream); err != nil {
		return err
	}

	if err = h.publisher.Publish(ctx, event); err != nil {
		return err
	}

	return nil
}