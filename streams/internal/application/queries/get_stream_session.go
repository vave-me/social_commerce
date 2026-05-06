package queries

import (
	"context"
	"fmt"
	"time"

	"middleman/streams/internal/domain"
)

type (
	GetStreamSession struct {
		StreamID  string
		SessionID string
	}

	StreamSessionResult struct {
		ID           string
		StreamID     string
		SessionID    string
		UserID       string
		Status       string
		StartedAt    *time.Time
		EndedAt      *time.Time
		Duration     int64
		ViewerCount  int64
		PeakViewers  int64
		StreamKey    string
		RtmpURL      string
		SrtURL       string
		HlsURL       string
	}

	GetStreamSessionHandler struct {
		sessionRepo domain.StreamSessionRepository
	}
)

func NewGetStreamSessionHandler(sessionRepo domain.StreamSessionRepository) GetStreamSessionHandler {
	return GetStreamSessionHandler{
		sessionRepo: sessionRepo,
	}
}

func (h GetStreamSessionHandler) GetStreamSession(ctx context.Context, query GetStreamSession) (*StreamSessionResult, error) {
	session, err := h.sessionRepo.GetStreamSession(ctx, query.StreamID, query.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get stream session: %w", err)
	}

	return &StreamSessionResult{
		ID:          session.ID,
		StreamID:    session.StreamID,
		SessionID:   session.SessionID,
		UserID:      session.UserID,
		Status:      session.Status,
		StartedAt:   session.StartedAt,
		EndedAt:     session.EndedAt,
		Duration:    session.Duration,
		ViewerCount: session.ViewerCount,
		PeakViewers: session.PeakViewers,
		StreamKey:   session.StreamKey,
		RtmpURL:     session.RtmpURL,
		SrtURL:      session.SrtURL,
		HlsURL:      session.HlsURL,
	}, nil
}

// GetActiveStreamSession gets the currently active session for a stream
func (h GetStreamSessionHandler) GetActiveStreamSession(ctx context.Context, streamID string) (*StreamSessionResult, error) {
	session, err := h.sessionRepo.GetActiveStreamSession(ctx, streamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active stream session: %w", err)
	}

	return &StreamSessionResult{
		ID:          session.ID,
		StreamID:    session.StreamID,
		SessionID:   session.SessionID,
		UserID:      session.UserID,
		Status:      session.Status,
		StartedAt:   session.StartedAt,
		EndedAt:     session.EndedAt,
		Duration:    session.Duration,
		ViewerCount: session.ViewerCount,
		PeakViewers: session.PeakViewers,
		StreamKey:   session.StreamKey,
		RtmpURL:     session.RtmpURL,
		SrtURL:      session.SrtURL,
		HlsURL:      session.HlsURL,
	}, nil
}