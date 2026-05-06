package commands

import (
	"context"

	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type (
	AddViewer struct {
		StreamID   string
		ViewerID   string
		SessionID  string
		UserAgent  string
		IP         string
		Country    string
		Device     string
		Resolution string
		PlayerType string
	}

	AddViewerHandler struct {
		liveStreams domain.LiveStreamRepository
		publisher   ddd.EventPublisher[ddd.Event]
	}
)

func NewAddViewerHandler(
	liveStreams domain.LiveStreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) AddViewerHandler {
	return AddViewerHandler{
		liveStreams: liveStreams,
		publisher:   publisher,
	}
}

func (h AddViewerHandler) AddViewer(ctx context.Context, cmd AddViewer) error {
	// Load the live stream
	stream, err := h.liveStreams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	// Create client info
	clientInfo := domain.ClientInfo{
		UserAgent:  cmd.UserAgent,
		IP:         cmd.IP,
		Country:    cmd.Country,
		Device:     cmd.Device,
		Resolution: cmd.Resolution,
	}

	// Add viewer in domain
	event, err := stream.AddViewerSession(cmd.SessionID, cmd.ViewerID, clientInfo, cmd.PlayerType)
	if err != nil {
		return err
	}

	// Save the stream
	if err = h.liveStreams.Save(ctx, stream); err != nil {
		return err
	}

	// Publish domain event
	if event != nil {
		if err = h.publisher.Publish(ctx, event); err != nil {
			return err
		}
	}

	return nil
}