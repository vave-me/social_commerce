package queries

import (
	"context"
	"middleman/tickets/internal/domain"
)

type GetUpcomingMatches struct {
	Limit  int32
	Offset int32
}

type GetUpcomingMatchesHandler struct {
	matches domain.MatchRepository
}

func NewGetUpcomingMatchesHandler(matches domain.MatchRepository) GetUpcomingMatchesHandler {
	return GetUpcomingMatchesHandler{matches: matches}
}

func (h GetUpcomingMatchesHandler) GetUpcomingMatches(ctx context.Context, query GetUpcomingMatches) ([]*domain.Match, int32, error) {
	// Get upcoming matches with pagination
	limit := query.Limit
	if limit <= 0 {
		limit = 20 // Default limit
	}

	// Get one extra match to check if there are more results
	matches, err := h.matches.GetUpcoming(ctx, int(limit+1))
	if err != nil {
		return nil, 0, err
	}

	// Apply offset filtering
	startIndex := int(query.Offset)
	if startIndex >= len(matches) {
		return []*domain.Match{}, 0, nil
	}

	// Calculate end index
	endIndex := startIndex + int(limit)
	if endIndex > len(matches) {
		endIndex = len(matches)
	}

	// Slice matches for pagination
	paginatedMatches := matches[startIndex:endIndex]

	// Calculate total count (simplified - in real implementation, this would be a separate query)
	totalCount := int32(len(matches))
	
	return paginatedMatches, totalCount, nil
}