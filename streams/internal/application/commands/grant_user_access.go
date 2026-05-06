package commands

import (
	"context"
	"time"
	"middleman/streams/internal/domain"
)

type GrantUserAccess struct {
	StreamID   string
	UserID     string
	AccessType domain.AccessType
	Duration   int64 // in hours
}

type GrantUserAccessHandler struct {
	streams domain.StreamRepository
}

func NewGrantUserAccessHandler(streams domain.StreamRepository) GrantUserAccessHandler {
	return GrantUserAccessHandler{
		streams: streams,
	}
}

func (h GrantUserAccessHandler) GrantUserAccess(ctx context.Context, cmd GrantUserAccess) error {
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	// Convert duration in hours to expiry time
	var expiresAt *time.Time
	if cmd.Duration > 0 {
		expiry := time.Now().Add(time.Duration(cmd.Duration) * time.Hour)
		expiresAt = &expiry
	}
	
	_, err = stream.GrantUserAccess(cmd.UserID, cmd.AccessType, expiresAt)
	if err != nil {
		return err
	}

	return h.streams.Save(ctx, stream)
}