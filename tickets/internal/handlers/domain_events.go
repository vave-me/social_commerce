package handlers

import (
	"context"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"middleman/internal/am"
	"middleman/internal/ddd"
	"middleman/internal/errorsotel"
	"middleman/tickets/internal/domain"
	"middleman/tickets/ticketspb"

	"time"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type domainHandlers[T ddd.Event] struct {
	publisher am.EventPublisher
}

var _ ddd.EventHandler[ddd.Event] = (*domainHandlers[ddd.Event])(nil)

func NewDomainEventHandlers(publisher am.EventPublisher) ddd.EventHandler[ddd.Event] {
	return &domainHandlers[ddd.Event]{
		publisher: publisher,
	}
}

func RegisterDomainEventHandlers(subscriber ddd.EventSubscriber[ddd.Event], handlers ddd.EventHandler[ddd.Event]) {
	subscriber.Subscribe(handlers,
		// Match events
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
		domain.SeatPurchasedEvent,
		domain.SectorPricingUpdatedEvent,
		domain.TicketPurchasedEvent,
		domain.MatchCancelledEvent,
		domain.MatchPostponedEvent,
		domain.AttendanceUpdatedEvent,

		// Ticket events
		domain.TicketCreatedEvent,
		domain.TicketTransferredEvent,
		domain.TicketValidatedEvent,
		domain.TicketUsedEvent,
		domain.TicketCancelledEvent,
		domain.TicketCancelledDomainEvent,
		domain.TicketRefundedEvent,
		domain.TicketExpiredEvent,
	)
}

func (h domainHandlers[T]) HandleEvent(ctx context.Context, event T) (err error) {

	span := trace.SpanFromContext(ctx)
	defer func(started time.Time) {
		if err != nil {
			span.AddEvent(
				"Encountered an error handling domain event",
				trace.WithAttributes(errorsotel.ErrAttrs(err)...),
			)
		}
		span.AddEvent("Handled domain event", trace.WithAttributes(
			attribute.Int64("TookMS", time.Since(started).Milliseconds()),
		))
	}(time.Now())

	span.AddEvent("Handling domain event", trace.WithAttributes(
		attribute.String("Event", event.EventName()),
	))
	switch event.EventName() {

	// Match events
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
	case domain.SeatPurchasedEvent:
		return h.onSeatPurchased(ctx, event)
	case domain.SectorPricingUpdatedEvent:
		return h.onSectorPricingUpdated(ctx, event)
	case domain.TicketPurchasedEvent:
		return h.onTicketPurchased(ctx, event)
	case domain.MatchCancelledEvent:
		return h.onMatchCancelled(ctx, event)
	case domain.MatchPostponedEvent:
		return h.onMatchPostponed(ctx, event)
	case domain.AttendanceUpdatedEvent:
		return h.onAttendanceUpdated(ctx, event)

	// Ticket events
	case domain.TicketCreatedEvent:
		return h.onTicketCreated(ctx, event)
	case domain.TicketTransferredEvent:
		return h.onTicketTransferred(ctx, event)
	case domain.TicketValidatedEvent:
		return h.onTicketValidated(ctx, event)
	case domain.TicketUsedEvent:
		return h.onTicketUsed(ctx, event)
	case domain.TicketCancelledEvent:
		return h.onTicketCancelled(ctx, event)
	case domain.TicketCancelledDomainEvent:
		return h.onTicketCancelledDomain(ctx, event)
	case domain.TicketRefundedEvent:
		return h.onTicketRefunded(ctx, event)
	case domain.TicketExpiredEvent:
		return h.onTicketExpired(ctx, event)
	}
	return nil

}

// Match event handlers
func (h domainHandlers[T]) onMatchCreated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.publisher.Publish(ctx, "tickets.MatchAggregateChannel",
		ddd.NewEvent("tickets.MatchCreated", &ticketspb.MatchCreated{
			MatchId:         match.ID(),
			HomeTeamId:      match.HomeTeam.ID,
			AwayTeamId:      match.AwayTeam.ID,
			StadiumId:       match.Stadium.ID,
			MatchDate:       timestamppb.New(match.MatchDate),
			CompetitionType: string(match.Competition.Type),
			CompetitionName: match.Competition.Name,
			CreatedAt:       timestamppb.New(match.CreatedAt),
		}),
	)
}
func (h domainHandlers[T]) onMatchUpdated(ctx context.Context, event ddd.Event) error {
	// TODO: Implement when MatchUpdated protobuf is available
	return nil
}

func (h domainHandlers[T]) onMatchDateUpdated(ctx context.Context, event ddd.Event) error {
	// TODO: Implement when MatchDateUpdated protobuf is available
	return nil
}

func (h domainHandlers[T]) onSectorAdded(ctx context.Context, event ddd.Event) error {
	// TODO: Implement when SectorAdded protobuf is available
	return nil
}

// Placeholder implementations for match events - TODO: implement proper protobuf handling
func (h domainHandlers[T]) onRowAddedToSector(ctx context.Context, event ddd.Event) error {
	return nil // TODO: Implement when protobuf is ready
}

func (h domainHandlers[T]) onSeatsInitialized(ctx context.Context, event ddd.Event) error {
	return nil // TODO: Implement when protobuf is ready
}

func (h domainHandlers[T]) onDynamicPricingSet(ctx context.Context, event ddd.Event) error {
	return nil // TODO: Implement when protobuf is ready
}

func (h domainHandlers[T]) onMatchPublished(ctx context.Context, event ddd.Event) error {
	return nil // TODO: Implement when protobuf is ready
}

func (h domainHandlers[T]) onTicketSalesStarted(ctx context.Context, event ddd.Event) error {
	return nil // TODO: Implement when protobuf is ready
}

func (h domainHandlers[T]) onMatchStatusUpdated(ctx context.Context, event ddd.Event) error {
	return nil // TODO: Implement when protobuf is ready
}

func (h domainHandlers[T]) onSeatReserved(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find the reserved seat in the match sectors
	for _, sector := range match.Sectors {
		for _, row := range sector.Rows {
			for _, seat := range row.Seats {
				if seat.Status == domain.SeatStatusReserved && seat.ReservedUntil.After(time.Now()) {
					return h.publisher.Publish(ctx, "tickets.MatchAggregateChannel",
						ddd.NewEvent("tickets.TicketReserved", &ticketspb.TicketReserved{
							TicketId:   match.ID() + "-" + sector.ID + "-" + row.ID + "-" + string(rune(seat.Number)),
							UserId:     "", // TODO: Add user ID to Match aggregate if needed
							ReservedAt: timestamppb.New(time.Now()),
							ExpiresAt:  timestamppb.New(seat.ReservedUntil),
						}),
					)
				}
			}
		}
	}
	return nil
}

func (h domainHandlers[T]) onSeatReleased(ctx context.Context, event ddd.Event) error {
	// Seat released events are typically internal to the match aggregate
	// No external integration event needed for seat release
	return nil
}

func (h domainHandlers[T]) onSeatPurchased(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find the sold seat in the match sectors
	for _, sector := range match.Sectors {
		for _, row := range sector.Rows {
			for _, seat := range row.Seats {
				if seat.Status == domain.SeatStatusSold && seat.TicketID != "" {
					return h.publisher.Publish(ctx, "tickets.MatchAggregateChannel",
						ddd.NewEvent("tickets.TicketPurchased", &ticketspb.TicketPurchased{
							TicketId:    seat.TicketID,
							UserId:      "", // TODO: Add user ID to seat if needed
							PaymentId:   "", // TODO: Add payment ID to seat if needed
							PricePaid:   seat.Price,
							PurchasedAt: timestamppb.New(time.Now()),
						}),
					)
				}
			}
		}
	}
	return nil
}

func (h domainHandlers[T]) onSectorPricingUpdated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	// Find the updated sector
	for _, sector := range match.Sectors {
		return h.publisher.Publish(ctx, "tickets.MatchAggregateChannel",
			ddd.NewEvent("tickets.SectorPriceUpdated", &ticketspb.SectorPriceUpdated{
				MatchId:   match.ID(),
				SectorId:  sector.ID,
				OldPrice:  0, // TODO: Track old price in aggregate
				NewPrice:  sector.BasePrice,
				Reason:    "Dynamic pricing update",
				UpdatedAt: timestamppb.New(time.Now()),
			}),
		)
	}
	return nil
}

func (h domainHandlers[T]) onTicketPurchased(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketPurchased", &ticketspb.TicketPurchased{
			TicketId:    ticket.ID(),
			UserId:      ticket.OwnerID,
			PaymentId:   ticket.PaymentID,
			PricePaid:   ticket.Price,
			PurchasedAt: timestamppb.New(ticket.PurchaseDate),
		}),
	)
}

func (h domainHandlers[T]) onMatchCancelled(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.publisher.Publish(ctx, "tickets.MatchAggregateChannel",
		ddd.NewEvent("tickets.MatchCancelled", &ticketspb.MatchCancelled{
			MatchId:     match.ID(),
			Reason:      "Match cancelled", // TODO: Store cancellation reason in match
			CancelledAt: timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onMatchPostponed(ctx context.Context, event ddd.Event) error {
	// The event payload is the Match aggregate itself
	match := event.Payload().(*domain.Match)
	return h.publisher.Publish(ctx, "tickets.MatchAggregateChannel",
		ddd.NewEvent("tickets.MatchPostponed", &ticketspb.MatchPostponed{
			MatchId:      match.ID(),
			OriginalDate: timestamppb.New(time.Now()),  // TODO: Store original date
			NewDate:      timestamppb.New(match.MatchDate),
			Reason:       "Match postponed", // TODO: Store postponement reason
			PostponedAt:  timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onAttendanceUpdated(ctx context.Context, event ddd.Event) error {
	return nil // TODO: Implement when protobuf is ready
}

// Ticket domain event handlers
func (h domainHandlers[T]) onTicketCreated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself, like in products service
	ticket := event.Payload().(*domain.Ticket)
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketCreated", &ticketspb.TicketCreated{
			TicketId:   ticket.ID(),
			MatchId:    ticket.MatchID,
			SectorId:   ticket.SectorID,
			RowNumber:  ticket.RowNumber,
			SeatNumber: int32(ticket.SeatNumber),
			Price:      ticket.Price,
			CreatedAt:  timestamppb.New(ticket.CreatedAt),
		}),
	)
}

func (h domainHandlers[T]) onTicketTransferred(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	// We need to get transfer details from the ticket's last transfer
	// For now, just use the current owner
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketTransferred", &ticketspb.TicketTransferred{
			TicketId:     ticket.ID(),
			FromUserId:   "", // TODO: track previous owner
			ToUserId:     ticket.OwnerID,
			Reason:       "Transfer",
			TransferredAt: timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onTicketValidated(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketValidated", &ticketspb.TicketValidated{
			TicketId:     ticket.ID(),
			GateNumber:   ticket.EntranceGate,
			ValidatorId:  "", // TODO: Add to domain if needed
			ValidatedAt:  timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onTicketUsed(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	// No TicketUsed in protobuf, use TicketValidated as substitute
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketValidated", &ticketspb.TicketValidated{
			TicketId:     ticket.ID(),
			GateNumber:   ticket.EntranceGate,
			ValidatedAt:  timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onTicketCancelled(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketCancelled", &ticketspb.TicketCancelled{
			TicketId:    ticket.ID(),
			Reason:      "Ticket cancelled", // TODO: Store cancellation reason in ticket
			CancelledAt: timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onTicketCancelledDomain(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketCancelled", &ticketspb.TicketCancelled{
			TicketId:    ticket.ID(),
			Reason:      "Cancelled", // TODO: Store cancellation reason in ticket
			CancelledAt: timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onTicketRefunded(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.TicketRefunded", &ticketspb.TicketRefunded{
			TicketId:     ticket.ID(),
			RefundAmount: ticket.Price, // TODO: Store refund amount separately if partial refunds are allowed
			Reason:       "Ticket refunded", // TODO: Store refund reason in ticket
			RefundedAt:   timestamppb.New(time.Now()),
		}),
	)
}

func (h domainHandlers[T]) onTicketExpired(ctx context.Context, event ddd.Event) error {
	// The event payload is the Ticket aggregate itself
	ticket := event.Payload().(*domain.Ticket)
	return h.publisher.Publish(ctx, "tickets.TicketAggregateChannel",
		ddd.NewEvent("tickets.ReservationExpired", &ticketspb.ReservationExpired{
			TicketId:  ticket.ID(),
			UserId:    ticket.OwnerID,
			ExpiredAt: timestamppb.New(ticket.ExpiresAt),
		}),
	)
}
