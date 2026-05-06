package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
)

type PurchaseTicket struct {
	TicketID     string
	MatchID      string
	SectorID     string
	RowID        string
	SeatNumber   int
	TicketType   domain.TicketType
	UserID       string
	UserName     string
	UserEmail    string
	UserPhone    string
	PaymentID    string
	OrderID      string
	Price        int64
	Transferable bool
}

type PurchaseTicketHandler struct {
	matches   domain.MatchDomainRepository
	tickets   domain.TicketDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewPurchaseTicketHandler(
	matches domain.MatchDomainRepository,
	tickets domain.TicketDomainRepository,
	publisher ddd.EventPublisher[ddd.Event],
) PurchaseTicketHandler {
	return PurchaseTicketHandler{
		matches:   matches,
		tickets:   tickets,
		publisher: publisher,
	}
}

func (h PurchaseTicketHandler) PurchaseTicket(ctx context.Context, cmd PurchaseTicket) error {
	// Load the match to get match details
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return err
	}

	// Get seat information
	sector := match.Sectors[cmd.SectorID]
	if sector == nil {
		return domain.ErrSectorNotFound
	}

	// Create the ticket
	ticket := domain.NewTicket(cmd.TicketID)
	
	ticketEvent, err := ticket.InitTicket(
		cmd.MatchID,
		match.MatchDate,
		match.HomeTeam.Name,
		match.AwayTeam.Name,
		match.Competition.Name,
		match.Stadium.Name,
		cmd.SectorID,
		sector.Name,
		cmd.RowID,
		sector.Rows[cmd.RowID].Number,
		cmd.SeatNumber,
		sector.EntranceGates[0], // Use first entrance gate
		cmd.TicketType,
		sector.Category,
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

	// Save the ticket
	if err := h.tickets.Save(ctx, ticket); err != nil {
		return err
	}

	// Create and wrap match ticket purchased event
	purchaseEventPayload := &domain.TicketPurchased{
		MatchID:     cmd.MatchID,
		TicketID:    cmd.TicketID,
		SectorID:    cmd.SectorID,
		RowID:       cmd.RowID,
		SeatNumber:  cmd.SeatNumber,
		UserID:      cmd.UserID,
		Price:       cmd.Price,
		Category:    sector.Category,
		PurchasedAt: ticket.CreatedAt,
	}
	purchaseEvent := ddd.NewEvent(domain.TicketPurchasedEvent, purchaseEventPayload)

	// Save the match
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish the ticket creation event
	if ticketEvent != nil {
		if err := h.publisher.Publish(ctx, ticketEvent); err != nil {
			return err
		}
	}

	// Publish the ticket purchase event
	return h.publisher.Publish(ctx, purchaseEvent)
}