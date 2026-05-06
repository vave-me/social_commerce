package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"

	"github.com/stackus/errors"
)

type CreateSeasonTicket struct {
	TicketID     string
	Season       string
	UserID       string
	UserName     string
	UserEmail    string
	UserPhone    string
	PaymentID    string
	OrderID      string
	SectorID     string
	RowID        string
	SeatNumber   int
	Price        int64
	ValidFrom    time.Time
	ValidUntil   time.Time
	StadiumID    string
	HomeTeam     string
	Transferable bool
}

type CreateSeasonTicketHandler struct {
	tickets   domain.TicketDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewCreateSeasonTicketHandler(tickets domain.TicketDomainRepository, publisher ddd.EventPublisher[ddd.Event]) CreateSeasonTicketHandler {
	return CreateSeasonTicketHandler{
		tickets:   tickets,
		publisher: publisher,
	}
}

func (h CreateSeasonTicketHandler) CreateSeasonTicket(ctx context.Context, cmd CreateSeasonTicket) error {
	// Validate input
	if cmd.TicketID == "" || cmd.UserID == "" || cmd.Season == "" {
		return errors.Wrap(errors.ErrBadRequest, "ticket ID, user ID, and season are required")
	}

	if cmd.ValidFrom.After(cmd.ValidUntil) {
		return errors.Wrap(errors.ErrBadRequest, "valid from date must be before valid until date")
	}

	if cmd.Price < 0 {
		return errors.Wrap(errors.ErrBadRequest, "season ticket price cannot be negative")
	}

	// Create the season ticket
	ticket := domain.NewTicket(cmd.TicketID)
	
	// For season tickets, we use a generic match structure since it covers multiple matches
	ticketEvent, err := ticket.InitTicket(
		"SEASON-"+cmd.Season, // Use season as match ID
		cmd.ValidFrom,        // Use valid from as match date
		cmd.HomeTeam,
		"Various",                    // Away team is various for season tickets
		cmd.Season+" Season",         // Competition name
		"", // Stadium name will be set based on stadium ID
		cmd.SectorID,
		"", // Sector name will be determined by the sector
		cmd.RowID,
		"", // Row number will be determined by the row
		cmd.SeatNumber,
		"", // Entrance gate will be determined by sector
		domain.TicketTypeSeason,
		"Season", // Category for season tickets
		cmd.Price,
		cmd.UserID,
		cmd.UserName,
		cmd.UserEmail,
		cmd.UserPhone,
		cmd.UserID, // Purchaser is same as owner initially
		cmd.PaymentID,
		cmd.OrderID,
		cmd.Transferable,
	)
	if err != nil {
		return err
	}

	// Override the expires at for season tickets to use ValidUntil
	ticket.ExpiresAt = cmd.ValidUntil

	// Save the ticket
	if err := h.tickets.Save(ctx, ticket); err != nil {
		return err
	}

	// Publish the domain event
	if ticketEvent != nil {
		return h.publisher.Publish(ctx, ticketEvent)
	}

	return nil
}