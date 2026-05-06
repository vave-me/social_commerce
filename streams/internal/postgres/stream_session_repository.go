package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"middleman/internal/postgres"
	"middleman/streams/internal/domain"

	"github.com/stackus/errors"
)

type StreamSessionRepository struct {
	tableName string
	db        postgres.DB
}

var _ domain.StreamSessionRepository = (*StreamSessionRepository)(nil)

func NewStreamSessionRepository(tableName string, db postgres.DB) StreamSessionRepository {
	return StreamSessionRepository{
		tableName: tableName,
		db:        db,
	}
}

// ValidateStreamKey validates a stream key and returns stream information
func (r StreamSessionRepository) ValidateStreamKey(ctx context.Context, streamKey string) (*domain.StreamKeyValidation, error) {
	if streamKey == "" {
		return &domain.StreamKeyValidation{Valid: false}, errors.ErrBadRequest.Msg("stream key is required")
	}

	const query = `
		SELECT 
			ss.stream_id, 
			ss.user_id,
			ss.status,
			ss.expires_at,
			CASE 
				WHEN ss.last_validated_at IS NULL THEN true
				WHEN EXTRACT(EPOCH FROM (NOW() - ss.last_validated_at)) > 5 THEN true
				ELSE false
			END as can_validate
		FROM stream_sessions ss
		WHERE ss.stream_key = $1
			AND ss.status IN ('pending', 'active')
		LIMIT 1
	`

	var streamID, userID, status string
	var expiresAt sql.NullTime
	var canValidate bool

	err := r.db.QueryRowContext(ctx, query, streamKey).Scan(
		&streamID, &userID, &status, &expiresAt, &canValidate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return &domain.StreamKeyValidation{Valid: false}, nil
		}
		return nil, errors.Wrap(err, "querying stream key")
	}

	// Check if key has expired
	if expiresAt.Valid && expiresAt.Time.Before(time.Now()) {
		return &domain.StreamKeyValidation{Valid: false}, nil
	}

	// Check rate limiting
	if !canValidate {
		return nil, errors.ErrTooManyRequests.Msg("rate limit exceeded for stream key validation")
	}

	// Update last validation timestamp
	updateQuery := `
		UPDATE stream_sessions
		SET last_validated_at = NOW(),
		    updated_at = NOW()
		WHERE stream_key = $1
	`
	_, err = r.db.ExecContext(ctx, updateQuery, streamKey)
	if err != nil {
		// Log but don't fail validation
		fmt.Printf("Warning: failed to update validation timestamp: %v\n", err)
	}

	return &domain.StreamKeyValidation{
		Valid:    true,
		StreamID: streamID,
		UserID:   userID,
		Status:   status,
	}, nil
}

// GetStreamSession retrieves a stream session by stream and session IDs
func (r StreamSessionRepository) GetStreamSession(ctx context.Context, streamID, sessionID string) (*domain.StreamSession, error) {
	const query = `
		SELECT 
			id,
			stream_id,
			session_id,
			user_id,
			status,
			started_at,
			ended_at,
			COALESCE(duration, 0),
			COALESCE(viewer_count, 0),
			COALESCE(peak_viewers, 0),
			stream_key,
			COALESCE(rtmp_url, ''),
			COALESCE(srt_url, ''),
			COALESCE(hls_url, '')
		FROM stream_sessions
		WHERE stream_id = $1 
		AND ($2 = '' OR session_id = $2)
		ORDER BY created_at DESC
		LIMIT 1
	`

	var session domain.StreamSession
	var startedAt, endedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, streamID, sessionID).Scan(
		&session.ID,
		&session.StreamID,
		&session.SessionID,
		&session.UserID,
		&session.Status,
		&startedAt,
		&endedAt,
		&session.Duration,
		&session.ViewerCount,
		&session.PeakViewers,
		&session.StreamKey,
		&session.RtmpURL,
		&session.SrtURL,
		&session.HlsURL,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrNotFound.Msgf("stream session not found")
		}
		return nil, errors.Wrap(err, "querying stream session")
	}

	// Convert nullable times
	if startedAt.Valid {
		session.StartedAt = &startedAt.Time
	}
	if endedAt.Valid {
		session.EndedAt = &endedAt.Time
	}

	// Calculate duration if still running
	if session.Status == "active" && session.StartedAt != nil {
		session.Duration = int64(time.Since(*session.StartedAt).Seconds())
	}

	return &session, nil
}

// CreateStreamSession creates a new stream session
func (r StreamSessionRepository) CreateStreamSession(ctx context.Context, session *domain.StreamSession) error {
	const query = `
		INSERT INTO stream_sessions (
			id, stream_id, session_id, user_id, status,
			stream_key, rtmp_url, srt_url, hls_url,
			expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	now := time.Now()
	expiresAt := now.Add(24 * time.Hour) // Stream key expires in 24 hours
	if session.ExpiresAt != nil {
		expiresAt = *session.ExpiresAt
	}
	
	_, err := r.db.ExecContext(ctx, query,
		session.ID,
		session.StreamID,
		session.SessionID,
		session.UserID,
		session.Status,
		session.StreamKey,
		session.RtmpURL,
		session.SrtURL,
		session.HlsURL,
		expiresAt,
		now,
		now,
	)

	return errors.Wrap(err, "creating stream session")
}

// UpdateStreamSession updates an existing stream session
func (r StreamSessionRepository) UpdateStreamSession(ctx context.Context, session *domain.StreamSession) error {
	const query = `
		UPDATE stream_sessions
		SET status = $2,
		    started_at = $3,
		    ended_at = $4,
		    duration = $5,
		    viewer_count = $6,
		    peak_viewers = $7,
		    updated_at = $8
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query,
		session.ID,
		session.Status,
		session.StartedAt,
		session.EndedAt,
		session.Duration,
		session.ViewerCount,
		session.PeakViewers,
		time.Now(),
	)

	return errors.Wrap(err, "updating stream session")
}

// GetActiveStreamSession gets the currently active session for a stream
func (r StreamSessionRepository) GetActiveStreamSession(ctx context.Context, streamID string) (*domain.StreamSession, error) {
	return r.GetStreamSession(ctx, streamID, "")
}

func (r StreamSessionRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}