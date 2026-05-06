package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type PublishStream struct {
	StreamID string
}

type PublishStreamHandler struct {
	streams   domain.StreamRepository
	catalog   domain.StreamCatalogRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewPublishStreamHandler(
	streams domain.StreamRepository,
	catalog domain.StreamCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) PublishStreamHandler {
	return PublishStreamHandler{
		streams:   streams,
		catalog:   catalog,
		publisher: publisher,
	}
}

func (h PublishStreamHandler) PublishStream(ctx context.Context, cmd PublishStream) error {
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	event, err := stream.PublishStream()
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