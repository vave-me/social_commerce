package domain

import "errors"

// Stream errors
var (
	ErrStreamNotFound      = errors.New("stream not found")
	ErrStreamAlreadyActive = errors.New("stream already active")
	ErrStreamNotActive     = errors.New("stream not active")
	ErrMaxViewersReached   = errors.New("maximum viewers reached")
	ErrInvalidStreamState  = errors.New("invalid stream state")
	ErrStreamExpired       = errors.New("stream has expired")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidPrice        = errors.New("invalid price")
	ErrAccessDenied        = errors.New("access denied")
	ErrAlreadyPurchased    = errors.New("already purchased")
	ErrStreamNotPublished  = errors.New("stream not published")
)

// Series errors
var (
	ErrSeriesNotFound  = errors.New("series not found")
	ErrSeasonNotFound  = errors.New("season not found")
	ErrEpisodeNotFound = errors.New("episode not found")
	ErrInvalidSeason   = errors.New("invalid season")
	ErrInvalidEpisode  = errors.New("invalid episode")
)

// Recording errors
var (
	ErrRecordingNotFound    = errors.New("recording not found")
	ErrMissingRecordingID   = errors.New("missing recording ID")
	ErrMissingStreamID      = errors.New("missing stream ID")
	ErrMissingTitle         = errors.New("missing title")
	ErrInvalidDuration      = errors.New("invalid duration")
	ErrInvalidFileSize      = errors.New("invalid file size")
	ErrInvalidAccessLevel   = errors.New("invalid access level")
	ErrPriceNotAllowed      = errors.New("price not allowed for non-premium content")
	ErrAlreadyPublished     = errors.New("recording already published")
	ErrNotPublished         = errors.New("recording not published")
)

// Live stream errors
var (
	ErrStreamAlreadyStarted    = errors.New("stream already started")
	ErrStreamNotStarted        = errors.New("stream not started")
	ErrStreamAlreadyStopped    = errors.New("stream already stopped")
	ErrInvalidStreamConfig     = errors.New("invalid stream configuration")
	ErrViewerNotFound          = errors.New("viewer not found")
	ErrSessionNotFound         = errors.New("session not found")
	ErrInvalidHealthMetrics    = errors.New("invalid health metrics")
	ErrDRMAlreadyConfigured    = errors.New("DRM already configured")
	ErrCDNEndpointExists       = errors.New("CDN endpoint already exists")
	ErrRecordingAlreadyEnabled = errors.New("recording already enabled")
)

// Webhook errors
var (
	ErrWebhookNotFound       = errors.New("webhook subscription not found")
	ErrWebhookInvalidURL     = errors.New("invalid webhook URL")
	ErrWebhookDeliveryFailed = errors.New("webhook delivery failed")
	ErrWebhookMaxRetries     = errors.New("webhook max retries exceeded")
)

// Auth errors
var (
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidToken      = errors.New("invalid token")
	ErrTokenExpired      = errors.New("token expired")
	ErrInsufficientScope = errors.New("insufficient scope")
)

// Validation errors
var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrMissingField      = errors.New("required field missing")
	ErrInvalidFormat     = errors.New("invalid format")
	ErrValueOutOfRange   = errors.New("value out of range")
	ErrDuplicateResource = errors.New("duplicate resource")
)

// Infrastructure errors
var (
	ErrDatabaseConnection = errors.New("database connection failed")
	ErrCacheUnavailable   = errors.New("cache unavailable")
	ErrExternalService    = errors.New("external service error")
	ErrTimeout            = errors.New("operation timeout")
)