package commands

import (
	"context"
	"middleman/streams/internal/domain"
)

type UpdateWatchProgress struct {
	StreamID  string
	UserID    string
	Progress  int64 // in seconds
	Completed bool
}

type UpdateWatchProgressHandler struct {
	streams domain.StreamRepository
}

func NewUpdateWatchProgressHandler(streams domain.StreamRepository) UpdateWatchProgressHandler {
	return UpdateWatchProgressHandler{
		streams: streams,
	}
}

func (h UpdateWatchProgressHandler) UpdateWatchProgress(ctx context.Context, cmd UpdateWatchProgress) error {
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	_, err = stream.UpdateWatchProgress(cmd.UserID, cmd.Progress, cmd.Completed)
	if err != nil {
		return err
	}

	return h.streams.Save(ctx, stream)
}