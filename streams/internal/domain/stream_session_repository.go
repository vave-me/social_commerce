package domain

import (
	"context"
	"time"
)

// StreamSessionRepository defines the interface for stream session operations
type StreamSessionRepository interface {
	// ValidateStreamKey validates a stream key and returns validation result
	ValidateStreamKey(ctx context.Context, streamKey string) (*StreamKeyValidation, error)
	
	// GetStreamSession retrieves a stream session by stream and session IDs
	GetStreamSession(ctx context.Context, streamID, sessionID string) (*StreamSession, error)
	
	// GetActiveStreamSession gets the currently active session for a stream
	GetActiveStreamSession(ctx context.Context, streamID string) (*StreamSession, error)
	
	// CreateStreamSession creates a new stream session
	CreateStreamSession(ctx context.Context, session *StreamSession) error
	
	// UpdateStreamSession updates an existing stream session
	UpdateStreamSession(ctx context.Context, session *StreamSession) error
}

// StreamKeyValidation represents the result of stream key validation
type StreamKeyValidation struct {
	Valid    bool
	StreamID string
	UserID   string
	Status   string
}

// StreamSession represents a streaming session
type StreamSession struct {
	ID          string
	StreamID    string
	SessionID   string
	UserID      string
	Status      string
	StartedAt   *time.Time
	EndedAt     *time.Time
	ExpiresAt   *time.Time
	Duration    int64
	ViewerCount int64
	PeakViewers int64
	StreamKey   string
	RtmpURL     string
	SrtURL      string
	HlsURL      string
}