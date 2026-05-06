package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
)

type InitializeSectorSeats struct {
	MatchID  string
	SectorID string
	Rows     []RowDefinition
}

type RowDefinition struct {
	RowID       string
	RowNumber   string
	StartSeat   int
	EndSeat     int
}

type InitializeSectorSeatsHandler struct {
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewInitializeSectorSeatsHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) InitializeSectorSeatsHandler {
	return InitializeSectorSeatsHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h InitializeSectorSeatsHandler) InitializeSectorSeats(ctx context.Context, cmd InitializeSectorSeats) error {
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return err
	}

	// Collect all events for publishing
	var events []ddd.Event

	// Add rows and initialize seats
	for _, row := range cmd.Rows {
		// First add the row
		if rowEvent, err := match.AddRowToSector(
			cmd.SectorID,
			row.RowID,
			row.RowNumber,
			row.EndSeat - row.StartSeat + 1,
		); err != nil {
			return err
		} else if rowEvent != nil {
			events = append(events, rowEvent)
		}

		// Then initialize seats in the row
		if seatsEvent, err := match.InitializeSeatsInRow(
			cmd.SectorID,
			row.RowID,
			row.StartSeat,
			row.EndSeat,
		); err != nil {
			return err
		} else if seatsEvent != nil {
			events = append(events, seatsEvent)
		}
	}

	// Save the aggregate
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish all events
	for _, event := range events {
		if err := h.publisher.Publish(ctx, event); err != nil {
			return err
		}
	}

	return nil
}