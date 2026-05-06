package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
)

type ValidateTicket struct {
	TicketID string
	Gate     string
	QRCode   string
}

type ValidateTicketResult struct {
	Valid      bool
	MatchID    string
	SectorName string
	RowNumber  string
	SeatNumber int
	Message    string
}

type ValidateTicketHandler struct {
	tickets   domain.TicketDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewValidateTicketHandler(tickets domain.TicketDomainRepository, publisher ddd.EventPublisher[ddd.Event]) ValidateTicketHandler {
	return ValidateTicketHandler{
		tickets:   tickets,
		publisher: publisher,
	}
}

func (h ValidateTicketHandler) ValidateTicket(ctx context.Context, cmd ValidateTicket) (*ValidateTicketResult, error) {
	ticket, err := h.tickets.Load(ctx, cmd.TicketID)
	if err != nil {
		return nil, err
	}

	result := &ValidateTicketResult{
		MatchID:    ticket.MatchID,
		SectorName: ticket.SectorName,
		RowNumber:  ticket.RowNumber,
		SeatNumber: ticket.SeatNumber,
	}

	// Validate the ticket
	validationEvent, err := ticket.ValidateTicket(cmd.Gate, cmd.QRCode)
	if err != nil {
		result.Valid = false
		result.Message = err.Error()
		return result, nil // Return result even on validation failure
	}

	// If validation successful, mark as used
	useEvent, err := ticket.UseTicket(cmd.Gate)
	if err != nil {
		result.Valid = false
		result.Message = err.Error()
		return result, nil
	}

	// Save the ticket
	if err := h.tickets.Save(ctx, ticket); err != nil {
		return nil, err
	}

	// Publish the validation event
	if validationEvent != nil {
		if err := h.publisher.Publish(ctx, validationEvent); err != nil {
			return nil, err
		}
	}

	// Publish the use event
	if useEvent != nil {
		if err := h.publisher.Publish(ctx, useEvent); err != nil {
			return nil, err
		}
	}

	result.Valid = true
	result.Message = "Ticket validated successfully"
	return result, nil
}