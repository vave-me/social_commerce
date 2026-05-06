package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
)

type (
	CloseMatchSales struct {
		MatchID string
	}

	CloseMatchSalesResult struct {
		TicketsSold      int64
		TicketsRemaining int64
	}

	CloseMatchSalesHandler struct {
		matches   domain.MatchDomainRepository
		publisher ddd.EventPublisher[ddd.Event]
	}
)

func NewCloseMatchSalesHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) CloseMatchSalesHandler {
	return CloseMatchSalesHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h CloseMatchSalesHandler) CloseMatchSales(ctx context.Context, cmd CloseMatchSales) (*CloseMatchSalesResult, error) {
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return nil, err
	}

	// Update match status to sales closed
	if event, err := match.UpdateMatchStatus(domain.MatchStatusScheduled); err != nil {
		return nil, err
	} else if event != nil {
		// Save the aggregate
		if err := h.matches.Save(ctx, match); err != nil {
			return nil, err
		}
		// Publish the event
		if err := h.publisher.Publish(ctx, event); err != nil {
			return nil, err
		}
	} else {
		// Save even if no event was generated
		if err := h.matches.Save(ctx, match); err != nil {
			return nil, err
		}
	}

	// Calculate statistics
	ticketsSold := match.SoldTickets
	ticketsRemaining := match.AvailableTickets

	return &CloseMatchSalesResult{
		TicketsSold:      ticketsSold,
		TicketsRemaining: ticketsRemaining,
	}, nil
}