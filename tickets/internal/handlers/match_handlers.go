package handlers

import (
	"context"
	"fmt"
	"time"

	"middleman/internal/ddd"
	"middleman/internal/di"
	"middleman/tickets/internal/domain"
)

// matchHandlers listens to domain events and updates the Match catalog
type matchHandlers[T ddd.Event] struct {
	matchRepo domain.MatchCatalogRepository
}

var _ ddd.EventHandler[ddd.Event] = (*matchHandlers[ddd.Event])(nil)

func NewMatchHandlers(matchRepo domain.MatchCatalogRepository) ddd.EventHandler[ddd.Event] {
	return matchHandlers[ddd.Event]{matchRepo: matchRepo}
}

func RegisterMatchHandlers(subscriber ddd.EventSubscriber[ddd.Event], handlers ddd.EventHandler[ddd.Event]) {
	subscriber.Subscribe(handlers,
		domain.MatchCreatedEvent,
		domain.MatchUpdatedEvent,
		domain.MatchDateUpdatedEvent,
		domain.SectorAddedEvent,
		domain.RowAddedToSectorEvent,
		domain.SeatsInitializedEvent,
		domain.DynamicPricingSetEvent,
		domain.MatchPublishedEvent,
		domain.TicketSalesStartedEvent,
		domain.MatchStatusUpdatedEvent,
		domain.SeatReservedEvent,
		domain.SeatReleasedEvent,
		domain.MatchCancelledEvent,
		domain.MatchPostponedEvent,
		domain.AttendanceUpdatedEvent,
	)
}

func RegisterMatchHandlersTx(container di.Container) {
	handlers := ddd.EventHandlerFunc[ddd.Event](func(ctx context.Context, event ddd.Event) error {
		matchHandlers := di.Get(ctx, "matchHandlers").(ddd.EventHandler[ddd.Event])
		return matchHandlers.HandleEvent(ctx, event)
	})
	subscriber := container.Get("domainDispatcher").(*ddd.EventDispatcher[ddd.Event])

	RegisterMatchHandlers(subscriber, handlers)
}

func (h matchHandlers[T]) HandleEvent(ctx context.Context, event T) error {
	switch event.EventName() {

	case domain.MatchCreatedEvent:
		return h.onMatchCreated(ctx, event)
	case domain.MatchUpdatedEvent:
		return h.onMatchUpdated(ctx, event)
	case domain.MatchDateUpdatedEvent:
		return h.onMatchDateUpdated(ctx, event)
	case domain.SectorAddedEvent:
		return h.onSectorAdded(ctx, event)
	case domain.RowAddedToSectorEvent:
		return h.onRowAddedToSector(ctx, event)
	case domain.SeatsInitializedEvent:
		return h.onSeatsInitialized(ctx, event)
	case domain.DynamicPricingSetEvent:
		return h.onDynamicPricingSet(ctx, event)
	case domain.MatchPublishedEvent:
		return h.onMatchPublished(ctx, event)
	case domain.TicketSalesStartedEvent:
		return h.onTicketSalesStarted(ctx, event)
	case domain.MatchStatusUpdatedEvent:
		return h.onMatchStatusUpdated(ctx, event)
	case domain.SeatReservedEvent:
		return h.onSeatReserved(ctx, event)
	case domain.SeatReleasedEvent:
		return h.onSeatReleased(ctx, event)
	case domain.MatchCancelledEvent:
		return h.onMatchCancelled(ctx, event)
	case domain.MatchPostponedEvent:
		return h.onMatchPostponed(ctx, event)
	case domain.AttendanceUpdatedEvent:
		return h.onAttendanceUpdated(ctx, event)

	}

	return nil
}

// ---------------------------------------------------------------------------
// HANDLER IMPLEMENTATIONS
// ---------------------------------------------------------------------------

func (h matchHandlers[T]) onMatchCreated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.matchRepo.AddMatch(ctx, match)
}

func (h matchHandlers[T]) onMatchUpdated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.matchRepo.UpdateMatchDate(ctx, match.ID(), match.MatchDate)
}

func (h matchHandlers[T]) onMatchDateUpdated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.matchRepo.UpdateMatchDate(ctx, match.ID(), match.MatchDate)
}

func (h matchHandlers[T]) onSectorAdded(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find a sector to add (we don't know which one was just added)
	// This is a limitation of using the aggregate instead of the event
	for _, sector := range match.Sectors {
		return h.matchRepo.AddSector(ctx, match.ID(), *sector)
	}
	return nil
}

func (h matchHandlers[T]) onRowAddedToSector(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find a row to add (we don't know which one was just added)
	for _, sector := range match.Sectors {
		for _, row := range sector.Rows {
			return h.matchRepo.AddRowToSector(ctx, match.ID(), sector.ID, *row)
		}
	}
	return nil
}

func (h matchHandlers[T]) onSeatsInitialized(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find sectors with seats and initialize them
	for _, sector := range match.Sectors {
		for _, row := range sector.Rows {
			if len(row.Seats) > 0 {
				// Convert map to slice
				var seats []domain.MatchSeat
				for _, seat := range row.Seats {
					seats = append(seats, *seat)
				}
				return h.matchRepo.InitializeSeats(ctx, match.ID(), sector.ID, row.ID, seats)
			}
		}
	}
	return nil
}

func (h matchHandlers[T]) onDynamicPricingSet(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.matchRepo.SetDynamicPricing(ctx, match.ID(), match.DynamicPricing)
}

func (h matchHandlers[T]) onMatchPublished(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.matchRepo.PublishMatch(ctx, match.ID())
}

func (h matchHandlers[T]) onTicketSalesStarted(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.matchRepo.StartTicketSales(ctx, match.ID(), match.SalesStartDate)
}

func (h matchHandlers[T]) onMatchStatusUpdated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.matchRepo.UpdateMatchStatus(ctx, match.ID(), match.Status)
}

func (h matchHandlers[T]) onSeatReserved(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find the reserved seat in the match sectors
	for _, sector := range match.Sectors {
		for _, row := range sector.Rows {
			for _, seat := range row.Seats {
				if seat.Status == domain.SeatStatusReserved {
					ticketID := fmt.Sprintf("ticket-%s-%s-%d", match.ID(), row.ID, seat.Number)
					return h.matchRepo.ReserveSeat(ctx, match.ID(), sector.ID, row.ID, seat.Number, ticketID, time.Now().Add(15*time.Minute))
				}
			}
		}
	}
	return nil
}

func (h matchHandlers[T]) onSeatReleased(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find available seats that were previously reserved
	for _, sector := range match.Sectors {
		for _, row := range sector.Rows {
			for _, seat := range row.Seats {
				if seat.Status == domain.SeatStatusAvailable && seat.TicketID != "" {
					// This seat was released
					return h.matchRepo.ReleaseSeat(ctx, match.ID(), sector.ID, row.Number, seat.Number)
				}
			}
		}
	}
	return nil
}

func (h matchHandlers[T]) onMatchCancelled(ctx context.Context, event ddd.Event) error {
	e := event.Payload().(*domain.MatchCancelled)
	return h.matchRepo.CancelMatch(ctx, e.MatchID, e.Reason)
}

func (h matchHandlers[T]) onMatchPostponed(ctx context.Context, event ddd.Event) error {
	e := event.Payload().(*domain.MatchPostponed)
	return h.matchRepo.PostponeMatch(ctx, e.MatchID, e.NewDate, e.Reason)
}

func (h matchHandlers[T]) onAttendanceUpdated(ctx context.Context, event ddd.Event) error {
	e := event.Payload().(*domain.AttendanceUpdated)
	return h.matchRepo.UpdateAttendance(ctx, e.MatchID, int(e.Attendance))
}
