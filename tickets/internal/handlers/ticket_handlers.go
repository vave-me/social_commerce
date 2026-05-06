package handlers

import (
	"context"
	"middleman/internal/ddd"
	"middleman/internal/di"
	"middleman/tickets/internal/domain"
)

// ticketHandlers listens to domain events for Tickets and updates the tickets search table accordingly.
type ticketHandlers[T ddd.Event] struct {
	ticketRepo domain.TicketRepository
}

var _ ddd.EventHandler[ddd.Event] = (*ticketHandlers[ddd.Event])(nil)

func NewTicketHandlers(ticketRepo domain.TicketRepository) ddd.EventHandler[ddd.Event] {
	return ticketHandlers[ddd.Event]{
		ticketRepo: ticketRepo,
	}
}

func RegisterTicketHandlers(subscriber ddd.EventSubscriber[ddd.Event], handlers ddd.EventHandler[ddd.Event]) {
	subscriber.Subscribe(handlers,
		domain.TicketCreatedEvent,
		domain.TicketTransferredEvent,
		domain.TicketValidatedEvent,
		domain.TicketUsedEvent,
		domain.TicketCancelledDomainEvent,
		domain.TicketRefundedEvent,
		domain.TicketExpiredEvent,
	)
}

func RegisterTicketHandlersTx(container di.Container) {
	handlers := ddd.EventHandlerFunc[ddd.Event](func(ctx context.Context, event ddd.Event) error {
		ticketHandlers := di.Get(ctx, "ticketHandlers").(ddd.EventHandler[ddd.Event])
		return ticketHandlers.HandleEvent(ctx, event)
	})

	subscriber := container.Get("domainDispatcher").(*ddd.EventDispatcher[ddd.Event])
	RegisterTicketHandlers(subscriber, handlers)
}

func (h ticketHandlers[T]) HandleEvent(ctx context.Context, event T) error {
	switch event.EventName() {

	case domain.TicketCreatedEvent:
		return h.onTicketCreated(ctx, event)

	case domain.TicketTransferredEvent:
		return h.onTicketTransferred(ctx, event)

	case domain.TicketValidatedEvent:
		return h.onTicketValidated(ctx, event)

	case domain.TicketUsedEvent:
		return h.onTicketUsed(ctx, event)

	case domain.TicketCancelledDomainEvent:
		return h.onTicketCancelled(ctx, event)

	case domain.TicketRefundedEvent:
		return h.onTicketRefunded(ctx, event)

	case domain.TicketExpiredEvent:
		return h.onTicketExpired(ctx, event)

	}
	return nil
}

func (h ticketHandlers[T]) onTicketCreated(ctx context.Context, event ddd.Event) error {
	// The TicketCreated event is fired from the aggregate, which already has the complete ticket
	// This handler updates the read model (tickets table) for queries
	// In an event-sourced system, the aggregate is the source of truth
	// The read model is just a projection for queries
	
	// For now, return nil as the ticket should be saved through the aggregate repository
	// The read model update would typically happen here if we had a separate catalog repository
	return nil
}

func (h ticketHandlers[T]) onTicketTransferred(ctx context.Context, event ddd.Event) error {
	// Event sourcing handles the aggregate state
	// This handler would update read models if needed
	return nil
}

func (h ticketHandlers[T]) onTicketValidated(ctx context.Context, event ddd.Event) error {
	// Event sourcing handles the aggregate state
	// This handler would update read models if needed
	return nil
}

func (h ticketHandlers[T]) onTicketUsed(ctx context.Context, event ddd.Event) error {
	// Event sourcing handles the aggregate state
	// This handler would update read models if needed
	return nil
}

func (h ticketHandlers[T]) onTicketCancelled(ctx context.Context, event ddd.Event) error {
	// Event sourcing handles the aggregate state
	// This handler would update read models if needed
	return nil
}

func (h ticketHandlers[T]) onTicketRefunded(ctx context.Context, event ddd.Event) error {
	// Event sourcing handles the aggregate state
	// This handler would update read models if needed
	return nil
}

func (h ticketHandlers[T]) onTicketExpired(ctx context.Context, event ddd.Event) error {
	// Event sourcing handles the aggregate state
	// This handler would update read models if needed
	return nil
}
