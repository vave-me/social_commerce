package grpc

import (
	"context"
	"fmt"
	"time"
	
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"middleman/internal/rpc"
	"middleman/search/internal/application"
	"middleman/search/internal/models"
	"middleman/streams/streamspb"
)

// StreamRepository calls the remote streams service (gRPC) as a fallback.
type StreamRepository struct {
	endpoint string
}

var _ application.StreamRepository = (*StreamRepository)(nil)

// NewStreamRepository instantiates the gRPC-based fallback repo.
func NewStreamRepository(endpoint string) StreamRepository {
	return StreamRepository{
		endpoint: endpoint,
	}
}

// Find retrieves a stream by ID from the streams microservice (via gRPC).
func (r StreamRepository) Find(ctx context.Context, streamID string) (*models.Stream, error) {
	log.Printf("Find: retrieving stream with ID=%s via gRPC fallback", streamID)

	conn, err := r.dial(ctx)
	if err != nil {
		log.Printf("Find: failed to dial gRPC: %v", err)
		return nil, err
	}
	defer conn.Close()

	client := streamspb.NewStreamsServiceClient(conn)
	resp, err := client.GetStream(ctx, &streamspb.GetStreamRequest{StreamId: streamID})
	if err != nil {
		return nil, fmt.Errorf("GetStream RPC failed: %w", err)
	}
	return r.streamToDomain(resp.GetStream()), nil
}

// SearchWithFilters - placeholder implementation since streams service might not have all search methods
func (r StreamRepository) SearchWithFilters(ctx context.Context, title, streamType, contentRating, accessType string, genre []string, language, country, studio, userID string, minDuration, maxDuration int64, minRating float64, releasedAfter, releasedBefore time.Time, searchText string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Stream, int64, error) {
	// This would typically call a search method on the streams service
	// For now, return empty results
	return []*models.Stream{}, 0, nil
}

// SearchByGenre - placeholder implementation
func (r StreamRepository) SearchByGenre(ctx context.Context, genre string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Stream, int64, error) {
	// This would typically call a search method on the streams service
	// For now, return empty results
	return []*models.Stream{}, 0, nil
}

// SearchByType - placeholder implementation
func (r StreamRepository) SearchByType(ctx context.Context, streamType string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Stream, int64, error) {
	// This would typically call a search method on the streams service
	// For now, return empty results
	return []*models.Stream{}, 0, nil
}

// SearchWithTerm - placeholder implementation
func (r StreamRepository) SearchWithTerm(ctx context.Context, searchTerm string) ([]*models.Stream, error) {
	// This would typically call a search method on the streams service
	// For now, return empty results
	return []*models.Stream{}, nil
}

// SuggestStreams - placeholder implementation
func (r StreamRepository) SuggestStreams(ctx context.Context, name string) ([]*models.Stream, error) {
	// This would typically call a suggest method on the streams service
	// For now, return empty results
	return []*models.Stream{}, nil
}

// Add adds a stream to the search index
func (r StreamRepository) Add(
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
	// This is typically handled by event handlers, not direct RPC
	return nil
}

// Update method
func (r StreamRepository) Update(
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
	// This would typically call an update method on the streams service
	return nil
}

// Dedicated update methods
func (r StreamRepository) MarkAsPublished(ctx context.Context, streamID string, publishedAt time.Time) error {
	// This would typically call an update method on the streams service
	return nil
}

func (r StreamRepository) MarkAsArchived(ctx context.Context, streamID string) error {
	// This would typically call an update method on the streams service
	return nil
}

func (r StreamRepository) UpdateViewCount(ctx context.Context, streamID string, viewCount int64) error {
	// This would typically call an update method on the streams service
	return nil
}

func (r StreamRepository) UpdateRating(ctx context.Context, streamID string, likeCount, dislikeCount int64, averageRating float64) error {
	// This would typically call an update method on the streams service
	return nil
}

func (r StreamRepository) UpdateRevenue(ctx context.Context, streamID string, totalRevenue int64) error {
	// This would typically call an update method on the streams service
	return nil
}

func (r StreamRepository) UpdateThumbnail(ctx context.Context, streamID string, thumbnail string) error {
	// This would typically call an update method on the streams service
	return nil
}

func (r StreamRepository) UpdateTrailer(ctx context.Context, streamID string, trailerURL string) error {
	// This would typically call an update method on the streams service
	return nil
}

func (r StreamRepository) Remove(ctx context.Context, streamID string) error {
	// This would typically call a remove method on the streams service
	return nil
}

// dial establishes a gRPC connection
func (r StreamRepository) dial(ctx context.Context) (*grpc.ClientConn, error) {
	return rpc.Dial(ctx, r.endpoint)
}

// streamToDomain converts a protobuf stream to domain model
func (r StreamRepository) streamToDomain(pb *streamspb.Stream) *models.Stream {
	if pb == nil {
		return nil
	}
	
	// Convert enum types to strings
	streamType := ""
	if pb.GetStreamType() != streamspb.StreamType_STREAM_TYPE_UNSPECIFIED {
		streamType = pb.GetStreamType().String()
	}
	
	contentRating := ""
	if pb.GetContentRating() != streamspb.ContentRating_CONTENT_RATING_UNSPECIFIED {
		contentRating = pb.GetContentRating().String()
	}
	
	accessType := ""
	if pb.GetAccessType() != streamspb.AccessType_ACCESS_TYPE_UNSPECIFIED {
		accessType = pb.GetAccessType().String()
	}
	
	result := &models.Stream{
		ID:            pb.GetId(),
		Title:         pb.GetTitle(),
		Description:   pb.GetDescription(),
		StreamType:    streamType,
		StreamURL:     pb.GetStreamUrl(),
		ThumbnailURL:  pb.GetThumbnailUrl(),
		ContentRating: contentRating,
		AccessType:    accessType,
		Genre:         pb.GetGenre(),
		Language:      pb.GetLanguage(),
		Country:       pb.GetCountry(),
		Studio:        pb.GetStudio(),
		Duration:      pb.GetDuration(),
		ReleaseDate:   time.Time{},
		ViewCount:     pb.GetViewCount(),
		AverageRating: pb.GetAverageRating(),
		Status:        pb.GetStatus().String(),
		CreatedAt:     time.Time{},
		UpdatedAt:     time.Time{},
	}
	
	// Safely handle timestamp conversions
	if releaseDate := pb.GetReleaseDate(); releaseDate != nil {
		result.ReleaseDate = releaseDate.AsTime()
	}
	if createdAt := pb.GetCreatedAt(); createdAt != nil {
		result.CreatedAt = createdAt.AsTime()
	}
	if updatedAt := pb.GetUpdatedAt(); updatedAt != nil {
		result.UpdatedAt = updatedAt.AsTime()
	}
	
	return result
}