package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type ArchiveStream struct {
	StreamID string
	Reason   string
}

type ArchiveStreamHandler struct {
	streams   domain.StreamRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewArchiveStreamHandler(
	streams domain.StreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) ArchiveStreamHandler {
	return ArchiveStreamHandler{
		streams:   streams,
		publisher: publisher,
	}
}

func (h ArchiveStreamHandler) ArchiveStream(ctx context.Context, cmd ArchiveStream) error {
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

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