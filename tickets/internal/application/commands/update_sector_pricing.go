package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"

	"github.com/stackus/errors"
)

type UpdateSectorPricing struct {
	MatchID  string
	SectorID string
	NewPrice int64
}

type UpdateSectorPricingHandler struct {
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewUpdateSectorPricingHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) UpdateSectorPricingHandler {
	return UpdateSectorPricingHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h UpdateSectorPricingHandler) UpdateSectorPricing(ctx context.Context, cmd UpdateSectorPricing) (int64, int64, error) {
	// Load the match
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return 0, 0, err
	}

	// Find the sector
	sector, exists := match.Sectors[cmd.SectorID]
	if !exists {
		return 0, 0, domain.ErrSectorNotFound
	}

	// Validate new price
	if cmd.NewPrice < 0 {
		return 0, 0, errors.Wrap(errors.ErrBadRequest, "sector price cannot be negative")
	}

	// Store old price for result
	oldPrice := sector.BasePrice

	// Update sector price - this should generate an event from domain
	// The third parameter is for dynamic pricing - defaulting to false for now
	oldPriceResult, newPriceResult, err := match.UpdateSectorPricing(cmd.SectorID, cmd.NewPrice, false)
	if err != nil {
		return 0, 0, err
	}
	
	// Save the match
	if err := h.matches.Save(ctx, match); err != nil {
		return 0, 0, err
	}
	
	// Store the actual prices returned from the domain
	oldPrice = oldPriceResult
	newPrice := newPriceResult
	
	return oldPrice, newPrice, nil
}