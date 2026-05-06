package domain

import (
	"middleman/internal/ddd"
	"middleman/internal/es"
	"time"

	"github.com/stackus/errors"
)

const StadiumAggregate = "tickets.Stadium"

var (
	ErrStadiumNameIsBlank = errors.Wrap(errors.ErrBadRequest, "the stadium name cannot be blank")
	ErrInvalidCapacity    = errors.Wrap(errors.ErrBadRequest, "stadium capacity must be greater than 0")
)

// SectorType represents the type of sector in a stadium
type SectorType string

const (
	SectorTypeVIP      SectorType = "vip"
	SectorTypePremium  SectorType = "premium"
	SectorTypeStandard SectorType = "standard"
	SectorTypeAway     SectorType = "away"
	SectorTypeFamily   SectorType = "family"
)

// Stadium represents a sports stadium aggregate
type Stadium struct {
	es.Aggregate
	Name       string
	City       string
	Country    string
	Capacity   int64
	Location   *Location
	Sections   []StadiumSection
	ImageURL   string
	Facilities []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Location represents geographic location
type Location struct {
	Latitude   float64
	Longitude  float64
	Address    string
	PostalCode string
}

// StadiumSection represents a section in the stadium
type StadiumSection struct {
	ID       string
	Name     string
	Type     SectorType
	Capacity int32
	Rows     []StadiumRow
}

// StadiumRow represents a row in a stadium section
type StadiumRow struct {
	ID        string
	Number    string
	SeatCount int32
	Seats     []StadiumSeat
}

// StadiumSeat represents a seat in a row
type StadiumSeat struct {
	Number                 int32
	IsAvailable            bool
	HasRestrictedView      bool
	IsWheelchairAccessible bool
}

// Key implements registry.Registerable
func (Stadium) Key() string { return StadiumAggregate }

// NewStadium creates a new stadium
func NewStadium(id string) *Stadium {
	s := &Stadium{
		Sections: make([]StadiumSection, 0),
	}
	s.Aggregate = es.NewAggregate(id, StadiumAggregate)
	return s
}

// InitStadium initializes a new stadium
func (s *Stadium) InitStadium(
	name, city, country string,
	capacity int64,
	location Location,
	sections []StadiumSection,
	imageURL string,
	facilities []string,
) (ddd.Event, error) {
	if name == "" {
		return nil, ErrStadiumNameIsBlank
	}

	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}

	s.Name = name
	s.City = city
	s.Country = country
	s.Capacity = capacity
	s.Location = &location
	s.Sections = sections
	s.ImageURL = imageURL
	s.Facilities = facilities
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()

	s.AddEvent(StadiumCreatedEvent, &StadiumCreated{
		StadiumID:  s.ID(),
		Name:       name,
		City:       city,
		Country:    country,
		Capacity:   capacity,
		Location:   location,
		Sections:   sections,
		ImageURL:   imageURL,
		Facilities: facilities,
		CreatedAt:  s.CreatedAt,
	})

	return ddd.NewEvent(StadiumCreatedEvent, s), nil
}

// ApplyEvent implements es.EventApplier
func (s *Stadium) ApplyEvent(event ddd.Event) error {
	switch e := event.Payload().(type) {
	case *StadiumCreated:
		s.Name = e.Name
		s.City = e.City
		s.Country = e.Country
		s.Capacity = e.Capacity
		s.Location = &e.Location
		s.Sections = e.Sections
		s.ImageURL = e.ImageURL
		s.Facilities = e.Facilities
		s.CreatedAt = e.CreatedAt
		s.UpdatedAt = e.CreatedAt

	default:
		return errors.ErrInternal.Msgf(
			"%T received the event %s with unexpected payload %T",
			s, event.EventName(), e)
	}
	return nil
}

// ToSnapshot implements es.Snapshotter
func (s Stadium) ToSnapshot() es.Snapshot {
	return StadiumV1{
		Name:       s.Name,
		City:       s.City,
		Country:    s.Country,
		Capacity:   s.Capacity,
		Location:   s.Location,
		Sections:   s.Sections,
		ImageURL:   s.ImageURL,
		Facilities: s.Facilities,
		CreatedAt:  s.CreatedAt,
		UpdatedAt:  s.UpdatedAt,
	}
}

// ApplySnapshot implements es.Snapshotter
func (s *Stadium) ApplySnapshot(snapshot es.Snapshot) error {
	switch v := snapshot.(type) {
	case *StadiumV1:
		s.Name = v.Name
		s.City = v.City
		s.Country = v.Country
		s.Capacity = v.Capacity
		s.Location = v.Location
		s.Sections = v.Sections
		s.ImageURL = v.ImageURL
		s.Facilities = v.Facilities
		s.CreatedAt = v.CreatedAt
		s.UpdatedAt = v.UpdatedAt

	default:
		return errors.ErrInternal.Msgf("%T is not a supported snapshot type", v)
	}
	return nil
}