package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
)

type CancelTicket struct {
	TicketID     string
	Reason       string
	RefundAmount int64
}

type CancelTicketHandler struct {
	tickets   domain.TicketDomainRepository
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewCancelTicketHandler(
	tickets domain.TicketDomainRepository,
	matches domain.MatchDomainRepository,
	publisher ddd.EventPublisher[ddd.Event],
) CancelTicketHandler {
	return CancelTicketHandler{
		tickets:   tickets,
		matches:   matches,
		publisher: publisher,
	}
}

func (h CancelTicketHandler) CancelTicket(ctx context.Context, cmd CancelTicket) error {
	// Load the ticket
	ticket, err := h.tickets.Load(ctx, cmd.TicketID)
	if err != nil {
		return err
	}

	// Cancel the ticket using domain method
	cancelEvent, err := ticket.CancelTicket(cmd.Reason, cmd.RefundAmount)
	if err != nil {
		return err
	}

	// Save the ticket
	if err := h.tickets.Save(ctx, ticket); err != nil {
		return err
	}

	// Publish the ticket cancellation event
	if cancelEvent != nil {
		if err := h.publisher.Publish(ctx, cancelEvent); err != nil {
			return err
		}
	}

	// Update the match to reflect the cancelled ticket
	match, err := h.matches.Load(ctx, ticket.MatchID)
	if err != nil {
		return err
	}

	// Find and release the seat
	if sector, exists := match.Sectors[ticket.SectorID]; exists {
		if row, exists := sector.Rows[ticket.RowID]; exists {
			if seat, exists := row.Seats[ticket.SeatNumber]; exists {
				seat.Status = domain.SeatStatusAvailable
				seat.TicketID = ""
				sector.AvailableSeats++
				sector.SoldSeats--
			}
		}
	}

	// Create match ticket cancelled event
	matchCancelEventPayload := &domain.TicketCancelled{
		MatchID:      ticket.MatchID,
		TicketID:     cmd.TicketID,
		SectorID:     ticket.SectorID,
		RowID:        ticket.RowID,
		SeatNumber:   ticket.SeatNumber,
		Reason:       cmd.Reason,
		RefundAmount: cmd.RefundAmount,
		CancelledAt:  ticket.UpdatedAt,
	}
	matchCancelEvent := ddd.NewEvent(domain.TicketCancelledEvent, matchCancelEventPayload)

	// Update match sold tickets count
	match.SoldTickets--
	match.AvailableTickets++

	// Save the match
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish the match ticket cancelled event
	return h.publisher.Publish(ctx, matchCancelEvent)
}