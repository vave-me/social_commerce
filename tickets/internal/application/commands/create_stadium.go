package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"

	"github.com/stackus/errors"
)

type CreateStadium struct {
	StadiumID string
	Name      string
	City      string
	Country   string
	Address   string
	Latitude  float64
	Longitude float64
	Capacity  int64
	YearBuilt int
	ImageURLs []string
	Facilities []string
}

type CreateStadiumResult struct {
	Stadium domain.Stadium
}

type CreateStadiumHandler struct {
	stadiums  domain.StadiumDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewCreateStadiumHandler(stadiums domain.StadiumDomainRepository, publisher ddd.EventPublisher[ddd.Event]) CreateStadiumHandler {
	return CreateStadiumHandler{
		stadiums:  stadiums,
		publisher: publisher,
	}
}

func (h CreateStadiumHandler) CreateStadium(ctx context.Context, cmd CreateStadium) error {
	// Validate input
	if cmd.StadiumID == "" {
		return errors.Wrap(errors.ErrBadRequest, "stadium ID is required")
	}

	if cmd.Name == "" {
		return errors.Wrap(errors.ErrBadRequest, "stadium name is required")
	}

	if cmd.City == "" {
		return errors.Wrap(errors.ErrBadRequest, "stadium city is required")
	}

	if cmd.Country == "" {
		return errors.Wrap(errors.ErrBadRequest, "stadium country is required")
	}

	if cmd.Capacity <= 0 {
		return errors.Wrap(errors.ErrBadRequest, "stadium capacity must be positive")
	}

	// Validate coordinates if provided
	if cmd.Latitude != 0 || cmd.Longitude != 0 {
		if cmd.Latitude < -90 || cmd.Latitude > 90 {
			return errors.Wrap(errors.ErrBadRequest, "latitude must be between -90 and 90")
		}
		if cmd.Longitude < -180 || cmd.Longitude > 180 {
			return errors.Wrap(errors.ErrBadRequest, "longitude must be between -180 and 180")
		}
	}

	// Validate year built if provided
	if cmd.YearBuilt != 0 && cmd.YearBuilt < 1800 {
		return errors.Wrap(errors.ErrBadRequest, "year built seems unrealistic")
	}

	// Create the stadium
	stadium := domain.NewStadium(cmd.StadiumID)
	
	// Create location
	location := domain.Location{
		Latitude:   cmd.Latitude,
		Longitude:  cmd.Longitude,
		Address:    cmd.Address,
		PostalCode: "", // Not provided in command, can be added later
	}
	
	// Set stadium fields
	stadium.Name = cmd.Name
	stadium.City = cmd.City
	stadium.Country = cmd.Country
	stadium.Capacity = cmd.Capacity
	stadium.Location = &location
	stadium.ImageURL = "" // Can be set from ImageURLs if needed
	stadium.Facilities = cmd.Facilities

	// Initialize empty slices if nil
	if stadium.Facilities == nil {
		stadium.Facilities = []string{}
	}
	
	// Set first image URL if provided
	if len(cmd.ImageURLs) > 0 {
		stadium.ImageURL = cmd.ImageURLs[0]
	}

	// Save the stadium
	if err := h.stadiums.Save(ctx, stadium); err != nil {
		return err
	}

	// Create and wrap stadium created event
	stadiumCreatedEventPayload := &domain.StadiumCreated{
		StadiumID: cmd.StadiumID,
		Name:      cmd.Name,
		City:      cmd.City,
		Country:   cmd.Country,
		Capacity:  cmd.Capacity,
	}
	stadiumCreatedEvent := ddd.NewEvent(domain.StadiumCreatedEvent, stadiumCreatedEventPayload)

	// Publish the stadium created event
	return h.publisher.Publish(ctx, stadiumCreatedEvent)
}