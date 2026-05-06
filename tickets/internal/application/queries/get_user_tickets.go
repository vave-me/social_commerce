package queries

import (
	"context"
	"middleman/tickets/internal/domain"
)

type GetUserTickets struct {
	UserID       string
	IncludePast  bool
	IncludeFuture bool
}

type GetUserTicketsHandler struct {
	tickets domain.TicketRepository
}

func NewGetUserTicketsHandler(tickets domain.TicketRepository) GetUserTicketsHandler {
	return GetUserTicketsHandler{tickets: tickets}
}

func (h GetUserTicketsHandler) GetUserTickets(ctx context.Context, query GetUserTickets) ([]*domain.TicketSummary, int32, error) {
	var allTickets []*domain.Ticket
	
	if query.IncludeFuture {
		upcoming, err := h.tickets.GetUserUpcomingTickets(ctx, query.UserID)
		if err != nil {
			return nil, 0, err
		}
		allTickets = append(allTickets, upcoming...)
	}
	
	if query.IncludePast {
		past, err := h.tickets.GetUserPastTickets(ctx, query.UserID, 50) // Limit to 50 past tickets
		if err != nil {
			return nil, 0, err
		}
		allTickets = append(allTickets, past...)
	}
	
	// Convert tickets to ticket summaries
	summaries := make([]*domain.TicketSummary, len(allTickets))
	for i, ticket := range allTickets {
		summaries[i] = &domain.TicketSummary{
			ID:          ticket.ID(),
			MatchID:     ticket.MatchID,
			SectionName: ticket.SectorName,
			Row:         ticket.RowNumber,
			Seat:        int32(ticket.SeatNumber),
			Price:       ticket.Price,
			Status:      ticket.Status,
			MatchDate:   ticket.MatchDate,
			HomeTeam:    ticket.HomeTeam,
			AwayTeam:    ticket.AwayTeam,
		}
	}
	
	return summaries, int32(len(summaries)), nil
}