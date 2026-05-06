package domain

// StreamType represents the type of stream content
type StreamType string

const (
	StreamTypeMovie       StreamType = "movie"
	StreamTypeSeries      StreamType = "series"
	StreamTypeDocumentary StreamType = "documentary"
	StreamTypeLive        StreamType = "live"
	StreamTypeEducational StreamType = "educational"
	StreamTypeMusic       StreamType = "music"
	StreamTypeSports      StreamType = "sports"
)

// StreamStatus represents the status of a stream
type StreamStatus string

const (
	StreamStatusDraft      StreamStatus = "draft"
	StreamStatusProcessing StreamStatus = "processing"
	StreamStatusPublished  StreamStatus = "published"
	StreamStatusArchived   StreamStatus = "archived"
	StreamStatusDeleted    StreamStatus = "deleted"
	StreamStatusError      StreamStatus = "error"
	StreamStatusFailed     StreamStatus = "failed"
)

// ContentRating represents content rating/classification
type ContentRating string

const (
	ContentRatingG       ContentRating = "G"       // General audiences
	ContentRatingPG      ContentRating = "PG"      // Parental guidance
	ContentRatingPG13    ContentRating = "PG-13"   // Parents strongly cautioned
	ContentRatingR       ContentRating = "R"       // Restricted
	ContentRatingNC17    ContentRating = "NC-17"   // Adults only
	ContentRatingUnrated ContentRating = "UNRATED" // Not rated
)

// AccessType represents how users can access the stream
type AccessType string

const (
	AccessTypeFree         AccessType = "free"
	AccessTypeSubscription AccessType = "subscription"
	AccessTypeRental       AccessType = "rental"
	AccessTypePurchase     AccessType = "purchase"
	AccessTypePPV          AccessType = "ppv" // Pay per view
)