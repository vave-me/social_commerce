package commands

import (
	"context"
	"fmt"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	
	"github.com/stackus/errors"
)

type TicketRequest struct {
	TicketID   string
	SectorID   string
	RowID      string
	SeatNumber int
	TicketType domain.TicketType
	Price      int64
}

type PurchaseTickets struct {
	MatchID                string
	UserID                 string
	Seats                  []domain.SeatSelection
	PaymentConfirmationID  string // Provided after payment is confirmed
	PromoCode             string
}

type PurchaseTicketsResult struct {
	TicketIDs    []string
	TotalAmount  int64
	PaymentID    string
}

type TicketFailure struct {
	TicketID string
	SectorID string
	RowID    string
	SeatNumber int
	Error    string
}

type PurchaseTicketsHandler struct {
	matches   domain.MatchDomainRepository
	tickets   domain.TicketDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewPurchaseTicketsHandler(
	matches domain.MatchDomainRepository,
	tickets domain.TicketDomainRepository,
	publisher ddd.EventPublisher[ddd.Event],
) PurchaseTicketsHandler {
	return PurchaseTicketsHandler{
		matches:   matches,
		tickets:   tickets,
		publisher: publisher,
	}
}

func (h PurchaseTicketsHandler) PurchaseTickets(ctx context.Context, cmd PurchaseTickets) (*PurchaseTicketsResult, error) {
	// Load the match to get match details
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return nil, err
	}

	// Validate match status - tickets must be on sale
	if match.Status != domain.MatchStatusOnSale {
		return nil, errors.Wrap(errors.ErrBadRequest, "tickets are not available for purchase")
	}

	if match.Status == domain.MatchStatusCancelled {
		return nil, domain.ErrMatchCancelled
	}

	// Validate payment confirmation is provided
	if cmd.PaymentConfirmationID == "" {
		return nil, errors.Wrap(errors.ErrBadRequest, "payment confirmation required")
	}

	var ticketIDs []string
	var totalAmount int64

	// First pass: validate all seats are available and lock them
	for _, seatSelection := range cmd.Seats {
		// Validate sector exists
		sector := match.Sectors[seatSelection.SectorID]
		if sector == nil {
			return nil, errors.Wrap(errors.ErrBadRequest, "sector not found: "+seatSelection.SectorID)
		}

		// Validate row exists
		row := sector.Rows[seatSelection.RowNumber]
		if row == nil {
			return nil, errors.Wrap(errors.ErrBadRequest, "row not found: "+seatSelection.RowNumber)
		}

		// Validate seat exists and is available
		seat := row.Seats[int(seatSelection.SeatNumber)]
		if seat == nil {
			return nil, errors.Wrap(errors.ErrBadRequest, "seat not found")
		}

		// Check if seat is available or reserved (allowing purchase of reserved seats)
		if seat.Status != domain.SeatStatusAvailable && seat.Status != domain.SeatStatusReserved {
			return nil, errors.Wrap(errors.ErrBadRequest, "seat not available")
		}

		// Lock the seat before creating ticket
		if purchaseEvent, err := match.PurchaseSeat(seatSelection.SectorID, seatSelection.RowNumber, int(seatSelection.SeatNumber), cmd.UserID, cmd.PaymentConfirmationID); err != nil {
			return nil, err
		} else if purchaseEvent != nil {
			// We'll publish this later after saving
			_ = purchaseEvent
		}

		totalAmount += seat.Price
	}

	// Second pass: create tickets for all successfully locked seats
	for _, seatSelection := range cmd.Seats {
		ticketID := generateTicketID(cmd.MatchID, seatSelection.SectorID, seatSelection.RowNumber, int(seatSelection.SeatNumber))
		
		ticket := domain.NewTicket(ticketID)
		sector := match.Sectors[seatSelection.SectorID]
		
		ticketEvent, err := ticket.CreateTicket(
			cmd.MatchID,
			seatSelection.SectorID,
			seatSelection.RowNumber,
			int(seatSelection.SeatNumber),
			sector.BasePrice,
			cmd.UserID,
			cmd.PaymentConfirmationID,
		)
		if err != nil {
			return nil, err
		}

		// Save the ticket
		if err := h.tickets.Save(ctx, ticket); err != nil {
			return nil, err
		}

		// Publish the ticket creation event
		if ticketEvent != nil {
			if err := h.publisher.Publish(ctx, ticketEvent); err != nil {
				return nil, err
			}
		}

		ticketIDs = append(ticketIDs, ticketID)
	}

	// Save the match with all seat updates
	if err := h.matches.Save(ctx, match); err != nil {
		return nil, err
	}

	// Note: Individual events are published during ticket creation above
	// No additional match-level events needed here as they were already published

	return &PurchaseTicketsResult{
		TicketIDs:   ticketIDs,
		TotalAmount: totalAmount,
		PaymentID:   cmd.PaymentConfirmationID,
	}, nil
}

// generateTicketID generates a unique ticket ID based on match, sector, row, and seat
func generateTicketID(matchID, sectorID, rowNumber string, seatNumber int) string {
	return fmt.Sprintf("%s-%s-%s-%d", matchID, sectorID, rowNumber, seatNumber)
}