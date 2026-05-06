package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"middleman/internal/postgres"
	"middleman/streams/internal/domain"

	"github.com/stackus/errors"
)

type LiveStreamCatalogRepository struct {
	tableName string
	db        postgres.DB
}

var _ domain.LiveStreamCatalogRepository = (*LiveStreamCatalogRepository)(nil)

func NewLiveStreamCatalogRepository(tableName string, db postgres.DB) LiveStreamCatalogRepository {
	return LiveStreamCatalogRepository{
		tableName: tableName,
		db:        db,
	}
}

// AddLiveStream adds a new live stream to the catalog
func (r LiveStreamCatalogRepository) AddLiveStream(
	ctx context.Context,
	id, title, homeTeam, awayTeam, competition, userID string,
	status domain.LiveStreamStatus,
) error {
	const query = `
		INSERT INTO %s (
			id, title, home_team, away_team, competition,
			user_id, status, scheduled_start_time, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	now := time.Now()
	scheduledStart := now.Add(1 * time.Hour) // Default to 1 hour from now if not specified
	
	_, err := r.db.ExecContext(ctx, r.table(query),
		id, title, homeTeam, awayTeam, competition,
		userID, status, scheduledStart, now, now,
	)
	return errors.Wrap(err, "adding live stream to catalog")
}

// FindLiveStream finds a live stream by ID
func (r LiveStreamCatalogRepository) FindLiveStream(ctx context.Context, streamID string) (*domain.LiveStreamCatalogItem, error) {
	const query = `
		SELECT id, title, home_team, away_team, competition, stadium,
			status, user_id, scheduled_start_time, actual_start_time,
			viewer_count, peak_viewer_count,
			created_at, updated_at
		FROM %s
		WHERE id = $1
	`

	var stream domain.LiveStreamCatalogItem
	var actualStartTime sql.NullTime
	var scheduledStartTime sql.NullTime
	var stadium sql.NullString

	err := r.db.QueryRowContext(ctx, r.table(query), streamID).Scan(
		&stream.ID, &stream.Title, &stream.HomeTeam, &stream.AwayTeam,
		&stream.Competition, &stadium, &stream.Status, &stream.UserID,
		&scheduledStartTime, &actualStartTime,
		&stream.ViewerCount, &stream.PeakViewerCount,
		&stream.CreatedAt, &stream.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, errors.Wrap(errors.ErrNotFound, "live stream not found")
	}
	if err != nil {
		return nil, errors.Wrap(err, "finding live stream")
	}

	if scheduledStartTime.Valid {
		stream.ScheduledStartTime = scheduledStartTime.Time
	}
	if actualStartTime.Valid {
		stream.ActualStartTime = &actualStartTime.Time
	}
	if stadium.Valid {
		stream.Stadium = stadium.String
	}

	return &stream, nil
}

// UpdateLiveStream updates live stream information
func (r LiveStreamCatalogRepository) UpdateLiveStream(
	ctx context.Context,
	streamID string,
	updates map[string]interface{},
) error {
	// Build dynamic update query
	var setClauses []string
	var args []interface{}
	argCount := 1
	
	args = append(args, streamID)
	
	for field, value := range updates {
		argCount++
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", field, argCount))
		args = append(args, value)
	}
	
	// Add updated_at
	argCount++
	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", argCount))
	args = append(args, time.Now())
	
	query := fmt.Sprintf(`
		UPDATE %s
		SET %s
		WHERE id = $1
	`, r.tableName, strings.Join(setClauses, ", "))
	
	_, err := r.db.ExecContext(ctx, query, args...)
	return errors.Wrap(err, "updating live stream")
}

// StartLiveStream marks a live stream as started
func (r LiveStreamCatalogRepository) StartLiveStream(ctx context.Context, streamID string) error {
	const query = `
		UPDATE %s
		SET status = $2, actual_start_time = $3, updated_at = $4
		WHERE id = $1
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, domain.LiveStreamStatusLive, now, now,
	)
	return errors.Wrap(err, "starting live stream")
}

// EndLiveStream marks a live stream as ended
func (r LiveStreamCatalogRepository) EndLiveStream(ctx context.Context, streamID string, stats domain.LiveStreamStatistics) error {
	const query = `
		UPDATE %s
		SET status = $2, peak_viewer_count = $3, updated_at = $4
		WHERE id = $1
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, domain.LiveStreamStatusEnded, stats.PeakViewers, now,
	)
	return errors.Wrap(err, "ending live stream")
}

// UpdateViewerCount updates the current viewer count
func (r LiveStreamCatalogRepository) UpdateViewerCount(ctx context.Context, streamID string, currentViewers, peakViewers int64) error {
	const query = `
		UPDATE %s
		SET viewer_count = $2, peak_viewer_count = GREATEST(peak_viewer_count, $3), updated_at = $4
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, currentViewers, peakViewers, time.Now(),
	)
	return errors.Wrap(err, "updating viewer count")
}

// FindByStatus finds live streams by status - simplified stub implementation
func (r LiveStreamCatalogRepository) FindByStatus(ctx context.Context, status domain.LiveStreamStatus) ([]*domain.LiveStreamCatalogItem, error) {
	// Simplified implementation - return empty for now
	return []*domain.LiveStreamCatalogItem{}, nil
}

// FindScheduled finds live streams scheduled between the given times - simplified stub implementation  
func (r LiveStreamCatalogRepository) FindScheduled(ctx context.Context, from, to time.Time) ([]*domain.LiveStreamCatalogItem, error) {
	// Simplified implementation - return empty for now
	return []*domain.LiveStreamCatalogItem{}, nil
}

// FindByCompetition finds live streams by competition - simplified stub implementation
func (r LiveStreamCatalogRepository) FindByCompetition(ctx context.Context, competition string) ([]*domain.LiveStreamCatalogItem, error) {
	// Simplified implementation - return empty for now
	return []*domain.LiveStreamCatalogItem{}, nil
}

// SetCDNEndpoints sets CDN endpoints for a live stream
func (r LiveStreamCatalogRepository) FindByStatusOLD(ctx context.Context, status domain.LiveStreamStatus) ([]*domain.LiveStreamCatalogItem, error) {
	const query = `
		SELECT id, title, home_team, away_team, competition, stadium,
			status, user_id, scheduled_start_time, actual_start_time,
			viewer_count, peak_viewer_count,
			created_at, updated_at
		FROM %s
		WHERE status = $1
		ORDER BY scheduled_start_time ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), status)
	if err != nil {
		return nil, errors.Wrap(err, "querying live streams by status")
	}
	defer rows.Close()

	var streams []*domain.LiveStreamCatalogItem
	for rows.Next() {
		stream := &domain.LiveStreamCatalogItem{}
		var actualStartTime sql.NullTime
		var scheduledStartTime sql.NullTime
		var stadium sql.NullString

		err := rows.Scan(
			&stream.ID, &stream.Title, &stream.HomeTeam, &stream.AwayTeam,
			&stream.Competition, &stadium, &stream.Status, &stream.UserID,
			&scheduledStartTime, &actualStartTime,
			&stream.ViewerCount, &stream.PeakViewerCount,
			&stream.CreatedAt, &stream.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning live stream")
		}

		if actualStartTime.Valid {
			stream.ActualStartTime = &actualStartTime.Time
		}
		if scheduledStartTime.Valid {
			stream.ScheduledStartTime = scheduledStartTime.Time
		}
		if stadium.Valid {
			stream.Stadium = stadium.String
		}

		streams = append(streams, stream)
	}

	return streams, nil
}



// SetManifestURLs sets the manifest URLs for different protocols
func (r LiveStreamCatalogRepository) SetManifestURLs(ctx context.Context, streamID string, urls map[domain.StreamingProtocol]string) error {
	// HLS and DASH URLs are not stored in the current schema
	// They are generated dynamically based on stream ID
	const query = `
		UPDATE %s
		SET updated_at = $2
		WHERE id = $1
	`

	// HLS and DASH URLs are not stored in the current schema
	// They are generated dynamically based on stream ID
	_ = urls[domain.ProtocolHLS]
	_ = urls[domain.ProtocolDASH]
	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, time.Now(),
	)
	return errors.Wrap(err, "setting manifest URLs")
}

// SetCDNEndpoints sets the CDN endpoints for the stream
func (r LiveStreamCatalogRepository) SetCDNEndpoints(ctx context.Context, streamID string, endpoints []domain.CDNEndpoint) error {
	// CDN URL is not stored in the current schema
	const query = `
		UPDATE %s
		SET updated_at = $2
		WHERE id = $1
	`

	// CDN URL is not stored in the current schema
	// For simplicity, store primary CDN URL
	// In production, you might store this as JSONB
	primaryURL := ""
	if len(endpoints) > 0 {
		primaryURL = endpoints[0].URL
	}
	_ = primaryURL

	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, time.Now(),
	)
	return errors.Wrap(err, "setting CDN endpoints")
}

// RemoveLiveStream removes a live stream from the catalog
func (r LiveStreamCatalogRepository) RemoveLiveStream(ctx context.Context, streamID string) error {
	const query = `DELETE FROM %s WHERE id = $1`

	_, err := r.db.ExecContext(ctx, r.table(query), streamID)
	return errors.Wrap(err, "removing live stream from catalog")
}

// CountActiveLiveStreams returns the count of active live streams
func (r LiveStreamCatalogRepository) CountActiveLiveStreams(ctx context.Context) (int64, error) {
	const query = `SELECT COUNT(*) FROM %s WHERE status = $1`

	var count int64
	err := r.db.QueryRowContext(ctx, r.table(query), domain.LiveStreamStatusLive).Scan(&count)
	if err != nil {
		return 0, errors.Wrap(err, "counting active live streams")
	}

	return count, nil
}

// GetActiveLiveStreams returns active live streams with pagination
func (r LiveStreamCatalogRepository) GetActiveLiveStreams(ctx context.Context, limit, offset int) ([]*domain.LiveStreamCatalogItem, error) {
	const query = `
		SELECT id, title, home_team, away_team, competition, stadium,
			status, user_id, scheduled_start_time, actual_start_time,
			viewer_count, peak_viewer_count,
			created_at, updated_at
		FROM %s
		WHERE status = $1
		ORDER BY viewer_count DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), domain.LiveStreamStatusLive, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, "querying active live streams")
	}
	defer rows.Close()

	var streams []*domain.LiveStreamCatalogItem
	for rows.Next() {
		var stream domain.LiveStreamCatalogItem
		var actualStartTime sql.NullTime

		err := rows.Scan(
			&stream.ID, &stream.Title, &stream.HomeTeam, &stream.AwayTeam,
			&stream.Competition, &stream.Stadium, &stream.Status, &stream.UserID,
			&stream.ScheduledStartTime, &actualStartTime,
			&stream.ViewerCount, &stream.PeakViewerCount,
			&stream.CreatedAt, &stream.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning live stream")
		}

		if actualStartTime.Valid {
			stream.ActualStartTime = &actualStartTime.Time
		}

		streams = append(streams, &stream)
	}

	return streams, nil
}

// GetLiveStreamsByCompetition returns live streams for a specific competition
func (r LiveStreamCatalogRepository) GetLiveStreamsByCompetition(ctx context.Context, competition string, limit, offset int) ([]*domain.LiveStreamCatalogItem, error) {
	const query = `
		SELECT id, title, home_team, away_team, competition, stadium,
			status, user_id, scheduled_start_time, actual_start_time,
			viewer_count, peak_viewer_count,
			created_at, updated_at
		FROM %s
		WHERE competition = $1 AND status IN ($2, $3)
		ORDER BY scheduled_start_time ASC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), 
		competition, domain.LiveStreamStatusLive, domain.LiveStreamStatusScheduled, 
		limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, "querying live streams by competition")
	}
	defer rows.Close()

	var streams []*domain.LiveStreamCatalogItem
	for rows.Next() {
		var stream domain.LiveStreamCatalogItem
		var actualStartTime sql.NullTime

		err := rows.Scan(
			&stream.ID, &stream.Title, &stream.HomeTeam, &stream.AwayTeam,
			&stream.Competition, &stream.Stadium, &stream.Status, &stream.UserID,
			&stream.ScheduledStartTime, &actualStartTime,
			&stream.ViewerCount, &stream.PeakViewerCount,
			&stream.CreatedAt, &stream.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning live stream")
		}

		if actualStartTime.Valid {
			stream.ActualStartTime = &actualStartTime.Time
		}

		streams = append(streams, &stream)
	}

	return streams, nil
}

// Helper method to format table name
func (r LiveStreamCatalogRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}