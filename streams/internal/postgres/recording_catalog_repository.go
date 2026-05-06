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

// RecordingCatalogItem represents a recording in the catalog (read model)
type RecordingCatalogItem struct {
	ID            string
	StreamID      string
	Title         string
	Description   string
	Thumbnail     string
	Duration      int
	FileSize      int64
	FilePath      string
	VideoCodec    string
	AudioCodec    string
	Resolution    string
	Bitrate       int
	Language      string
	Subtitles     []string
	Tags          []string
	Categories    []string
	AccessLevel   string
	Price         float64
	ValidUntil    *time.Time
	Status        string
	PublishedAt   *time.Time
	Views         int64
	Likes         int64
	Dislikes      int64
	AverageRating float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// RecordingCatalogRepository handles recording catalog operations
type RecordingCatalogRepository struct {
	tableName string
	db        postgres.DB
}

// NewRecordingCatalogRepository creates a new recording catalog repository
func NewRecordingCatalogRepository(tableName string, db postgres.DB) RecordingCatalogRepository {
	return RecordingCatalogRepository{
		tableName: tableName,
		db:        db,
	}
}

// AddRecording adds a new recording to the catalog
func (r RecordingCatalogRepository) AddRecording(
	ctx context.Context,
	id, streamID, title, description string,
	duration int,
	fileSize int64,
) error {
	const query = `
		INSERT INTO %s (
			id, stream_id, title, description, thumbnail,
			duration, file_size, file_path,
			video_codec, audio_codec, resolution, bitrate,
			language, subtitles, tags, categories,
			access_level, price, status,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query),
		id, streamID, title, description, "", // empty thumbnail
		duration, fileSize, "", // empty file_path
		"", "", "", 0, // empty video/audio codec, resolution, bitrate
		"", "", "", "", // empty language, subtitles, tags, categories
		"public", 0.0, "draft", // default access_level, price, status
		now, now,
	)
	return errors.Wrap(err, "adding recording to catalog")
}

// Find retrieves a recording by ID
func (r RecordingCatalogRepository) Find(ctx context.Context, recordingID string) (*RecordingCatalogItem, error) {
	const query = `
		SELECT id, stream_id, title, description, thumbnail,
			duration, file_size, file_path,
			video_codec, audio_codec, resolution, bitrate,
			language, subtitles, tags, categories,
			access_level, price, valid_until,
			status, published_at,
			views, likes, dislikes, average_rating,
			created_at, updated_at
		FROM %s
		WHERE id = $1 AND deleted_at IS NULL
	`

	var recording RecordingCatalogItem
	var subtitles, tags, categories string
	var validUntil, publishedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, r.table(query), recordingID).Scan(
		&recording.ID,
		&recording.StreamID,
		&recording.Title,
		&recording.Description,
		&recording.Thumbnail,
		&recording.Duration,
		&recording.FileSize,
		&recording.FilePath,
		&recording.VideoCodec,
		&recording.AudioCodec,
		&recording.Resolution,
		&recording.Bitrate,
		&recording.Language,
		&subtitles,
		&tags,
		&categories,
		&recording.AccessLevel,
		&recording.Price,
		&validUntil,
		&recording.Status,
		&publishedAt,
		&recording.Views,
		&recording.Likes,
		&recording.Dislikes,
		&recording.AverageRating,
		&recording.CreatedAt,
		&recording.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.Wrap(domain.ErrRecordingNotFound, "recording not found")
	}
	if err != nil {
		return nil, errors.Wrap(err, "finding recording")
	}

	// Convert comma-separated strings to arrays
	if subtitles != "" {
		recording.Subtitles = strings.Split(subtitles, ",")
	}
	if tags != "" {
		recording.Tags = strings.Split(tags, ",")
	}
	if categories != "" {
		recording.Categories = strings.Split(categories, ",")
	}

	// Set nullable fields
	if validUntil.Valid {
		recording.ValidUntil = &validUntil.Time
	}
	if publishedAt.Valid {
		recording.PublishedAt = &publishedAt.Time
	}

	return &recording, nil
}

// UpdateRecordingMetadata updates recording metadata
func (r RecordingCatalogRepository) UpdateRecordingMetadata(
	ctx context.Context,
	recordingID, title, description, thumbnail string,
) error {
	const query = `
		UPDATE %s
		SET title = $2, description = $3, thumbnail = $4, updated_at = $5
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		recordingID, title, description, thumbnail, time.Now(),
	)
	return errors.Wrap(err, "updating recording metadata")
}

// UpdateRecordingTechnicalMetadata updates technical metadata
func (r RecordingCatalogRepository) UpdateRecordingTechnicalMetadata(
	ctx context.Context,
	recordingID, videoCodec, audioCodec, resolution string,
	bitrate int,
	filePath string,
) error {
	const query = `
		UPDATE %s
		SET video_codec = $2, audio_codec = $3, resolution = $4, 
			bitrate = $5, file_path = $6, updated_at = $7
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		recordingID, videoCodec, audioCodec, resolution,
		bitrate, filePath, time.Now(),
	)
	return errors.Wrap(err, "updating recording technical metadata")
}

// UpdateRecordingContentMetadata updates content metadata
func (r RecordingCatalogRepository) UpdateRecordingContentMetadata(
	ctx context.Context,
	recordingID, language string,
	subtitles, tags, categories []string,
) error {
	const query = `
		UPDATE %s
		SET language = $2, subtitles = $3, tags = $4, categories = $5, updated_at = $6
		WHERE id = $1 AND deleted_at IS NULL
	`

	subtitlesStr := strings.Join(subtitles, ",")
	tagsStr := strings.Join(tags, ",")
	categoriesStr := strings.Join(categories, ",")

	_, err := r.db.ExecContext(ctx, r.table(query),
		recordingID, language, subtitlesStr, tagsStr, categoriesStr, time.Now(),
	)
	return errors.Wrap(err, "updating recording content metadata")
}

// UpdateRecordingAccessLevel updates access level and pricing
func (r RecordingCatalogRepository) UpdateRecordingAccessLevel(
	ctx context.Context,
	recordingID, accessLevel string,
	price float64,
	validUntil *time.Time,
) error {
	const query = `
		UPDATE %s
		SET access_level = $2, price = $3, valid_until = $4, updated_at = $5
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		recordingID, accessLevel, price, validUntil, time.Now(),
	)
	return errors.Wrap(err, "updating recording access level")
}

// PublishRecording marks a recording as published
func (r RecordingCatalogRepository) PublishRecording(ctx context.Context, recordingID string) error {
	const query = `
		UPDATE %s
		SET status = 'published', published_at = $2, updated_at = $3
		WHERE id = $1 AND deleted_at IS NULL
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query), recordingID, now, now)
	return errors.Wrap(err, "publishing recording")
}

// UnpublishRecording marks a recording as unpublished
func (r RecordingCatalogRepository) UnpublishRecording(ctx context.Context, recordingID string) error {
	const query = `
		UPDATE %s
		SET status = 'unpublished', unpublished_at = $2, updated_at = $3
		WHERE id = $1 AND deleted_at IS NULL
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query), recordingID, now, now)
	return errors.Wrap(err, "unpublishing recording")
}

// IncrementViews increments the view count
func (r RecordingCatalogRepository) IncrementViews(ctx context.Context, recordingID string) error {
	const query = `
		UPDATE %s
		SET views = views + 1, updated_at = $2
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.table(query), recordingID, time.Now())
	return errors.Wrap(err, "incrementing recording views")
}

// UpdateRating updates the recording rating
func (r RecordingCatalogRepository) UpdateRating(
	ctx context.Context,
	recordingID string,
	likes, dislikes int64,
	averageRating float64,
) error {
	const query = `
		UPDATE %s
		SET likes = $2, dislikes = $3, average_rating = $4, updated_at = $5
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		recordingID, likes, dislikes, averageRating, time.Now(),
	)
	return errors.Wrap(err, "updating recording rating")
}

// GetPublishedRecordings retrieves published recordings with pagination
func (r RecordingCatalogRepository) GetPublishedRecordings(ctx context.Context, limit, offset int) ([]*RecordingCatalogItem, int64, error) {
	const query = `
		SELECT id, stream_id, title, description, thumbnail,
			duration, file_size, file_path,
			video_codec, audio_codec, resolution, bitrate,
			language, subtitles, tags, categories,
			access_level, price, valid_until,
			status, published_at,
			views, likes, dislikes, average_rating,
			created_at, updated_at
		FROM %s
		WHERE status = 'published' AND deleted_at IS NULL
		ORDER BY published_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), limit, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying published recordings")
	}
	defer rows.Close()

	recordings := make([]*RecordingCatalogItem, 0)
	for rows.Next() {
		recording := &RecordingCatalogItem{}
		var subtitles, tags, categories string
		var validUntil, publishedAt sql.NullTime

		err := rows.Scan(
			&recording.ID,
			&recording.StreamID,
			&recording.Title,
			&recording.Description,
			&recording.Thumbnail,
			&recording.Duration,
			&recording.FileSize,
			&recording.FilePath,
			&recording.VideoCodec,
			&recording.AudioCodec,
			&recording.Resolution,
			&recording.Bitrate,
			&recording.Language,
			&subtitles,
			&tags,
			&categories,
			&recording.AccessLevel,
			&recording.Price,
			&validUntil,
			&recording.Status,
			&publishedAt,
			&recording.Views,
			&recording.Likes,
			&recording.Dislikes,
			&recording.AverageRating,
			&recording.CreatedAt,
			&recording.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning recording")
		}

		// Convert comma-separated strings to arrays
		if subtitles != "" {
			recording.Subtitles = strings.Split(subtitles, ",")
		}
		if tags != "" {
			recording.Tags = strings.Split(tags, ",")
		}
		if categories != "" {
			recording.Categories = strings.Split(categories, ",")
		}

		// Set nullable fields
		if validUntil.Valid {
			recording.ValidUntil = &validUntil.Time
		}
		if publishedAt.Valid {
			recording.PublishedAt = &publishedAt.Time
		}

		recordings = append(recordings, recording)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE status = 'published' AND deleted_at IS NULL", r.tableName)
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting published recordings")
	}

	return recordings, total, nil
}

// GetRecordingsByStream retrieves all recordings for a stream
func (r RecordingCatalogRepository) GetRecordingsByStream(ctx context.Context, streamID string) ([]*RecordingCatalogItem, error) {
	const query = `
		SELECT id, stream_id, title, description, thumbnail,
			duration, file_size, file_path,
			video_codec, audio_codec, resolution, bitrate,
			language, subtitles, tags, categories,
			access_level, price, valid_until,
			status, published_at,
			views, likes, dislikes, average_rating,
			created_at, updated_at
		FROM %s
		WHERE stream_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), streamID)
	if err != nil {
		return nil, errors.Wrap(err, "querying recordings by stream")
	}
	defer rows.Close()

	recordings := make([]*RecordingCatalogItem, 0)
	for rows.Next() {
		recording := &RecordingCatalogItem{}
		var subtitles, tags, categories string
		var validUntil, publishedAt sql.NullTime

		err := rows.Scan(
			&recording.ID,
			&recording.StreamID,
			&recording.Title,
			&recording.Description,
			&recording.Thumbnail,
			&recording.Duration,
			&recording.FileSize,
			&recording.FilePath,
			&recording.VideoCodec,
			&recording.AudioCodec,
			&recording.Resolution,
			&recording.Bitrate,
			&recording.Language,
			&subtitles,
			&tags,
			&categories,
			&recording.AccessLevel,
			&recording.Price,
			&validUntil,
			&recording.Status,
			&publishedAt,
			&recording.Views,
			&recording.Likes,
			&recording.Dislikes,
			&recording.AverageRating,
			&recording.CreatedAt,
			&recording.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning recording")
		}

		// Convert comma-separated strings to arrays
		if subtitles != "" {
			recording.Subtitles = strings.Split(subtitles, ",")
		}
		if tags != "" {
			recording.Tags = strings.Split(tags, ",")
		}
		if categories != "" {
			recording.Categories = strings.Split(categories, ",")
		}

		// Set nullable fields
		if validUntil.Valid {
			recording.ValidUntil = &validUntil.Time
		}
		if publishedAt.Valid {
			recording.PublishedAt = &publishedAt.Time
		}

		recordings = append(recordings, recording)
	}

	return recordings, nil
}

// RemoveRecording soft deletes a recording
func (r RecordingCatalogRepository) RemoveRecording(ctx context.Context, recordingID string) error {
	const query = `
		UPDATE %s
		SET deleted_at = $2, updated_at = $3
		WHERE id = $1 AND deleted_at IS NULL
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query), recordingID, now, now)
	return errors.Wrap(err, "removing recording from catalog")
}

// Helper method to format table name
func (r RecordingCatalogRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}