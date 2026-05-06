package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"middleman/internal/postgres"

	"github.com/stackus/errors"
)

// SeriesCatalogItem represents a series in the catalog (read model)
type SeriesCatalogItem struct {
	ID           string
	Title        string
	Description  string
	ThumbnailURL string
	Genre        []string
	Studio       string
	TotalSeasons int
	TotalEpisodes int
	Status       string
	Rating       float64
	ViewCount    int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// SeriesCatalogRepository handles series catalog operations
type SeriesCatalogRepository struct {
	tableName string
	db        postgres.DB
}

// NewSeriesCatalogRepository creates a new series catalog repository
func NewSeriesCatalogRepository(tableName string, db postgres.DB) SeriesCatalogRepository {
	return SeriesCatalogRepository{
		tableName: tableName,
		db:        db,
	}
}

// AddSeries adds a new series to the catalog
func (r SeriesCatalogRepository) AddSeries(
	ctx context.Context,
	id, title, description, thumbnailURL string,
	genre []string,
	studio string,
) error {
	const query = `
		INSERT INTO %s (
			id, title, description, thumbnail_url, genre, studio,
			total_seasons, status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	genreStr := strings.Join(genre, ",")
	now := time.Now()

	_, err := r.db.ExecContext(ctx, r.table(query),
		id, title, description, thumbnailURL, genreStr, studio,
		0, "active", now, now,
	)
	return errors.Wrap(err, "adding series to catalog")
}

// Find retrieves a series by ID
func (r SeriesCatalogRepository) Find(ctx context.Context, seriesID string) (*SeriesCatalogItem, error) {
	const query = `
		SELECT id, title, description, thumbnail_url, genre, studio,
			total_seasons, status, created_at, updated_at
		FROM %s
		WHERE id = $1 AND deleted_at IS NULL
	`

	var series SeriesCatalogItem
	var genreStr string

	err := r.db.QueryRowContext(ctx, r.table(query), seriesID).Scan(
		&series.ID,
		&series.Title,
		&series.Description,
		&series.ThumbnailURL,
		&genreStr,
		&series.Studio,
		&series.TotalSeasons,
		&series.Status,
		&series.CreatedAt,
		&series.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.Wrap(errors.ErrNotFound, "series not found")
	}
	if err != nil {
		return nil, errors.Wrap(err, "finding series")
	}

	if genreStr != "" {
		series.Genre = strings.Split(genreStr, ",")
	}

	// Count total episodes
	series.TotalEpisodes, _ = r.countTotalEpisodes(ctx, seriesID)

	return &series, nil
}

// UpdateSeries updates series information
func (r SeriesCatalogRepository) UpdateSeries(
	ctx context.Context,
	seriesID, title, description, thumbnailURL string,
	genre []string,
	studio string,
) error {
	const query = `
		UPDATE %s
		SET title = $2, description = $3, thumbnail_url = $4,
			genre = $5, studio = $6, updated_at = $7
		WHERE id = $1 AND deleted_at IS NULL
	`

	genreStr := strings.Join(genre, ",")

	_, err := r.db.ExecContext(ctx, r.table(query),
		seriesID, title, description, thumbnailURL, 
		genreStr, studio, time.Now(),
	)
	return errors.Wrap(err, "updating series in catalog")
}

// AddSeason adds a season to a series
func (r SeriesCatalogRepository) AddSeason(
	ctx context.Context,
	seriesID, seasonID string,
	seasonNumber int,
	title, description, thumbnailURL string,
) error {
	// First, insert the season
	const seasonQuery = `
		INSERT INTO seasons (
			id, series_id, season_number, title, description, 
			thumbnail_url, total_episodes, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, seasonQuery,
		seasonID, seriesID, seasonNumber, title, description,
		thumbnailURL, 0, now, now,
	)
	if err != nil {
		return errors.Wrap(err, "adding season")
	}

	// Update series total seasons count
	const updateQuery = `
		UPDATE %s 
		SET total_seasons = total_seasons + 1, updated_at = $2
		WHERE id = $1 AND deleted_at IS NULL
	`

	_, err = r.db.ExecContext(ctx, r.table(updateQuery), seriesID, time.Now())
	return errors.Wrap(err, "updating series season count")
}

// AddEpisode adds an episode to a season
func (r SeriesCatalogRepository) AddEpisode(
	ctx context.Context,
	seasonID, episodeID, streamID, title string,
	episodeNumber int,
	duration int64,
	airDate time.Time,
) error {
	const query = `
		INSERT INTO episodes (
			id, season_id, episode_number, stream_id, title,
			duration, air_date, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		episodeID, seasonID, episodeNumber, streamID, title,
		duration, airDate, now, now,
	)
	if err != nil {
		return errors.Wrap(err, "adding episode")
	}

	// Update season episode count
	const updateQuery = `
		UPDATE seasons
		SET total_episodes = total_episodes + 1, updated_at = $2
		WHERE id = $1
	`

	_, err = r.db.ExecContext(ctx, updateQuery, seasonID, time.Now())
	return errors.Wrap(err, "updating season episode count")
}

// GetAllSeries retrieves all series with pagination
func (r SeriesCatalogRepository) GetAllSeries(ctx context.Context, limit, offset int) ([]*SeriesCatalogItem, int64, error) {
	const query = `
		SELECT id, title, description, thumbnail_url, genre, studio,
			total_seasons, status, created_at, updated_at
		FROM %s
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), limit, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying series")
	}
	defer rows.Close()

	var seriesList []*SeriesCatalogItem
	for rows.Next() {
		var series SeriesCatalogItem
		var genreStr string

		err := rows.Scan(
			&series.ID,
			&series.Title,
			&series.Description,
			&series.ThumbnailURL,
			&genreStr,
			&series.Studio,
			&series.TotalSeasons,
			&series.Status,
			&series.CreatedAt,
			&series.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning series")
		}

		if genreStr != "" {
			series.Genre = strings.Split(genreStr, ",")
		}

		seriesList = append(seriesList, &series)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deleted_at IS NULL", r.tableName)
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting series")
	}

	return seriesList, total, nil
}

// GetSeriesByGenre retrieves series by genre
func (r SeriesCatalogRepository) GetSeriesByGenre(ctx context.Context, genre string, limit, offset int) ([]*SeriesCatalogItem, int64, error) {
	const query = `
		SELECT id, title, description, thumbnail_url, genre, studio,
			total_seasons, status, created_at, updated_at
		FROM %s
		WHERE genre LIKE $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	pattern := "%" + genre + "%"
	rows, err := r.db.QueryContext(ctx, r.table(query), pattern, limit, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "querying series by genre")
	}
	defer rows.Close()

	var seriesList []*SeriesCatalogItem
	for rows.Next() {
		var series SeriesCatalogItem
		var genreStr string

		err := rows.Scan(
			&series.ID,
			&series.Title,
			&series.Description,
			&series.ThumbnailURL,
			&genreStr,
			&series.Studio,
			&series.TotalSeasons,
			&series.Status,
			&series.CreatedAt,
			&series.UpdatedAt,
		)
		if err != nil {
			return nil, 0, errors.Wrap(err, "scanning series")
		}

		if genreStr != "" {
			series.Genre = strings.Split(genreStr, ",")
		}

		seriesList = append(seriesList, &series)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE genre LIKE $1 AND deleted_at IS NULL", r.tableName)
	var total int64
	err = r.db.QueryRowContext(ctx, countQuery, pattern).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "counting series by genre")
	}

	return seriesList, total, nil
}

// GetSeriesEpisodes retrieves all episodes for a series
func (r SeriesCatalogRepository) GetSeriesEpisodes(ctx context.Context, seriesID string) ([]*EpisodeCatalogItem, error) {
	const query = `
		SELECT e.id, e.season_id, e.episode_number, e.stream_id, e.title,
			e.duration, e.air_date, s.season_number
		FROM episodes e
		JOIN seasons s ON e.season_id = s.id
		WHERE s.series_id = $1
		ORDER BY s.season_number, e.episode_number
	`

	rows, err := r.db.QueryContext(ctx, query, seriesID)
	if err != nil {
		return nil, errors.Wrap(err, "querying episodes")
	}
	defer rows.Close()

	var episodes []*EpisodeCatalogItem
	for rows.Next() {
		var episode EpisodeCatalogItem
		var airDate sql.NullTime

		err := rows.Scan(
			&episode.ID,
			&episode.SeasonID,
			&episode.EpisodeNumber,
			&episode.StreamID,
			&episode.Title,
			&episode.Duration,
			&airDate,
			&episode.SeasonNumber,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning episode")
		}

		if airDate.Valid {
			episode.AirDate = &airDate.Time
		}

		episodes = append(episodes, &episode)
	}

	return episodes, nil
}

// RemoveSeries soft deletes a series
func (r SeriesCatalogRepository) RemoveSeries(ctx context.Context, seriesID string) error {
	const query = `
		UPDATE %s
		SET deleted_at = $2, updated_at = $3
		WHERE id = $1 AND deleted_at IS NULL
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, r.table(query), seriesID, now, now)
	return errors.Wrap(err, "removing series from catalog")
}

// Helper methods

func (r SeriesCatalogRepository) countTotalEpisodes(ctx context.Context, seriesID string) (int, error) {
	const query = `
		SELECT COUNT(*)
		FROM episodes e
		JOIN seasons s ON e.season_id = s.id
		WHERE s.series_id = $1
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, seriesID).Scan(&count)
	return count, err
}

func (r SeriesCatalogRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}

// EpisodeCatalogItem represents an episode in the catalog
type EpisodeCatalogItem struct {
	ID            string
	SeasonID      string
	SeasonNumber  int
	EpisodeNumber int
	StreamID      string
	Title         string
	Duration      int64
	AirDate       *time.Time
}