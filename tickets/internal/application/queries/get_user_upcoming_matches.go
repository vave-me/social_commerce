package queries

import (
	"context"
	"middleman/tickets/internal/domain"
)

type GetUserUpcomingMatches struct {
	UserID string
}

type GetUserUpcomingMatchesHandler struct {
	tickets domain.TicketRepository
	matches domain.MatchRepository
}

func NewGetUserUpcomingMatchesHandler(tickets domain.TicketRepository, matches domain.MatchRepository) GetUserUpcomingMatchesHandler {
	return GetUserUpcomingMatchesHandler{
		tickets: tickets,
		matches: matches,
	}
}

func (h GetUserUpcomingMatchesHandler) GetUserUpcomingMatches(ctx context.Context, query GetUserUpcomingMatches) ([]*domain.Match, error) {
	// Get user's upcoming tickets
	upcomingTickets, err := h.tickets.GetUserUpcomingTickets(ctx, query.UserID)
	if err != nil {
		return nil, err
	}

	// Extract unique match IDs
	matchIDMap := make(map[string]bool)
	for _, ticket := range upcomingTickets {
		matchIDMap[ticket.MatchID] = true
	}

	// Fetch matches for unique match IDs
	var matches []*domain.Match
	for matchID := range matchIDMap {
		match, err := h.matches.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, nil
}