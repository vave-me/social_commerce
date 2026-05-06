package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"
)

type TransferTicket struct {
	TicketID    string
	ToUserID    string
	ToUserName  string
	ToUserEmail string
	ToUserPhone string
	Reason      string
}

type TransferTicketHandler struct {
	tickets   domain.TicketDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewTransferTicketHandler(tickets domain.TicketDomainRepository, publisher ddd.EventPublisher[ddd.Event]) TransferTicketHandler {
	return TransferTicketHandler{
		tickets:   tickets,
		publisher: publisher,
	}
}

func (h TransferTicketHandler) TransferTicket(ctx context.Context, cmd TransferTicket) (time.Time, error) {
	ticket, err := h.tickets.Load(ctx, cmd.TicketID)
	if err != nil {
		return time.Time{}, err
	}

	event, err := ticket.TransferTicket(
		cmd.ToUserID,
		cmd.ToUserName,
		cmd.ToUserEmail,
		cmd.ToUserPhone,
		cmd.Reason,
	)
	if err != nil {
		return time.Time{}, err
	}

	// Save the ticket
	if err := h.tickets.Save(ctx, ticket); err != nil {
		return time.Time{}, err
	}

	// Publish the domain event
	if err := h.publisher.Publish(ctx, event); err != nil {
		return time.Time{}, err
	}

	// Return the transfer timestamp
	return time.Now(), nil
}