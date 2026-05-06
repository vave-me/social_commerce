package queries

import (
	"context"
	"middleman/internal/es"
	"middleman/tickets/internal/domain"
)

type GetStadium struct {
	StadiumID string
}

type GetStadiumHandler struct {
	matches domain.MatchRepository
}

func NewGetStadiumHandler(matches domain.MatchRepository) GetStadiumHandler {
	return GetStadiumHandler{matches: matches}
}

func (h GetStadiumHandler) GetStadium(ctx context.Context, query GetStadium) (*domain.Stadium, error) {
	// Get matches by stadium to retrieve stadium information
	matches, err := h.matches.FindByStadium(ctx, query.StadiumID)
	if err != nil {
		return nil, err
	}

	// If no matches found, return error
	if len(matches) == 0 {
		return nil, domain.ErrInvalidStadium
	}

	// Convert StadiumInfo to Stadium
	// Note: In a real implementation, there would likely be a dedicated StadiumRepository
	stadiumInfo := matches[0].Stadium
	stadium := &domain.Stadium{
		Name:     stadiumInfo.Name,
		City:     stadiumInfo.City,
		Country:  stadiumInfo.Country,
		Capacity: stadiumInfo.Capacity,
	}
	stadium.Aggregate = es.NewAggregate(stadiumInfo.ID, domain.StadiumAggregate)
	
	// Set Location if available
	if stadiumInfo.Address != "" || stadiumInfo.Latitude != 0 || stadiumInfo.Longitude != 0 {
		stadium.Location = &domain.Location{
			Address:   stadiumInfo.Address,
			Latitude:  stadiumInfo.Latitude,
			Longitude: stadiumInfo.Longitude,
		}
	}
	
	return stadium, nil
}