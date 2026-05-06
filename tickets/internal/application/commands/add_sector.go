package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
)

type AddSector struct {
	MatchID       string
	SectorID      string
	Name          string
	Level         int
	Category      string
	TotalSeats    int64
	BasePrice     int64
	Amenities     []string
	EntranceGates []string
}

type AddSectorHandler struct {
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewAddSectorHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) AddSectorHandler {
	return AddSectorHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h AddSectorHandler) AddSector(ctx context.Context, cmd AddSector) error {
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return err
	}

	event, err := match.AddSector(
		cmd.SectorID,
		cmd.Name,
		cmd.Level,
		cmd.Category,
		cmd.TotalSeats,
		cmd.BasePrice,
		cmd.Amenities,
		cmd.EntranceGates,
	)
	if err != nil {
		return err
	}

	// Save the aggregate
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish the domain event
	return h.publisher.Publish(ctx, event)
}