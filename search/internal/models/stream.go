package models

import (
	"time"
)

// Stream represents a stream entity in the search index
type Stream struct {
	ID               string
	Title            string
	Description      string
	Synopsis         string
	StreamType       string // MOVIE, SERIES, DOCUMENTARY, LIVE, EDUCATIONAL, MUSIC, SPORTS
	StreamStatus     string // DRAFT, PROCESSING, PUBLISHED, ARCHIVED, DELETED
	StreamURL        string
	ThumbnailURL     string
	TrailerURL       string
	Duration         int64  // seconds
	ContentRating    string // G, PG, PG13, R, NC17, UNRATED
	AccessType       string // FREE, SUBSCRIPTION, RENTAL, PURCHASE, PPV
	SubscriptionTiers []string
	RentalPrice      int64
	RentalDuration   int64 // hours
	PurchasePrice    int64
	PPVPrice         int64
	AvailableQualities []string // SD, HD, FULL_HD, 4K
	DefaultQuality   string
	Genre            []string
	Tags             []string
	Directors        []string
	Producers        []string
	Studio           string
	Language         string
	Country          string
	ReleaseDate      time.Time
	
	// Series Information
	SeriesID         string
	SeasonNumber     int32
	EpisodeNumber    int32
	
	// Analytics
	ViewCount        int64
	LikeCount        int64
	DislikeCount     int64
	AverageRating    float64
	TotalRevenue     int64
	
	// Search fields
	Thumbnail        string
	UserID           string   // Content owner/uploader
	UserType         string
	CategoryID       string
	CategorySlug     string
	Status           string
	Lat              float64  // Optional geo-location for regional content
	Lng              float64
	EntityType       EntityType
	Metrics          *ItemMetric
	CreatedAt        time.Time
	UpdatedAt        time.Time
	PublishedAt      *time.Time
}