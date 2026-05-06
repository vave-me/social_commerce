package queries

import (
	"context"
	"middleman/tickets/internal/domain"
)

type GetSectorAvailability struct {
	MatchID string
}

type SectorAvailabilityResult struct {
	MatchID      string
	Sectors      []domain.SectorAvailability
	TotalAvailable int64
	TotalCapacity  int64
}

type GetSectorAvailabilityHandler struct {
	matchCatalog domain.MatchCatalogRepository
}

func NewGetSectorAvailabilityHandler(matchCatalog domain.MatchCatalogRepository) GetSectorAvailabilityHandler {
	return GetSectorAvailabilityHandler{matchCatalog: matchCatalog}
}

func (h GetSectorAvailabilityHandler) GetSectorAvailability(ctx context.Context, query GetSectorAvailability) (*SectorAvailabilityResult, error) {
	sectors, err := h.matchCatalog.GetSectorAvailability(ctx, query.MatchID)
	if err != nil {
		return nil, err
	}

	var totalAvailable, totalCapacity int64
	for _, sector := range sectors {
		totalAvailable += sector.Available
		totalCapacity += sector.Total
	}

	return &SectorAvailabilityResult{
		MatchID:        query.MatchID,
		Sectors:        sectors,
		TotalAvailable: totalAvailable,
		TotalCapacity:  totalCapacity,
	}, nil
}