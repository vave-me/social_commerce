package domain

import (
	"context"
	"middleman/managers/internal/models"
)

type ReviewRepository interface {
	// Basic CRUD operations
	AddReview(ctx context.Context, senderID, itemID, itemType, content, categoryID, parentID string) (string, error) // returns review ID
	GetReview(ctx context.Context, reviewID string) (*models.Review, error)
	GetReviews(ctx context.Context, itemID string) ([]*models.Review, error)
	EditReview(ctx context.Context, reviewID, content string) error
	RemoveReview(ctx context.Context, reviewID string) error

	// Review management operations
	ApproveReview(ctx context.Context, reviewID string) (*models.Review, error) // returns updated review with approval info
	RejectReview(ctx context.Context, reviewID string) (*models.Review, error)  // returns updated review with rejection info
	FlagReview(ctx context.Context, reviewID string) (*models.Review, error)    // returns updated review with flag status

	// Additional review operations needed by tool service
	UpdateReview(ctx context.Context, reviewID, content string) error
	DeleteReview(ctx context.Context, reviewID string) error
	UnflagReview(ctx context.Context, reviewID string) error
	SearchReviews(ctx context.Context, query string, limit int64) ([]*models.Review, error)

	// Query operations
	GetReviewsBySender(ctx context.Context, senderID string) ([]*models.Review, error)
	GetApprovedReviews(ctx context.Context) ([]*models.Review, error)
	GetMostReviewed(ctx context.Context) ([]*models.ItemReviewCount, error)
	GetMostReviewedByCategory(ctx context.Context, categoryID string, offset, limit int64) ([]*models.ItemReviewCount, error)

	// Legacy methods (for backward compatibility)
	FindOneReview(ctx context.Context, reviewID, itemID string) (*models.Review, error)
	AllReviews(ctx context.Context, itemID string) ([]*models.Review, error)
	FindBySenderID(ctx context.Context, senderID string) ([]*models.Review, error)

	// Handler-compatible method names (matching assistants service)
	// Basic CRUD operations aliases
	CreateNewReview(ctx context.Context, senderID, itemID, itemType, content, categoryID, parentID string) (string, error)
	GetReviewByID(ctx context.Context, reviewID string) (*models.Review, error)
	GetAllReviewsForItem(ctx context.Context, itemID string) ([]*models.Review, error)
	EditReviewContent(ctx context.Context, reviewID, content string) error
	DeleteReviewByID(ctx context.Context, reviewID string) error

	// Review management operations aliases
	ApproveReviewByID(ctx context.Context, reviewID string) (*models.Review, error)
	RejectReviewByID(ctx context.Context, reviewID string) (*models.Review, error)
	FlagReviewAsInappropriate(ctx context.Context, reviewID string) (*models.Review, error)

	// Additional review operations aliases
	UpdateReviewContentByID(ctx context.Context, reviewID, content string) error
	RemoveReviewPermanently(ctx context.Context, reviewID string) error
	UnflagReviewByID(ctx context.Context, reviewID string) error
	SearchReviewsByKeyword(ctx context.Context, query string, limit int64) ([]*models.Review, error)

	// Query operations aliases
	GetReviewsBySenderID(ctx context.Context, senderID string) ([]*models.Review, error)
	GetAllApprovedReviews(ctx context.Context) ([]*models.Review, error)
	GetMostReviewedItems(ctx context.Context) ([]*models.ItemReviewCount, error)
	GetMostReviewedItemsByCategory(ctx context.Context, categoryID string, offset, limit int64) ([]*models.ItemReviewCount, error)

	// Legacy methods aliases
	FindReviewByIDAndItem(ctx context.Context, reviewID, itemID string) (*models.Review, error)
	GetAllReviewsByItemID(ctx context.Context, itemID string) ([]*models.Review, error)
	FindReviewsBySenderUserID(ctx context.Context, senderID string) ([]*models.Review, error)
}
