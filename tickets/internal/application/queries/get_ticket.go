package queries

import (
	"context"
	"middleman/tickets/internal/domain"
)

type GetTicket struct {
	TicketID string
}

type GetTicketHandler struct {
	tickets domain.TicketRepository
	matches domain.MatchRepository
}

func NewGetTicketHandler(tickets domain.TicketRepository, matches domain.MatchRepository) GetTicketHandler {
	return GetTicketHandler{
		tickets: tickets,
		matches: matches,
	}
}

func (h GetTicketHandler) GetTicket(ctx context.Context, query GetTicket) (*domain.Ticket, *domain.Match, error) {
	ticket, err := h.tickets.Find(ctx, query.TicketID)
	if err != nil {
		return nil, nil, err
	}

	match, err := h.matches.Find(ctx, ticket.MatchID)
	if err != nil {
		return nil, nil, err
	}

	return ticket, match, nil
}