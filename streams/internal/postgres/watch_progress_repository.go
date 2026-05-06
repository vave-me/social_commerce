package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"middleman/internal/postgres"

	"github.com/stackus/errors"
)

// WatchProgressItem represents a user's watch progress for a stream
type WatchProgressItem struct {
	ID            string
	UserID        string
	StreamID      string
	Progress      int64 // seconds watched
	TotalDuration int64 // total duration in seconds
	Completed     bool
	LastPosition  int64 // last position in seconds
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// WatchProgressRepository handles watch progress operations
type WatchProgressRepository struct {
	tableName string
	db        postgres.DB
}

// NewWatchProgressRepository creates a new watch progress repository
func NewWatchProgressRepository(tableName string, db postgres.DB) WatchProgressRepository {
	return WatchProgressRepository{
		tableName: tableName,
		db:        db,
	}
}

// UpdateProgress updates or creates watch progress for a user and stream
func (r WatchProgressRepository) UpdateProgress(
	ctx context.Context,
	userID, streamID string,
	position, totalDuration int64,
) error {
	const query = `
		INSERT INTO %s (
			id, user_id, stream_id, 
			progress, total_duration, last_position, completed,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id, stream_id) 
		DO UPDATE SET 
			progress = GREATEST(watch_progress.progress, EXCLUDED.progress),
			total_duration = EXCLUDED.total_duration,
			last_position = EXCLUDED.last_position,
			completed = CASE 
				WHEN EXCLUDED.last_position >= EXCLUDED.total_duration * 0.95 THEN true 
				ELSE watch_progress.completed 
			END,
			updated_at = EXCLUDED.updated_at
	`

	id := fmt.Sprintf("%s_%s_%d", userID, streamID, time.Now().Unix())
	now := time.Now()
	
	// Mark as completed if watched 95% or more
	completed := position >= int64(float64(totalDuration)*0.95)

	_, err := r.db.ExecContext(ctx, r.table(query),
		id, userID, streamID,
		position, totalDuration, position, completed,
		now, now,
	)
	return errors.Wrap(err, "updating watch progress")
}

// GetProgress retrieves watch progress for a user and stream
func (r WatchProgressRepository) GetProgress(
	ctx context.Context,
	userID, streamID string,
) (*WatchProgressItem, error) {
	const query = `
		SELECT id, user_id, stream_id,
			progress, total_duration, completed, last_position,
			created_at, updated_at
		FROM %s
		WHERE user_id = $1 AND stream_id = $2
	`

	var progress WatchProgressItem
	err := r.db.QueryRowContext(ctx, r.table(query), userID, streamID).Scan(
		&progress.ID,
		&progress.UserID,
		&progress.StreamID,
		&progress.Progress,
		&progress.TotalDuration,
		&progress.Completed,
		&progress.LastPosition,
		&progress.CreatedAt,
		&progress.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.Wrap(errors.ErrNotFound, "watch progress not found")
	}
	if err != nil {
		return nil, errors.Wrap(err, "getting watch progress")
	}

	return &progress, nil
}

// GetUserProgress retrieves all watch progress for a user
func (r WatchProgressRepository) GetUserProgress(
	ctx context.Context,
	userID string,
	onlyIncomplete bool,
	limit, offset int,
) ([]*WatchProgressItem, int64, error) {
	query := `
		SELECT id, user_id, stream_id,
			progress, total_duration, completed, last_position,
			created_at, updated_at
		FROM %s
		WHERE user_id = $1`
	
	args := []interface{}{userID}
	argCount := 1

	if onlyIncomplete {
		query += " AND completed = false"
	}

	query += " ORDER BY updated_at DESC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, limit)
	
	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, offset)

	rows, err := r.db.QueryContext(ctx, r.table(query), args...)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying user progress")
	}
	defer rows.Close()

	var items []*WatchProgressItem
	for rows.Next() {
		var progress WatchProgressItem
		err := rows.Scan(
			&progress.ID,
			&progress.UserID,
			&progress.StreamID,
			&progress.Progress,
			&progress.TotalDuration,
			&progress.Completed,
			&progress.LastPosition,
			&progress.CreatedAt,
			&progress.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning watch progress")
		}

		items = append(items, &progress)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE user_id = $1", r.tableName)
	countArgs := []interface{}{userID}
	
	if onlyIncomplete {
		countQuery += " AND completed = false"
	}
	
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting user progress")
	}

	return items, total, nil
}

// GetContinueWatching retrieves streams to continue watching for a user
func (r WatchProgressRepository) GetContinueWatching(
	ctx context.Context,
	userID string,
	limit int,
) ([]*WatchProgressItem, error) {
	const query = `
		SELECT id, user_id, stream_id,
			progress, total_duration, completed, last_position,
			created_at, updated_at
		FROM %s
		WHERE user_id = $1 
			AND completed = false
			AND last_position > 0
			AND last_position < total_duration * 0.95
		ORDER BY updated_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), userID, limit)
	if err != nil {
		return nil, errors.Wrap(err, "querying continue watching")
	}
	defer rows.Close()

	var items []*WatchProgressItem
	for rows.Next() {
		var progress WatchProgressItem
		err := rows.Scan(
			&progress.ID,
			&progress.UserID,
			&progress.StreamID,
			&progress.Progress,
			&progress.TotalDuration,
			&progress.Completed,
			&progress.LastPosition,
			&progress.CreatedAt,
			&progress.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning watch progress")
		}

		items = append(items, &progress)
	}

	return items, nil
}

// MarkCompleted marks a stream as completed for a user
func (r WatchProgressRepository) MarkCompleted(
	ctx context.Context,
	userID, streamID string,
) error {
	const query = `
		UPDATE %s
		SET completed = true, 
			progress = total_duration,
			last_position = total_duration,
			updated_at = $3
		WHERE user_id = $1 AND stream_id = $2
	`

	_, err := r.db.ExecContext(ctx, r.table(query), userID, streamID, time.Now())
	return errors.Wrap(err, "marking stream as completed")
}

// ResetProgress resets watch progress for a user and stream
func (r WatchProgressRepository) ResetProgress(
	ctx context.Context,
	userID, streamID string,
) error {
	const query = `
		UPDATE %s
		SET progress = 0, 
			last_position = 0,
			completed = false,
			updated_at = $3
		WHERE user_id = $1 AND stream_id = $2
	`

	_, err := r.db.ExecContext(ctx, r.table(query), userID, streamID, time.Now())
	return errors.Wrap(err, "resetting watch progress")
}

// DeleteProgress deletes watch progress for a user and stream
func (r WatchProgressRepository) DeleteProgress(
	ctx context.Context,
	userID, streamID string,
) error {
	const query = `
		DELETE FROM %s
		WHERE user_id = $1 AND stream_id = $2
	`

	_, err := r.db.ExecContext(ctx, r.table(query), userID, streamID)
	return errors.Wrap(err, "deleting watch progress")
}

// GetStreamStatistics gets aggregated statistics for a stream
func (r WatchProgressRepository) GetStreamStatistics(
	ctx context.Context,
	streamID string,
) (totalViews int64, avgWatchTime float64, completionRate float64, err error) {
	const query = `
		SELECT 
			COUNT(*) as total_views,
			AVG(progress) as avg_watch_time,
			AVG(CASE WHEN completed THEN 1.0 ELSE 0.0 END) * 100 as completion_rate
		FROM %s
		WHERE stream_id = $1
	`

	var avgWatchTimeNull sql.NullFloat64
	var completionRateNull sql.NullFloat64

	err = r.db.QueryRowContext(ctx, r.table(query), streamID).Scan(
		&totalViews,
		&avgWatchTimeNull,
		&completionRateNull,
	)
	if err != nil {
		return 0, 0, 0, errors.Wrap(err, "getting stream statistics")
	}

	if avgWatchTimeNull.Valid {
		avgWatchTime = avgWatchTimeNull.Float64
	}
	if completionRateNull.Valid {
		completionRate = completionRateNull.Float64
	}

	return totalViews, avgWatchTime, completionRate, nil
}

// Helper method to format table name
func (r WatchProgressRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}