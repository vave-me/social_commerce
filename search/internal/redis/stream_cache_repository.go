// File: search/internal/redis/stream_cache_repository.go
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/RediSearch/redisearch-go/redisearch"
	"github.com/stackus/errors"

	"middleman/internal/di"
	"middleman/search/internal/application"
	"middleman/search/internal/constants"
	"middleman/search/internal/models"
	"middleman/search/internal/utils"
)

type StreamCacheRepository struct {
	tableName      string
	fallback       application.StreamRepository
	circuitBreaker *utils.CircuitBreaker
}

var _ application.StreamCacheRepository = (*StreamCacheRepository)(nil)

func NewStreamCacheRepository(fallback application.StreamRepository) *StreamCacheRepository {
	return &StreamCacheRepository{
		fallback:       fallback,
		circuitBreaker: utils.NewCircuitBreaker(5, 30*time.Second),
	}
}

func (r *StreamCacheRepository) getPanicHandler() *utils.PanicHandler {
	return utils.NewPanicHandler(func(ctx context.Context, format string, args ...interface{}) {
		log.Printf(format, args...)
	})
}

func (r *StreamCacheRepository) createIndex(ctx context.Context) error {
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	log.Printf("[createIndex] Verifying unified index exists and is ready")

	info, err := client.Info()
	if err != nil {
		log.Printf("[createIndex] Index verification failed: %v", err)
		return fmt.Errorf("unified index not available: %w", err)
	}

	log.Printf("[createIndex] Unified index verified successfully")
	log.Printf("[createIndex] Index contains %v documents", info.DocCount)

	return nil
}

func (r *StreamCacheRepository) Add(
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
) error {
	log.Printf("[Add] Adding stream %s to search index with status: %s", streamID, streamStatus)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Marshal arrays
	genreJSON, err := json.Marshal(genre)
	if err != nil {
		log.Printf("[Add] Error marshaling genre for %s: %v", streamID, err)
		genreJSON = []byte("[]")
	}
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		log.Printf("[Add] Error marshaling tags for %s: %v", streamID, err)
		tagsJSON = []byte("[]")
	}
	directorsJSON, err := json.Marshal(directors)
	if err != nil {
		log.Printf("[Add] Error marshaling directors for %s: %v", streamID, err)
		directorsJSON = []byte("[]")
	}
	producersJSON, err := json.Marshal(producers)
	if err != nil {
		log.Printf("[Add] Error marshaling producers for %s: %v", streamID, err)
		producersJSON = []byte("[]")
	}
	subscriptionTiersJSON, err := json.Marshal(subscriptionTiers)
	if err != nil {
		log.Printf("[Add] Error marshaling subscription tiers for %s: %v", streamID, err)
		subscriptionTiersJSON = []byte("[]")
	}
	availableQualitiesJSON, err := json.Marshal(availableQualities)
	if err != nil {
		log.Printf("[Add] Error marshaling available qualities for %s: %v", streamID, err)
		availableQualitiesJSON = []byte("[]")
	}

	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	// Set all the fields
	doc.Set("id", streamID).
		Set("entity_type", entityType.String()).
		Set("title", title).
		Set("description", description).
		Set("synopsis", synopsis).
		Set("stream_type", streamType).
		Set("stream_status", streamStatus).
		Set("stream_url", streamURL).
		Set("thumbnail_url", thumbnailURL).
		Set("trailer_url", trailerURL).
		Set("duration", duration).
		Set("content_rating", contentRating).
		Set("access_type", accessType).
		Set("subscription_tiers", string(subscriptionTiersJSON)).
		Set("rental_price", rentalPrice).
		Set("rental_duration", rentalDuration).
		Set("purchase_price", purchasePrice).
		Set("ppv_price", ppvPrice).
		Set("available_qualities", string(availableQualitiesJSON)).
		Set("default_quality", defaultQuality).
		Set("genre", string(genreJSON)).
		Set("genre_searchable", strings.Join(genre, " ")).
		Set("tags", string(tagsJSON)).
		Set("tags_searchable", strings.Join(tags, " ")).
		Set("directors", string(directorsJSON)).
		Set("directors_searchable", strings.Join(directors, " ")).
		Set("producers", string(producersJSON)).
		Set("studio", studio).
		Set("language", language).
		Set("country", country).
		Set("release_date", releaseDate.Unix()).
		Set("series_id", seriesID).
		Set("season_number", seasonNumber).
		Set("episode_number", episodeNumber).
		Set("view_count", viewCount).
		Set("like_count", likeCount).
		Set("dislike_count", dislikeCount).
		Set("average_rating", averageRating).
		Set("total_revenue", totalRevenue).
		Set("user_id", userID).
		Set("user_type", userType).
		Set("category_id", categoryID).
		Set("category_slug", categorySlug).
		Set("status", status).
		Set("thumbnail", thumbnail).
		Set("created_at", time.Now().Unix()).
		Set("updated_at", time.Now().Unix())

	// Geo location if available
	if lat != 0 || lng != 0 {
		doc.Set("geo", fmt.Sprintf("%f,%f", lng, lat))
	}

	// Add the document with REPLACE option
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true}, doc); err != nil {
		log.Printf("[Add] Error adding stream %s to search index: %v", streamID, err)
		return fmt.Errorf("failed to add stream to search index: %w", err)
	}

	log.Printf("[Add] Successfully added stream %s to search index", streamID)
	return nil
}

func (r *StreamCacheRepository) Find(ctx context.Context, streamID string) (*models.Stream, error) {
	log.Printf("[Find] Looking up stream %s in search index", streamID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	escapedStreamID := redisearch.EscapeTextFileString(streamID)
	q := redisearch.NewQuery(fmt.Sprintf("@entity_type:{%s} @id:{%s}", models.StreamType.String(), escapedStreamID)).
		SetReturnFields(r.getReturnFields()...).
		Limit(0, 1)

	docs, total, err := client.Search(q)
	if err != nil {
		log.Printf("[Find] Error searching for stream %s: %v", streamID, err)
		return nil, fmt.Errorf("failed to search for stream: %w", err)
	}

	if total == 0 {
		log.Printf("[Find] Stream %s not found in search index", streamID)
		return nil, errors.Wrap(errors.ErrNotFound, "stream not found")
	}

	stream, err := r.documentToStream(docs[0])
	if err != nil {
		log.Printf("[Find] Error converting document to stream for %s: %v", streamID, err)
		return nil, err
	}

	log.Printf("[Find] Successfully retrieved stream %s", streamID)
	return stream, nil
}

func (r *StreamCacheRepository) SearchWithFilters(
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
) ([]*models.Stream, int64, error) {
	log.Printf("[SearchWithFilters] Searching streams with filters")

	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Use QueryBuilder pattern
	qb := NewQueryBuilder(models.StreamType)

	// Add filters
	if title != "" {
		qb.WithText("title", title)
	}
	if streamType != "" {
		qb.WithTag("stream_type", streamType)
	}
	if contentRating != "" {
		qb.WithTag("content_rating", contentRating)
	}
	if accessType != "" {
		qb.WithTag("access_type", accessType)
	}
	if len(genre) > 0 {
		// For multiple genres, we use OR logic
		for _, g := range genre {
			qb.WithText("genre_searchable", g)
		}
	}
	if language != "" {
		qb.WithTag("language", language)
	}
	if country != "" {
		qb.WithTag("country", country)
	}
	if studio != "" {
		qb.WithTag("studio", studio)
	}
	if userID != "" {
		qb.WithTag("user_id", userID)
	}

	// Duration range
	if minDuration > 0 || maxDuration > 0 {
		maxDur := maxDuration
		if maxDur == 0 {
			maxDur = 999999 // Large number for no upper limit
		}
		qb.WithNumberRange("duration", minDuration, maxDur)
	}

	// Rating filter
	if minRating > 0 {
		qb.WithNumberRange("average_rating", int64(minRating*10), 50) // Scale rating to integer
	}

	// Date range
	if !releasedAfter.IsZero() || !releasedBefore.IsZero() {
		fromUnix := int64(0)
		toUnix := time.Now().Unix()
		
		if !releasedAfter.IsZero() {
			fromUnix = releasedAfter.Unix()
		}
		if !releasedBefore.IsZero() {
			toUnix = releasedBefore.Unix()
		}
		
		qb.WithNumberRange("release_date", fromUnix, toUnix)
	}

	// Search text
	if searchText != "" {
		qb.WithSearchText(searchText, "title", "description", "synopsis", "directors_searchable", "genre_searchable")
	}

	// Sort
	if sortBy != "" {
		qb.WithSort(sortBy, sortOrder == "desc")
	}

	// Pagination
	qb.WithPagination(int(page), int(pageSize))

	queryStr, query := qb.Build()
	log.Printf("[SearchWithFilters] Executing query: %s", queryStr)

	// Execute search with retry
	var docs []redisearch.Document
	var total int
	err := r.circuitBreaker.Call(ctx, func() error {
		var searchErr error
		docs, total, searchErr = client.Search(query)
		return searchErr
	})

	if err != nil {
		log.Printf("[SearchWithFilters] Circuit breaker error: %v", err)
		if r.fallback != nil {
			return r.fallback.SearchWithFilters(ctx, title, streamType, contentRating, accessType,
				genre, language, country, studio, userID, minDuration, maxDuration,
				minRating, releasedAfter, releasedBefore, searchText, page, pageSize,
				sortBy, sortOrder)
		}
		return nil, 0, fmt.Errorf("search failed: %w", err)
	}

	// Convert documents to streams
	streams := make([]*models.Stream, 0, len(docs))
	for _, doc := range docs {
		stream, err := r.documentToStream(doc)
		if err != nil {
			log.Printf("[SearchWithFilters] Error converting document %s: %v", doc.Id, err)
			continue
		}
		streams = append(streams, stream)
	}

	log.Printf("[SearchWithFilters] Found %d streams out of %d total", len(streams), total)
	return streams, int64(total), nil
}

func (r *StreamCacheRepository) SearchByGenre(ctx context.Context, genre string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Stream, int64, error) {
	return r.SearchWithFilters(
		ctx,
		"",                // title
		"",                // streamType
		"",                // contentRating
		"",                // accessType
		[]string{genre},   // genre
		"",                // language
		"",                // country
		"",                // studio
		"",                // userID
		0,                 // minDuration
		0,                 // maxDuration
		0,                 // minRating
		time.Time{},       // releasedAfter
		time.Time{},       // releasedBefore
		"",                // searchText
		page,              // page
		pageSize,          // pageSize
		sortBy,            // sortBy
		sortOrder,         // sortOrder
	)
}

func (r *StreamCacheRepository) SearchByType(ctx context.Context, streamType string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Stream, int64, error) {
	return r.SearchWithFilters(
		ctx,
		"",                // title
		streamType,        // streamType
		"",                // contentRating
		"",                // accessType
		[]string{},        // genre
		"",                // language
		"",                // country
		"",                // studio
		"",                // userID
		0,                 // minDuration
		0,                 // maxDuration
		0,                 // minRating
		time.Time{},       // releasedAfter
		time.Time{},       // releasedBefore
		"",                // searchText
		page,              // page
		pageSize,          // pageSize
		sortBy,            // sortBy
		sortOrder,         // sortOrder
	)
}

func (r *StreamCacheRepository) SearchWithTerm(ctx context.Context, name string) ([]*models.Stream, error) {
	log.Printf("[SearchWithTerm] Searching streams with term: %s", name)

	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Build query with search term
	qb := NewQueryBuilder(models.StreamType)
	qb.WithSearchText(name, "title", "description", "synopsis", "directors_searchable", "genre_searchable")
	qb.WithPagination(0, 100) // Default limit

	queryStr, query := qb.Build()
	log.Printf("[SearchWithTerm] Executing query: %s", queryStr)

	docs, _, err := client.Search(query)
	if err != nil {
		log.Printf("[SearchWithTerm] Error searching: %v", err)
		return nil, fmt.Errorf("failed to search streams: %w", err)
	}

	// Convert documents to streams
	streams := make([]*models.Stream, 0, len(docs))
	for _, doc := range docs {
		stream, err := r.documentToStream(doc)
		if err != nil {
			log.Printf("[SearchWithTerm] Error converting document %s: %v", doc.Id, err)
			continue
		}
		streams = append(streams, stream)
	}

	log.Printf("[SearchWithTerm] Found %d streams", len(streams))
	return streams, nil
}

func (r *StreamCacheRepository) SuggestStreams(ctx context.Context, name string) ([]*models.Stream, error) {
	log.Printf("[SuggestStreams] Suggesting streams for: %s", name)

	// For suggestions, we can use fuzzy search with lower threshold
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Build query with fuzzy search
	qb := NewQueryBuilder(models.StreamType)
	// Add fuzzy search by prefixing with %
	fuzzyTerm := fmt.Sprintf("%%%s%%", name)
	qb.WithSearchText(fuzzyTerm, "title", "genre_searchable", "directors_searchable")
	qb.WithPagination(0, 10) // Limit suggestions

	queryStr, query := qb.Build()
	log.Printf("[SuggestStreams] Executing query: %s", queryStr)

	docs, _, err := client.Search(query)
	if err != nil {
		log.Printf("[SuggestStreams] Error searching: %v", err)
		return nil, fmt.Errorf("failed to suggest streams: %w", err)
	}

	// Convert documents to streams
	streams := make([]*models.Stream, 0, len(docs))
	for _, doc := range docs {
		stream, err := r.documentToStream(doc)
		if err != nil {
			log.Printf("[SuggestStreams] Error converting document %s: %v", doc.Id, err)
			continue
		}
		streams = append(streams, stream)
	}

	log.Printf("[SuggestStreams] Found %d suggestions", len(streams))
	return streams, nil
}

func (r *StreamCacheRepository) Remove(ctx context.Context, streamID string) error {
	log.Printf("[Remove] Removing stream %s from search index", streamID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	deleted := client.DeleteDocument(docID)
	
	log.Printf("[Remove] Stream %s removal result: %v", streamID, deleted)
	return nil
}

func (r *StreamCacheRepository) Update(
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
) error {
	log.Printf("[Update] Updating stream %s in search index", streamID)
	
	// Get existing stream to preserve some fields
	existing, err := r.Find(ctx, streamID)
	if err != nil {
		log.Printf("[Update] Error finding existing stream %s: %v", streamID, err)
		return err
	}
	
	// Call Add with all parameters, preserving analytics data and location
	return r.Add(
		ctx,
		streamID, title, description, synopsis,
		streamType, streamStatus, streamURL, thumbnailURL,
		trailerURL, duration,
		contentRating, accessType,
		subscriptionTiers,
		rentalPrice, rentalDuration, purchasePrice, ppvPrice,
		availableQualities, defaultQuality,
		genre, tags,
		directors, producers,
		studio, language, country,
		releaseDate,
		seriesID, seasonNumber, episodeNumber,
		existing.ViewCount, existing.LikeCount, existing.DislikeCount,
		existing.AverageRating, existing.TotalRevenue,
		existing.UserID, existing.UserType, existing.CategoryID, existing.CategorySlug,
		status, thumbnail,
		existing.Lat, existing.Lng,
		models.StreamType,
	)
}

func (r *StreamCacheRepository) MarkAsPublished(ctx context.Context, streamID string, publishedAt time.Time) error {
	log.Printf("[MarkAsPublished] Marking stream %s as published", streamID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("stream_status", "PUBLISHED").
		Set("published_at", publishedAt.Unix()).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[MarkAsPublished] Error updating stream %s: %v", streamID, err)
		return fmt.Errorf("failed to mark stream as published: %w", err)
	}
	
	log.Printf("[MarkAsPublished] Successfully marked stream %s as published", streamID)
	return nil
}

func (r *StreamCacheRepository) MarkAsArchived(ctx context.Context, streamID string) error {
	log.Printf("[MarkAsArchived] Marking stream %s as archived", streamID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("stream_status", "ARCHIVED").
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[MarkAsArchived] Error updating stream %s: %v", streamID, err)
		return fmt.Errorf("failed to mark stream as archived: %w", err)
	}
	
	log.Printf("[MarkAsArchived] Successfully marked stream %s as archived", streamID)
	return nil
}

func (r *StreamCacheRepository) UpdateViewCount(ctx context.Context, streamID string, viewCount int64) error {
	log.Printf("[UpdateViewCount] Updating view count for stream %s to %d", streamID, viewCount)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("view_count", viewCount).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[UpdateViewCount] Error updating stream %s: %v", streamID, err)
		return fmt.Errorf("failed to update stream view count: %w", err)
	}
	
	log.Printf("[UpdateViewCount] Successfully updated view count for stream %s", streamID)
	return nil
}

func (r *StreamCacheRepository) UpdateRating(ctx context.Context, streamID string, likeCount, dislikeCount int64, averageRating float64) error {
	log.Printf("[UpdateRating] Updating rating for stream %s", streamID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("like_count", likeCount).
		Set("dislike_count", dislikeCount).
		Set("average_rating", averageRating).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[UpdateRating] Error updating stream %s: %v", streamID, err)
		return fmt.Errorf("failed to update stream rating: %w", err)
	}
	
	log.Printf("[UpdateRating] Successfully updated rating for stream %s", streamID)
	return nil
}

func (r *StreamCacheRepository) UpdateRevenue(ctx context.Context, streamID string, totalRevenue int64) error {
	log.Printf("[UpdateRevenue] Updating revenue for stream %s to %d", streamID, totalRevenue)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("total_revenue", totalRevenue).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[UpdateRevenue] Error updating stream %s: %v", streamID, err)
		return fmt.Errorf("failed to update stream revenue: %w", err)
	}
	
	log.Printf("[UpdateRevenue] Successfully updated revenue for stream %s", streamID)
	return nil
}

func (r *StreamCacheRepository) UpdateThumbnail(ctx context.Context, streamID string, thumbnail string) error {
	log.Printf("[UpdateThumbnail] Updating thumbnail for stream %s", streamID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("thumbnail", thumbnail).
		Set("thumbnail_url", thumbnail).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[UpdateThumbnail] Error updating stream %s: %v", streamID, err)
		return fmt.Errorf("failed to update stream thumbnail: %w", err)
	}
	
	log.Printf("[UpdateThumbnail] Successfully updated thumbnail for stream %s", streamID)
	return nil
}

func (r *StreamCacheRepository) UpdateTrailer(ctx context.Context, streamID string, trailerURL string) error {
	log.Printf("[UpdateTrailer] Updating trailer for stream %s", streamID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("stream:%s", streamID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("trailer_url", trailerURL).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[UpdateTrailer] Error updating stream %s: %v", streamID, err)
		return fmt.Errorf("failed to update stream trailer: %w", err)
	}
	
	log.Printf("[UpdateTrailer] Successfully updated trailer for stream %s", streamID)
	return nil
}

// Helper functions

func (r *StreamCacheRepository) getReturnFields() []string {
	return []string{
		"id", "entity_type", "title", "description", "synopsis", "stream_type",
		"stream_status", "stream_url", "thumbnail_url", "trailer_url", "duration",
		"content_rating", "access_type", "subscription_tiers", "rental_price",
		"rental_duration", "purchase_price", "ppv_price", "available_qualities",
		"default_quality", "genre", "tags", "directors", "producers", "studio",
		"language", "country", "release_date", "series_id", "season_number",
		"episode_number", "view_count", "like_count", "dislike_count", "average_rating",
		"total_revenue", "user_id", "user_type", "category_id", "category_slug",
		"status", "thumbnail", "geo", "created_at", "updated_at", "published_at", "metrics",
	}
}

func (r *StreamCacheRepository) documentToStream(doc redisearch.Document) (*models.Stream, error) {
	stream := &models.Stream{}

	// Basic fields
	if v, ok := doc.Properties["id"].(string); ok {
		stream.ID = v
	}
	if v, ok := doc.Properties["entity_type"].(string); ok {
		stream.EntityType = models.ToEntityType(v)
	}
	if v, ok := doc.Properties["title"].(string); ok {
		stream.Title = v
	}
	if v, ok := doc.Properties["description"].(string); ok {
		stream.Description = v
	}
	if v, ok := doc.Properties["synopsis"].(string); ok {
		stream.Synopsis = v
	}
	if v, ok := doc.Properties["stream_type"].(string); ok {
		stream.StreamType = v
	}
	if v, ok := doc.Properties["stream_status"].(string); ok {
		stream.StreamStatus = v
	}
	if v, ok := doc.Properties["stream_url"].(string); ok {
		stream.StreamURL = v
	}
	if v, ok := doc.Properties["thumbnail_url"].(string); ok {
		stream.ThumbnailURL = v
	}
	if v, ok := doc.Properties["trailer_url"].(string); ok {
		stream.TrailerURL = v
	}
	if v, ok := doc.Properties["duration"].(string); ok {
		if duration, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.Duration = duration
		}
	}
	if v, ok := doc.Properties["content_rating"].(string); ok {
		stream.ContentRating = v
	}
	if v, ok := doc.Properties["access_type"].(string); ok {
		stream.AccessType = v
	}

	// Arrays
	if v, ok := doc.Properties["subscription_tiers"].(string); ok && v != "" {
		json.Unmarshal([]byte(v), &stream.SubscriptionTiers)
	}
	if v, ok := doc.Properties["available_qualities"].(string); ok && v != "" {
		json.Unmarshal([]byte(v), &stream.AvailableQualities)
	}
	if v, ok := doc.Properties["genre"].(string); ok && v != "" {
		json.Unmarshal([]byte(v), &stream.Genre)
	}
	if v, ok := doc.Properties["tags"].(string); ok && v != "" {
		json.Unmarshal([]byte(v), &stream.Tags)
	}
	if v, ok := doc.Properties["directors"].(string); ok && v != "" {
		json.Unmarshal([]byte(v), &stream.Directors)
	}
	if v, ok := doc.Properties["producers"].(string); ok && v != "" {
		json.Unmarshal([]byte(v), &stream.Producers)
	}

	// Price fields
	if v, ok := doc.Properties["rental_price"].(string); ok {
		if price, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.RentalPrice = price
		}
	}
	if v, ok := doc.Properties["rental_duration"].(string); ok {
		if duration, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.RentalDuration = duration
		}
	}
	if v, ok := doc.Properties["purchase_price"].(string); ok {
		if price, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.PurchasePrice = price
		}
	}
	if v, ok := doc.Properties["ppv_price"].(string); ok {
		if price, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.PPVPrice = price
		}
	}

	// Quality fields
	if v, ok := doc.Properties["default_quality"].(string); ok {
		stream.DefaultQuality = v
	}

	// Metadata fields
	if v, ok := doc.Properties["studio"].(string); ok {
		stream.Studio = v
	}
	if v, ok := doc.Properties["language"].(string); ok {
		stream.Language = v
	}
	if v, ok := doc.Properties["country"].(string); ok {
		stream.Country = v
	}

	// Series fields
	if v, ok := doc.Properties["series_id"].(string); ok {
		stream.SeriesID = v
	}
	if v, ok := doc.Properties["season_number"].(string); ok {
		if num, err := strconv.Atoi(v); err == nil {
			stream.SeasonNumber = int32(num)
		}
	}
	if v, ok := doc.Properties["episode_number"].(string); ok {
		if num, err := strconv.Atoi(v); err == nil {
			stream.EpisodeNumber = int32(num)
		}
	}

	// Analytics fields
	if v, ok := doc.Properties["view_count"].(string); ok {
		if count, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.ViewCount = count
		}
	}
	if v, ok := doc.Properties["like_count"].(string); ok {
		if count, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.LikeCount = count
		}
	}
	if v, ok := doc.Properties["dislike_count"].(string); ok {
		if count, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.DislikeCount = count
		}
	}
	if v, ok := doc.Properties["average_rating"].(string); ok {
		if rating, err := strconv.ParseFloat(v, 64); err == nil {
			stream.AverageRating = rating
		}
	}
	if v, ok := doc.Properties["total_revenue"].(string); ok {
		if revenue, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.TotalRevenue = revenue
		}
	}

	// User/Category fields
	if v, ok := doc.Properties["user_id"].(string); ok {
		stream.UserID = v
	}
	if v, ok := doc.Properties["user_type"].(string); ok {
		stream.UserType = v
	}
	if v, ok := doc.Properties["category_id"].(string); ok {
		stream.CategoryID = v
	}
	if v, ok := doc.Properties["category_slug"].(string); ok {
		stream.CategorySlug = v
	}
	if v, ok := doc.Properties["status"].(string); ok {
		stream.Status = v
	}
	if v, ok := doc.Properties["thumbnail"].(string); ok {
		stream.Thumbnail = v
	}

	// Geo location
	if v, ok := doc.Properties["geo"].(string); ok {
		parts := strings.Split(v, ",")
		if len(parts) == 2 {
			if lng, err := strconv.ParseFloat(parts[0], 64); err == nil {
				stream.Lng = lng
			}
			if lat, err := strconv.ParseFloat(parts[1], 64); err == nil {
				stream.Lat = lat
			}
		}
	}

	// Timestamps
	if v, ok := doc.Properties["release_date"].(string); ok {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.ReleaseDate = time.Unix(timestamp, 0)
		}
	}
	if v, ok := doc.Properties["created_at"].(string); ok {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.CreatedAt = time.Unix(timestamp, 0)
		}
	}
	if v, ok := doc.Properties["updated_at"].(string); ok {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			stream.UpdatedAt = time.Unix(timestamp, 0)
		}
	}
	if v, ok := doc.Properties["published_at"].(string); ok && v != "" {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			t := time.Unix(timestamp, 0)
			stream.PublishedAt = &t
		}
	}

	// Metrics
	if v, ok := doc.Properties["metrics"].(string); ok && v != "" {
		var metrics models.ItemMetric
		if err := json.Unmarshal([]byte(v), &metrics); err == nil {
			stream.Metrics = &metrics
		}
	}

	return stream, nil
}