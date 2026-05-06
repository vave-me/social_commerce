package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"

	"github.com/stackus/errors"
)

type RenewSeasonTicket struct {
	TicketID     string
	NewSeason    string
	RenewalPrice int64
	ValidFrom    time.Time
	ValidUntil   time.Time
	PaymentID    string
	OrderID      string
}

type RenewSeasonTicketResult struct {
	RenewalPrice int64
	ValidUntil   time.Time
}

type RenewSeasonTicketHandler struct {
	tickets   domain.TicketDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewRenewSeasonTicketHandler(tickets domain.TicketDomainRepository, publisher ddd.EventPublisher[ddd.Event]) RenewSeasonTicketHandler {
	return RenewSeasonTicketHandler{
		tickets:   tickets,
		publisher: publisher,
	}
}

func (h RenewSeasonTicketHandler) RenewSeasonTicket(ctx context.Context, cmd RenewSeasonTicket) (*RenewSeasonTicketResult, error) {
	// Load the existing season ticket
	ticket, err := h.tickets.Load(ctx, cmd.TicketID)
	if err != nil {
		return nil, err
	}

	// Validate this is a season ticket
	if ticket.Type != domain.TicketTypeSeason {
		return nil, errors.Wrap(errors.ErrBadRequest, "ticket is not a season ticket")
	}

	// Validate renewal parameters
	if cmd.ValidFrom.After(cmd.ValidUntil) {
		return nil, errors.Wrap(errors.ErrBadRequest, "valid from date must be before valid until date")
	}

	if cmd.RenewalPrice < 0 {
		return nil, errors.Wrap(errors.ErrBadRequest, "renewal price cannot be negative")
	}

	// Check if ticket is still valid or recently expired (allow renewal within reasonable time)
	now := time.Now()
	if now.After(ticket.ExpiresAt.Add(30*24*time.Hour)) { // Allow renewal up to 30 days after expiry
		return nil, errors.Wrap(errors.ErrBadRequest, "season ticket has expired too long ago to renew")
	}

	// Update ticket details for renewal - this should generate an event
	if renewalEvent, err := ticket.RenewSeasonTicket(cmd.NewSeason, cmd.RenewalPrice, cmd.ValidFrom, cmd.ValidUntil, cmd.PaymentID, cmd.OrderID); err != nil {
		return nil, err
	} else {
		// Save the renewed ticket
		if err := h.tickets.Save(ctx, ticket); err != nil {
			return nil, err
		}
		// Publish the renewal event if one was generated
		if renewalEvent != nil {
			if err := h.publisher.Publish(ctx, renewalEvent); err != nil {
				return nil, err
			}
		}
	}

	return &RenewSeasonTicketResult{
		RenewalPrice: cmd.RenewalPrice,
		ValidUntil:   cmd.ValidUntil,
	}, nil
}