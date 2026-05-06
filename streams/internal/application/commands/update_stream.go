package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type UpdateStream struct {
	StreamID      string
	Title         string
	Description   string
	Synopsis      string
	ThumbnailURL  string
	TrailerURL    string
	ContentRating domain.ContentRating
	Genre         []string
	Language      string
	Country       string
	Studio        string
}

type UpdateStreamHandler struct {
	streams   domain.StreamRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewUpdateStreamHandler(
	streams domain.StreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) UpdateStreamHandler {
	return UpdateStreamHandler{
		streams:   streams,
		publisher: publisher,
	}
}

func (h UpdateStreamHandler) UpdateStream(ctx context.Context, cmd UpdateStream) error {
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	// UpdateStream takes name, description, tags, thumbnailURL
	event, err := stream.UpdateStream(
		cmd.Title,
		cmd.Description,
		[]string{}, // tags - empty for now
		cmd.ThumbnailURL,
	)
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