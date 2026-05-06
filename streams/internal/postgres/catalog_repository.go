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

type StreamCatalogRepository struct {
	tableName string
	db        postgres.DB
}

var _ domain.StreamCatalogRepository = (*StreamCatalogRepository)(nil)

func NewStreamCatalogRepository(tableName string, db postgres.DB) StreamCatalogRepository {
	return StreamCatalogRepository{
		tableName: tableName,
		db:        db,
	}
}

// AddStream adds a new stream to the catalog - matches products pattern
func (r StreamCatalogRepository) AddStream(
	ctx context.Context,
	id, name, description, userID, categoryID string,
	streamType domain.StreamType,
	tags []string,
	status domain.StreamStatus,
) error {
	const query = `
		INSERT INTO %s (
			id, name, description, user_id, category_id,
			stream_type, tags, status,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	tagsStr := strings.Join(tags, ",")
	now := time.Now()
	
	_, err := r.db.ExecContext(ctx, r.table(query),
		id, name, description, userID, categoryID,
		streamType, tagsStr, status, now, now,
	)
	return errors.Wrap(err, "adding stream to catalog")
}

// UpdateStream updates stream information in the catalog
func (r StreamCatalogRepository) UpdateStream(
	ctx context.Context,
	streamID, name, description string,
	tags []string,
) error {
	const query = `
		UPDATE %s
		SET name = $2, description = $3, tags = $4, updated_at = $5
		WHERE id = $1
	`

	tagsStr := strings.Join(tags, ",")
	
	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, name, description, tagsStr, time.Now(),
	)
	return errors.Wrap(err, "updating stream in catalog")
}

// PublishStream marks a stream as published
func (r StreamCatalogRepository) PublishStream(ctx context.Context, streamID string) error {
	const query = `
		UPDATE %s
		SET status = $2, published_at = $3, updated_at = $4
		WHERE id = $1
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, domain.StreamStatusPublished, now, now,
	)
	return errors.Wrap(err, "publishing stream")
}

// UpdateStreamStatus updates the status of a stream
func (r StreamCatalogRepository) UpdateStreamStatus(ctx context.Context, streamID string, status domain.StreamStatus) error {
	const query = `
		UPDATE %s
		SET status = $2, updated_at = $3
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, status, time.Now(),
	)
	return errors.Wrap(err, "updating stream status")
}

// ArchiveStream marks a stream as archived
func (r StreamCatalogRepository) ArchiveStream(ctx context.Context, streamID string, userID string) error {
	const query = `
		UPDATE %s
		SET status = $2, updated_at = $3
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, r.table(query),
		streamID, domain.StreamStatusArchived, time.Now(),
	)
	return errors.Wrap(err, "archiving stream")
}

// Find finds a single stream by ID
func (r StreamCatalogRepository) Find(ctx context.Context, streamID string) (*domain.CatalogStream, error) {
	const query = `
		SELECT id, name, description, user_id, category_id,
		       stream_type, tags, status, thumbnail_url, stream_url,
		       duration, view_count,
		       created_at, updated_at
		FROM %s
		WHERE id = $1
	`

	stream := &domain.CatalogStream{}
	var tags string

	err := r.db.QueryRowContext(ctx, r.table(query), streamID).Scan(
		&stream.ID,
		&stream.Name,
		&stream.Description,
		&stream.UserID,
		&stream.CategoryID,
		&stream.StreamType,
		&tags,
		&stream.Status,
		&stream.ThumbnailURL,
		&stream.StreamURL,
		&stream.Duration,
		&stream.ViewCount,
		&stream.CreatedAt,
		&stream.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(domain.ErrStreamNotFound, "stream not found")
		}
		return nil, errors.Wrap(err, "finding stream")
	}

	if tags != "" {
		stream.Tags = strings.Split(tags, ",")
	}

	return stream, nil
}

// GetStreams returns paginated streams
func (r StreamCatalogRepository) GetStreams(ctx context.Context, page, pageSize int64, sortBy, sortOrder string) ([]*domain.CatalogStream, int64, error) {
	offset := (page - 1) * pageSize

	// Build ordering clause
	orderClause := "created_at DESC" // default
	if sortBy != "" {
		mappedColumn := r.mapSortColumn(sortBy)
		orderClause = fmt.Sprintf("%s %s", mappedColumn, sortOrder)
		fmt.Printf("[STREAMS-REPO] GetStreams - Mapped sort column '%s' to '%s'\n", sortBy, mappedColumn)
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, user_id, category_id,
		       stream_type, tags, status, thumbnail_url, stream_url,
		       duration, view_count,
		       created_at, updated_at
		FROM %s
		ORDER BY %s
		LIMIT $1 OFFSET $2
	`, r.tableName, orderClause)

	rows, err := r.db.QueryContext(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying streams")
	}
	defer rows.Close()

	var streams []*domain.CatalogStream
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tags string

		err := rows.Scan(
			&stream.ID,
			&stream.Name,
			&stream.Description,
			&stream.UserID,
			&stream.CategoryID,
			&stream.StreamType,
			&tags,
			&stream.Status,
			&stream.ThumbnailURL,
			&stream.StreamURL,
			&stream.Duration,
			&stream.ViewCount,
			&stream.CreatedAt,
			&stream.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning stream")
		}

		if tags != "" {
			stream.Tags = strings.Split(tags, ",")
		}
		streams = append(streams, stream)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s", r.tableName)
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting streams")
	}

	return streams, total, nil
}

// GetStreamsByUser returns streams by a specific user
func (r StreamCatalogRepository) GetStreamsByUser(ctx context.Context, userID string, page, pageSize int64, sortBy, sortOrder string) ([]*domain.CatalogStream, int64, error) {
	offset := (page - 1) * pageSize
	
	orderClause := "created_at DESC"
	if sortBy != "" {
		mappedColumn := r.mapSortColumn(sortBy)
		orderClause = fmt.Sprintf("%s %s", mappedColumn, sortOrder)
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, user_id, category_id,
		       stream_type, tags, status, thumbnail_url, stream_url,
		       duration, view_count,
		       created_at, updated_at
		FROM %s
		WHERE user_id = $1
		ORDER BY %s
		LIMIT $2 OFFSET $3
	`, r.tableName, orderClause)

	rows, err := r.db.QueryContext(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying user streams")
	}
	defer rows.Close()

	var streams []*domain.CatalogStream
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tags string

		err := rows.Scan(
			&stream.ID,
			&stream.Name,
			&stream.Description,
			&stream.UserID,
			&stream.CategoryID,
			&stream.StreamType,
			&tags,
			&stream.Status,
			&stream.ThumbnailURL,
			&stream.StreamURL,
			&stream.Duration,
			&stream.ViewCount,
			&stream.CreatedAt,
			&stream.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning stream")
		}

		if tags != "" {
			stream.Tags = strings.Split(tags, ",")
		}
		streams = append(streams, stream)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE user_id = $1", r.tableName)
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting user streams")
	}

	return streams, total, nil
}

// GetStreamsByCategory returns streams in a specific category
func (r StreamCatalogRepository) GetStreamsByCategory(ctx context.Context, categoryID string, page, pageSize int64, sortBy, sortOrder string) ([]*domain.CatalogStream, int64, error) {
	offset := (page - 1) * pageSize
	
	orderClause := "created_at DESC"
	if sortBy != "" {
		mappedColumn := r.mapSortColumn(sortBy)
		orderClause = fmt.Sprintf("%s %s", mappedColumn, sortOrder)
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, user_id, category_id,
		       stream_type, tags, status, thumbnail_url, stream_url,
		       duration, view_count,
		       created_at, updated_at
		FROM %s
		WHERE category_id = $1 AND status = $2
		ORDER BY %s
		LIMIT $3 OFFSET $4
	`, r.tableName, orderClause)

	rows, err := r.db.QueryContext(ctx, query, categoryID, domain.StreamStatusPublished, pageSize, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying category streams")
	}
	defer rows.Close()

	var streams []*domain.CatalogStream
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tags string

		err := rows.Scan(
			&stream.ID,
			&stream.Name,
			&stream.Description,
			&stream.UserID,
			&stream.CategoryID,
			&stream.StreamType,
			&tags,
			&stream.Status,
			&stream.ThumbnailURL,
			&stream.StreamURL,
			&stream.Duration,
			&stream.ViewCount,
			&stream.CreatedAt,
			&stream.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning stream")
		}

		if tags != "" {
			stream.Tags = strings.Split(tags, ",")
		}
		streams = append(streams, stream)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE category_id = $1 AND status = $2", r.tableName)
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery, categoryID, domain.StreamStatusPublished).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting category streams")
	}

	return streams, total, nil
}

// GetTrendingStreams returns trending streams
func (r StreamCatalogRepository) GetTrendingStreams(ctx context.Context, limit int, period string) ([]*domain.CatalogStream, error) {
	// Calculate time range based on period
	var timeConstraint string
	switch period {
	case "day":
		timeConstraint = "created_at > NOW() - INTERVAL '1 day'"
	case "week":
		timeConstraint = "created_at > NOW() - INTERVAL '7 days'"
	case "month":
		timeConstraint = "created_at > NOW() - INTERVAL '30 days'"
	default:
		timeConstraint = "1=1"
	}

	query := fmt.Sprintf(`
		SELECT id, name, description, user_id, category_id,
		       stream_type, tags, status, thumbnail_url, stream_url,
		       duration, view_count,
		       created_at, updated_at
		FROM %s
		WHERE status = $1 AND %s
		ORDER BY view_count DESC, created_at DESC
		LIMIT $2
	`, r.tableName, timeConstraint)

	rows, err := r.db.QueryContext(ctx, query, domain.StreamStatusPublished, limit)
	if err != nil {
		return nil, errors.Wrap(err, "querying trending streams")
	}
	defer rows.Close()

	var streams []*domain.CatalogStream
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tags string

		err := rows.Scan(
			&stream.ID,
			&stream.Name,
			&stream.Description,
			&stream.UserID,
			&stream.CategoryID,
			&stream.StreamType,
			&tags,
			&stream.Status,
			&stream.ThumbnailURL,
			&stream.StreamURL,
			&stream.Duration,
			&stream.ViewCount,
			&stream.CreatedAt,
			&stream.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning stream")
		}

		if tags != "" {
			stream.Tags = strings.Split(tags, ",")
		}
		streams = append(streams, stream)
	}

	return streams, nil
}

// SetPricing sets stream pricing
func (r StreamCatalogRepository) SetPricing(ctx context.Context, streamID string, rentalPrice, purchasePrice int64) error {
	// Pricing is not stored in the streams table
	// In production, this would be stored in a separate pricing table
	// For now, just update the updated_at timestamp
	const query = `
		UPDATE %s 
		SET updated_at = $2
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, r.table(query), streamID, time.Now())
	return errors.Wrap(err, "setting stream pricing")
}

// IncrementViewCount increments the view count for a stream
func (r StreamCatalogRepository) IncrementViewCount(ctx context.Context, streamID string) error {
	const query = `
		UPDATE %s 
		SET view_count = view_count + 1, updated_at = $2
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, r.table(query), streamID, time.Now())
	return errors.Wrap(err, "incrementing view count")
}

// RemoveStream removes a stream from the catalog
func (r StreamCatalogRepository) RemoveStream(ctx context.Context, streamID string) error {
	const query = `DELETE FROM %s WHERE id = $1`

	_, err := r.db.ExecContext(ctx, r.table(query), streamID)
	return errors.Wrap(err, "removing stream from catalog")
}

// mapSortColumn maps user-facing sort column names to actual database column names
func (r StreamCatalogRepository) mapSortColumn(column string) string {
	switch column {
	case "title":
		// The streams table uses "name" instead of "title"
		return "name"
	case "date":
		return "created_at"
	case "views":
		return "view_count"
	case "rating":
		return "rating"
	default:
		// Return the column as-is if not explicitly mapped
		return column
	}
}

// GetCatalog returns a catalog of streams based on filters
func (r StreamCatalogRepository) GetCatalog(ctx context.Context, filters domain.CatalogFilters) (*domain.StreamCatalog, error) {
	// Build query with filters
	query := `SELECT id, name, description, user_id, category_id, stream_type, tags, status, 
		thumbnail_url, stream_url, duration, view_count, created_at, updated_at 
		FROM %s WHERE status = $1`
	
	args := []interface{}{domain.StreamStatusPublished}
	argCount := 1
	
	// Add filters
	if filters.Category != "" {
		argCount++
		query += fmt.Sprintf(" AND category_id = $%d", argCount)
		args = append(args, filters.Category)
	}
	
	if filters.StreamType != "" {
		argCount++
		query += fmt.Sprintf(" AND stream_type = $%d", argCount)
		args = append(args, filters.StreamType)
	}
	
	// Add sorting
	if filters.SortBy != "" {
		sortColumn := r.mapSortColumn(filters.SortBy)
		query += fmt.Sprintf(" ORDER BY %s %s", sortColumn, filters.SortOrder)
	} else {
		query += " ORDER BY created_at DESC"
	}
	
	// Execute query
	rows, err := r.db.QueryContext(ctx, r.table(query), args...)
	if err != nil {
		return nil, errors.Wrap(err, "querying catalog")
	}
	defer rows.Close()
	
	streams := make([]*domain.CatalogStream, 0)
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tagsStr string
		
		err := rows.Scan(
			&stream.ID, &stream.Name, &stream.Description, &stream.UserID, &stream.CategoryID,
			&stream.StreamType, &tagsStr, &stream.Status, &stream.ThumbnailURL, &stream.StreamURL,
			&stream.Duration, &stream.ViewCount, &stream.CreatedAt, &stream.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning stream")
		}
		
		if tagsStr != "" {
			stream.Tags = strings.Split(tagsStr, ",")
		}
		
		streams = append(streams, stream)
	}
	
	// Get total count
	countQuery := `SELECT COUNT(*) FROM %s WHERE status = $1`
	var totalCount int64
	err = r.db.QueryRowContext(ctx, r.table(countQuery), domain.StreamStatusPublished).Scan(&totalCount)
	if err != nil {
		return nil, errors.Wrap(err, "counting streams")
	}
	
	return &domain.StreamCatalog{
		Streams:    streams,
		TotalCount: totalCount,
		Page:       1,
		PageSize:   len(streams),
	}, nil
}

// GetUserCatalog returns a personalized catalog for a specific user
func (r StreamCatalogRepository) GetUserCatalog(ctx context.Context, userID string, filters domain.CatalogFilters) (*domain.StreamCatalog, error) {
	// For now, just return the regular catalog
	// In production, this would include user-specific recommendations, watch history, etc.
	return r.GetCatalog(ctx, filters)
}

// GetContinueWatching returns streams that a user has started watching but not finished
func (r StreamCatalogRepository) GetContinueWatching(ctx context.Context, userID string, limit int) ([]*domain.CatalogStream, error) {
	// Simplified implementation - in production this would join with watch progress table
	const query = `
		SELECT id, name, description, user_id, category_id, stream_type, tags, status,
			thumbnail_url, stream_url, duration, view_count, created_at, updated_at
		FROM %s
		WHERE status = $1
		ORDER BY updated_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), domain.StreamStatusPublished, limit)
	if err != nil {
		return nil, errors.Wrap(err, "querying continue watching")
	}
	defer rows.Close()

	streams := make([]*domain.CatalogStream, 0)
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tagsStr string

		err := rows.Scan(
			&stream.ID, &stream.Name, &stream.Description, &stream.UserID, &stream.CategoryID,
			&stream.StreamType, &tagsStr, &stream.Status, &stream.ThumbnailURL, &stream.StreamURL,
			&stream.Duration, &stream.ViewCount, &stream.CreatedAt, &stream.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning stream")
		}

		if tagsStr != "" {
			stream.Tags = strings.Split(tagsStr, ",")
		}

		streams = append(streams, stream)
	}

	return streams, nil
}

// GetStreamsWithFilters returns streams with advanced filtering
func (r StreamCatalogRepository) GetStreamsWithFilters(ctx context.Context, 
	name string, userID string, status string, 
	categoryID string, tags []string,
	minDuration, maxDuration int64,
	page, pageSize int64, 
	sortBy, sortOrder string) ([]*domain.CatalogStream, int64, error) {
	
	// Build dynamic query
	query := `SELECT id, name, description, user_id, category_id, stream_type, tags, status,
		thumbnail_url, stream_url, duration, view_count, created_at, updated_at
		FROM %s WHERE 1=1`
	
	args := []interface{}{}
	argCount := 0
	
	// Add filters
	if name != "" {
		argCount++
		query += fmt.Sprintf(" AND name ILIKE $%d", argCount)
		args = append(args, "%"+name+"%")
	}
	
	if userID != "" {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, userID)
	}
	
	if status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, status)
	}
	
	if categoryID != "" {
		argCount++
		query += fmt.Sprintf(" AND category_id = $%d", argCount)
		args = append(args, categoryID)
	}
	
	if minDuration > 0 {
		argCount++
		query += fmt.Sprintf(" AND duration >= $%d", argCount)
		args = append(args, minDuration)
	}
	
	if maxDuration > 0 {
		argCount++
		query += fmt.Sprintf(" AND duration <= $%d", argCount)
		args = append(args, maxDuration)
	}
	
	// Add ordering
	if sortBy != "" {
		mappedColumn := r.mapSortColumn(sortBy)
		query += fmt.Sprintf(" ORDER BY %s %s", mappedColumn, sortOrder)
	} else {
		query += " ORDER BY created_at DESC"
	}
	
	// Add pagination
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, pageSize)
	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (page-1)*pageSize)
	
	// Execute query
	rows, err := r.db.QueryContext(ctx, r.table(query), args...)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying streams with filters")
	}
	defer rows.Close()
	
	streams := make([]*domain.CatalogStream, 0)
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tagsStr string
		
		err := rows.Scan(
			&stream.ID, &stream.Name, &stream.Description, &stream.UserID, &stream.CategoryID,
			&stream.StreamType, &tagsStr, &stream.Status, &stream.ThumbnailURL, &stream.StreamURL,
			&stream.Duration, &stream.ViewCount, &stream.CreatedAt, &stream.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning stream")
		}
		
		if tagsStr != "" {
			stream.Tags = strings.Split(tagsStr, ",")
		}
		
		streams = append(streams, stream)
	}
	
	// Get total count
	countQuery := `SELECT COUNT(*) FROM %s WHERE 1=1`
	// Rebuild filters for count (without pagination)
	countArgs := args[:len(args)-2] // Remove limit and offset
	var totalCount int64
	err = r.db.QueryRowContext(ctx, r.table(countQuery), countArgs...).Scan(&totalCount)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting filtered streams")
	}
	
	return streams, totalCount, nil
}

// GetRecommended returns recommended streams for a user
func (r StreamCatalogRepository) GetRecommended(ctx context.Context, userID string, limit int) ([]*domain.CatalogStream, error) {
	// Simplified implementation - in production this would use recommendation algorithm
	const query = `
		SELECT id, name, description, user_id, category_id, stream_type, tags, status,
			thumbnail_url, stream_url, duration, view_count, created_at, updated_at
		FROM %s
		WHERE status = $1
		ORDER BY view_count DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), domain.StreamStatusPublished, limit)
	if err != nil {
		return nil, errors.Wrap(err, "querying recommended")
	}
	defer rows.Close()

	streams := make([]*domain.CatalogStream, 0)
	for rows.Next() {
		stream := &domain.CatalogStream{}
		var tagsStr string

		err := rows.Scan(
			&stream.ID, &stream.Name, &stream.Description, &stream.UserID, &stream.CategoryID,
			&stream.StreamType, &tagsStr, &stream.Status, &stream.ThumbnailURL, &stream.StreamURL,
			&stream.Duration, &stream.ViewCount, &stream.CreatedAt, &stream.UpdatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning stream")
		}

		if tagsStr != "" {
			stream.Tags = strings.Split(tagsStr, ",")
		}

		streams = append(streams, stream)
	}

	return streams, nil
}

// UpdateRating updates the stream's rating
func (r StreamCatalogRepository) UpdateRating(ctx context.Context, streamID string, rating float64) error {
	// Rating is not stored in the streams table
	// In production, this would be stored in a separate ratings table
	// For now, just update the updated_at timestamp
	const query = `
		UPDATE %s 
		SET updated_at = $2
		WHERE id = $1
	`
	
	_, err := r.db.ExecContext(ctx, r.table(query), streamID, time.Now())
	return errors.Wrap(err, "updating stream rating")
}

// SearchRecordings searches for recordings based on criteria
func (r StreamCatalogRepository) SearchRecordings(ctx context.Context, criteria domain.RecordingSearchCriteria) ([]*domain.Recording, int64, error) {
	// Simplified implementation - return empty for now
	// In production, this would query a recordings table
	return []*domain.Recording{}, 0, nil
}

// Helper method to format table name
func (r StreamCatalogRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}