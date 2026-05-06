package application

import (
	"context"
	"middleman/search/internal/models"
	"time"
)

type StreamRepository interface {
	Find(ctx context.Context, streamID string) (*models.Stream, error)
	SearchWithFilters(
		ctx context.Context,
		title string,
		streamType string,
		contentRating string,
		accessType string,
		genre []string,
		language string,
		country string,
		studio string,
		userID string,
		minDuration int64,
		maxDuration int64,
		minRating float64,
		releasedAfter time.Time,
		releasedBefore time.Time,
		searchText string,
		page int64,
		pageSize int64,
		sortBy string,
		sortOrder string,
	) ([]*models.Stream, int64, error)
	SearchByGenre(ctx context.Context, genre string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Stream, int64, error)
	SearchByType(ctx context.Context, streamType string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Stream, int64, error)
	SearchWithTerm(ctx context.Context, name string) ([]*models.Stream, error)
	SuggestStreams(ctx context.Context, name string) ([]*models.Stream, error)
}

type StreamCacheRepository interface {
	StreamRepository
	Add(
		ctx context.Context,
		streamID, title, description, synopsis string,
		streamType, streamStatus, streamURL, thumbnailURL string,
		trailerURL string, duration int64,
		contentRating, accessType string,
		subscriptionTiers []string,
		rentalPrice, rentalDuration, purchasePrice, ppvPrice int64,
		availableQualities []string, defaultQuality string,
		genre, tags []string,
		directors, producers []string,
		studio, language, country string,
		releaseDate time.Time,
		seriesID string, seasonNumber, episodeNumber int32,
		viewCount, likeCount, dislikeCount int64,
		averageRating float64, totalRevenue int64,
		userID, userType, categoryID, categorySlug string,
		status, thumbnail string,
		lat, lng float64,
		entityType models.EntityType,
	) error
	Remove(ctx context.Context, streamID string) error
	Update(
		ctx context.Context,
		streamID, title, description, synopsis string,
		streamType, streamStatus, streamURL, thumbnailURL string,
		trailerURL string, duration int64,
		contentRating, accessType string,
		subscriptionTiers []string,
		rentalPrice, rentalDuration, purchasePrice, ppvPrice int64,
		availableQualities []string, defaultQuality string,
		genre, tags []string,
		directors, producers []string,
		studio, language, country string,
		releaseDate time.Time,
		seriesID string, seasonNumber, episodeNumber int32,
		status, thumbnail string,
	) error
	
	// Dedicated methods for each event type to avoid bottlenecks
	MarkAsPublished(ctx context.Context, streamID string, publishedAt time.Time) error
	MarkAsArchived(ctx context.Context, streamID string) error
	UpdateViewCount(ctx context.Context, streamID string, viewCount int64) error
	UpdateRating(ctx context.Context, streamID string, likeCount, dislikeCount int64, averageRating float64) error
	UpdateRevenue(ctx context.Context, streamID string, totalRevenue int64) error
	UpdateThumbnail(ctx context.Context, streamID string, thumbnail string) error
	UpdateTrailer(ctx context.Context, streamID string, trailerURL string) error
}