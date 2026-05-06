package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"
)

type CreateMatch struct {
	ID              string
	HomeTeamID      string
	AwayTeamID      string
	StadiumID       string
	MatchDate       time.Time
	CompetitionType domain.CompetitionType
	CompetitionName string
	Round           int32
	Season          string
	SectorPricing   map[string]domain.SectorPricing
	SalesStartDate  time.Time
	SalesEndDate    time.Time
}

type CreateMatchHandler struct {
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewCreateMatchHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) CreateMatchHandler {
	return CreateMatchHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h CreateMatchHandler) CreateMatch(ctx context.Context, cmd CreateMatch) error {
	match := domain.NewMatch(cmd.ID)

	// Create Team structs from IDs (in a real system, you'd fetch from repository)
	homeTeam := domain.Team{
		ID:   cmd.HomeTeamID,
		Name: "Home Team", // Would be fetched from repository
	}
	awayTeam := domain.Team{
		ID:   cmd.AwayTeamID,
		Name: "Away Team", // Would be fetched from repository
	}

	// Create Competition struct
	competition := domain.Competition{
		ID:     "comp-" + cmd.Season,
		Name:   cmd.CompetitionName,
		Type:   cmd.CompetitionType,
		Season: cmd.Season,
		Round:  int(cmd.Round),
	}

	// Create StadiumInfo struct (in a real system, you'd fetch from repository)
	stadium := domain.StadiumInfo{
		ID:       cmd.StadiumID,
		Name:     "Stadium", // Would be fetched from repository
		Capacity: 50000,     // Would be fetched from repository
	}

	// If no sales dates provided, use defaults
	if cmd.SalesStartDate.IsZero() {
		cmd.SalesStartDate = time.Now()
	}
	if cmd.SalesEndDate.IsZero() {
		cmd.SalesEndDate = cmd.MatchDate.Add(-24 * time.Hour)
	}

	event, err := match.InitMatch(
		homeTeam,
		awayTeam,
		competition,
		cmd.MatchDate,
		stadium,
		cmd.SalesStartDate,
		cmd.SalesEndDate,
	)
	if err != nil {
		return err
	}

	// Apply sector pricing if provided
	if len(cmd.SectorPricing) > 0 {
		// Set dynamic pricing configuration
		basePrices := make(map[string]int64)
		for sectorID, pricing := range cmd.SectorPricing {
			basePrices[sectorID] = pricing.BasePrice
		}
		
		// Enable dynamic pricing if any sector has it enabled
		dynamicEnabled := false
		for _, pricing := range cmd.SectorPricing {
			if pricing.DynamicPricing {
				dynamicEnabled = true
				break
			}
		}
		
		if dynamicEnabled || len(basePrices) > 0 {
			if event, err := match.SetDynamicPricing(dynamicEnabled, basePrices); err != nil {
				return err
			} else if event != nil {
				// Save and publish the additional event
				if err := h.matches.Save(ctx, match); err != nil {
					return err
				}
				return h.publisher.Publish(ctx, event)
			}
		}
	}

	// Save the aggregate
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish the domain event
	return h.publisher.Publish(ctx, event)
}