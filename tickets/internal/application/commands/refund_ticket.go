package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"

	"github.com/google/uuid"
)

type RefundTicket struct {
	TicketID     string
	Reason       string
	RefundAmount int64
}

type RefundTicketHandler struct {
	tickets   domain.TicketDomainRepository
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewRefundTicketHandler(
	tickets domain.TicketDomainRepository,
	matches domain.MatchDomainRepository,
	publisher ddd.EventPublisher[ddd.Event],
) RefundTicketHandler {
	return RefundTicketHandler{
		tickets:   tickets,
		matches:   matches,
		publisher: publisher,
	}
}

func (h RefundTicketHandler) RefundTicket(ctx context.Context, cmd RefundTicket) (int64, string, error) {
	// Load the ticket
	ticket, err := h.tickets.Load(ctx, cmd.TicketID)
	if err != nil {
		return 0, "", err
	}

	// Determine refund amount if not specified
	refundAmount := cmd.RefundAmount
	if refundAmount == 0 {
		refundAmount = ticket.Price // Full refund by default
	}

	// Cancel the ticket with refund
	cancelEvent, err := ticket.CancelTicket(cmd.Reason, refundAmount)
	if err != nil {
		return 0, "", err
	}

	// Save the ticket
	if err := h.tickets.Save(ctx, ticket); err != nil {
		return 0, "", err
	}

	// Publish the ticket cancellation event
	if cancelEvent != nil {
		if err := h.publisher.Publish(ctx, cancelEvent); err != nil {
			return 0, "", err
		}
	}

	// Update the match to reflect the refunded ticket
	match, err := h.matches.Load(ctx, ticket.MatchID)
	if err != nil {
		return 0, "", err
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

	// Create and wrap match ticket cancelled event
	matchCancelEventPayload := &domain.TicketCancelled{
		MatchID:      ticket.MatchID,
		TicketID:     cmd.TicketID,
		SectorID:     ticket.SectorID,
		RowID:        ticket.RowID,
		SeatNumber:   ticket.SeatNumber,
		Reason:       cmd.Reason,
		RefundAmount: refundAmount,
		CancelledAt:  time.Now(),
	}
	matchCancelEvent := ddd.NewEvent(domain.TicketCancelledEvent, matchCancelEventPayload)

	// Update match sold tickets count
	match.SoldTickets--
	match.AvailableTickets++

	// Save the match
	if err := h.matches.Save(ctx, match); err != nil {
		return 0, "", err
	}

	// Publish the match ticket cancelled event
	if err := h.publisher.Publish(ctx, matchCancelEvent); err != nil {
		return 0, "", err
	}

	// Generate a refund ID for tracking
	refundID := uuid.New().String()

	return refundAmount, refundID, nil
}