package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"
)

type (
	OpenMatchSales struct {
		MatchID      string
		SalesStartAt time.Time
		SalesEndAt   time.Time
	}

	OpenMatchSalesHandler struct {
		matches   domain.MatchDomainRepository
		publisher ddd.EventPublisher[ddd.Event]
	}
)

func NewOpenMatchSalesHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) OpenMatchSalesHandler {
	return OpenMatchSalesHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h OpenMatchSalesHandler) OpenMatchSales(ctx context.Context, cmd OpenMatchSales) (int64, error) {
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return 0, err
	}

	// Set sales dates if provided
	if !cmd.SalesStartAt.IsZero() {
		match.SalesStartDate = cmd.SalesStartAt
	}
	if !cmd.SalesEndAt.IsZero() {
		match.SalesEndDate = cmd.SalesEndAt
	}

	// Start ticket sales
	if event, err := match.StartTicketSales(); err != nil {
		return 0, err
	} else if event != nil {
		// Save the aggregate
		if err := h.matches.Save(ctx, match); err != nil {
			return 0, err
		}
		// Publish the event
		if err := h.publisher.Publish(ctx, event); err != nil {
			return 0, err
		}
	} else {
		// Save even if no event was generated
		if err := h.matches.Save(ctx, match); err != nil {
			return 0, err
		}
	}

	// Calculate total available tickets
	totalTickets := int64(0)
	for _, sector := range match.Sectors {
		totalTickets += sector.AvailableSeats
	}

	return totalTickets, nil
}