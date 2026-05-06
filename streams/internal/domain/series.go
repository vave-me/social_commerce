package domain

import (
	"middleman/internal/ddd"
	"middleman/internal/es"
	"time"

	"github.com/stackus/errors"
)

const SeriesAggregate = "streams.Series"

var (
	ErrSeriesTitleIsBlank   = errors.Wrap(errors.ErrBadRequest, "the series title cannot be blank")
	ErrSeasonAlreadyExists  = errors.Wrap(errors.ErrBadRequest, "season already exists")
	ErrEpisodeAlreadyExists = errors.Wrap(errors.ErrBadRequest, "episode already exists in this season")
	ErrInvalidSeasonNumber  = errors.Wrap(errors.ErrBadRequest, "invalid season number")
	ErrInvalidEpisodeNumber = errors.Wrap(errors.ErrBadRequest, "invalid episode number")
)

// Series represents a TV series aggregate (simplified stub for now)
type Series struct {
	es.Aggregate
	
	Title        string
	Description  string
	ThumbnailURL string
	Genre        []string
	Studio       string
	Seasons      map[int]*Season // SeasonNumber -> Season
	TotalSeasons int
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Season represents a season within a series
type Season struct {
	SeasonID      string
	SeasonNumber  int
	Title         string
	Description   string
	ThumbnailURL  string
	Episodes      map[int]*Episode // EpisodeNumber -> Episode
	TotalEpisodes int
	CreatedAt     time.Time
}

// Episode represents an episode within a season
type Episode struct {
	EpisodeID     string
	EpisodeNumber int
	StreamID      string // Reference to the actual stream
	Title         string
	Duration      int64
	AirDate       time.Time
}

var _ interface {
	es.EventApplier
	es.Snapshotter
} = (*Series)(nil)

func NewSeries(id string) *Series {
	return &Series{
		Aggregate: es.NewAggregate(id, SeriesAggregate),
		Seasons:   make(map[int]*Season),
	}
}

// Key implements registry.Registerable
func (Series) Key() string { return SeriesAggregate }

// InitSeries initializes a new series (simplified - no events for now)
func (s *Series) InitSeries(
	title, description, thumbnailURL string,
	genre []string,
	studio string,
) (ddd.Event, error) {
	if title == "" {
		return nil, ErrSeriesTitleIsBlank
	}

	// Simplified - just set the fields without events
	s.Title = title
	s.Description = description
	s.ThumbnailURL = thumbnailURL
	s.Genre = genre
	s.Studio = studio
	s.Status = "active"
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	
	return nil, nil
}

// AddSeason adds a new season to the series (simplified - no events for now)
func (s *Series) AddSeason(
	seasonNumber int,
	title, description, thumbnailURL string,
) (ddd.Event, error) {
	if seasonNumber <= 0 {
		return nil, ErrInvalidSeasonNumber
	}
	
	if _, exists := s.Seasons[seasonNumber]; exists {
		return nil, ErrSeasonAlreadyExists
	}

	// Simplified - just add the season without events
	s.Seasons[seasonNumber] = &Season{
		SeasonID:      s.ID() + "-S" + string(rune(seasonNumber)),
		SeasonNumber:  seasonNumber,
		Title:         title,
		Description:   description,
		ThumbnailURL:  thumbnailURL,
		Episodes:      make(map[int]*Episode),
		TotalEpisodes: 0,
		CreatedAt:     time.Now(),
	}
	s.TotalSeasons++
	s.UpdatedAt = time.Now()
	
	return nil, nil
}

// AddEpisode adds a new episode to a season (simplified - no events for now)
func (s *Series) AddEpisode(
	seasonNumber, episodeNumber int,
	streamID, title string,
	duration int64,
	airDate time.Time,
) (ddd.Event, error) {
	if seasonNumber <= 0 {
		return nil, ErrInvalidSeasonNumber
	}
	if episodeNumber <= 0 {
		return nil, ErrInvalidEpisodeNumber
	}

	season, exists := s.Seasons[seasonNumber]
	if !exists {
		return nil, errors.Wrap(errors.ErrNotFound, "season not found")
	}

	if _, exists := season.Episodes[episodeNumber]; exists {
		return nil, ErrEpisodeAlreadyExists
	}

	// Simplified - just add the episode without events
	season.Episodes[episodeNumber] = &Episode{
		EpisodeID:     s.ID() + "-S" + string(rune(seasonNumber)) + "E" + string(rune(episodeNumber)),
		EpisodeNumber: episodeNumber,
		StreamID:      streamID,
		Title:         title,
		Duration:      duration,
		AirDate:       airDate,
	}
	season.TotalEpisodes++
	s.UpdatedAt = time.Now()
	
	return nil, nil
}

// ApplyEvent implements es.EventApplier (simplified stub)
func (s *Series) ApplyEvent(event ddd.Event) error {
	// Simplified - no events to apply for now
	return nil
}

// ToSnapshot implements es.Snapshotter (simplified stub)
func (s *Series) ToSnapshot() es.Snapshot {
	// Return a simple struct that satisfies the interface
	return &seriesSnapshot{
		Title:        s.Title,
		Description:  s.Description,
		ThumbnailURL: s.ThumbnailURL,
		Genre:        s.Genre,
		Studio:       s.Studio,
		Status:       s.Status,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
	}
}

// ApplySnapshot implements es.Snapshotter (simplified stub)
func (s *Series) ApplySnapshot(snapshot es.Snapshot) error {
	// Simplified - no snapshot application for now
	return nil
}

// seriesSnapshot is a simple snapshot implementation
type seriesSnapshot struct {
	Title        string
	Description  string
	ThumbnailURL string
	Genre        []string
	Studio       string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (seriesSnapshot) SnapshotName() string { return "SeriesV1" }