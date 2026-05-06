package commands

import (
	"context"

	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type (
	RemoveViewer struct {
		StreamID  string
		SessionID string
		Reason    string // "disconnect", "timeout", "kicked", "error"
	}

	RemoveViewerHandler struct {
		liveStreams domain.LiveStreamRepository
		publisher   ddd.EventPublisher[ddd.Event]
	}
)

func NewRemoveViewerHandler(
	liveStreams domain.LiveStreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) RemoveViewerHandler {
	return RemoveViewerHandler{
		liveStreams: liveStreams,
		publisher:   publisher,
	}
}

func (h RemoveViewerHandler) RemoveViewer(ctx context.Context, cmd RemoveViewer) error {
	// Load the live stream
	stream, err := h.liveStreams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	// Remove viewer in domain
	_, err = stream.RemoveViewerSession(cmd.SessionID)
	if err != nil {
		return err
	}

	// Save the stream
	if err = h.liveStreams.Save(ctx, stream); err != nil {
		return err
	}

	// Publish domain events
	for _, event := range stream.Events() {
		if err = h.publisher.Publish(ctx, event); err != nil {
			return err
		}
	}

	return nil
}