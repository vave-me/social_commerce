package ticketspb

import (
	"middleman/internal/registry"
	"middleman/internal/registry/serdes"
)

// Channels
const (
	TicketAggregateChannel = "middleman.tickets.events.Ticket"
	MatchAggregateChannel  = "middleman.tickets.events.Match"
)

// Ticket Event Names
const (
	TicketCreatedEvent     = "ticketsapi.TicketCreated"
	TicketPurchasedEvent   = "ticketsapi.TicketPurchased"
	TicketTransferredEvent = "ticketsapi.TicketTransferred"
	TicketCancelledEvent   = "ticketsapi.TicketCancelled"
	TicketRefundedEvent    = "ticketsapi.TicketRefunded"
	TicketValidatedEvent   = "ticketsapi.TicketValidated"
	TicketResoldEvent      = "ticketsapi.TicketResold"
	TicketReservedEvent    = "ticketsapi.TicketReserved"
	ReservationExpiredEvent = "ticketsapi.ReservationExpired"
)

// Match Event Names
const (
	MatchCreatedEvent      = "ticketsapi.MatchCreated"
	MatchCancelledEvent    = "ticketsapi.MatchCancelled"
	MatchPostponedEvent    = "ticketsapi.MatchPostponed"
	SectorPriceUpdatedEvent = "ticketsapi.SectorPriceUpdated"
)

// Commands & Command Channel
const (
	CommandChannel         = "middleman.tickets.commands"
	ReserveTicketCommand  = "ticketsapi.ReserveTicket"
	ReleaseTicketCommand  = "ticketsapi.ReleaseTicket"
	ReserveTicketsCommand = "ticketsapi.ReserveTickets"
	ReleaseTicketsCommand = "ticketsapi.ReleaseTickets"
)

// Registrations and Serde
func Registrations(reg registry.Registry) error {
	return RegistrationsWithSerde(serdes.NewProtoSerde(reg))
}

func RegistrationsWithSerde(serde registry.Serde) error {
	// Ticket events
	if err := serde.Register(&TicketCreated{}); err != nil {
		return err
	}
	if err := serde.Register(&TicketPurchased{}); err != nil {
		return err
	}
	if err := serde.Register(&TicketTransferred{}); err != nil {
		return err
	}
	if err := serde.Register(&TicketCancelled{}); err != nil {
		return err
	}
	if err := serde.Register(&TicketRefunded{}); err != nil {
		return err
	}
	if err := serde.Register(&TicketValidated{}); err != nil {
		return err
	}
	if err := serde.Register(&TicketResold{}); err != nil {
		return err
	}
	if err := serde.Register(&TicketReserved{}); err != nil {
		return err
	}
	if err := serde.Register(&ReservationExpired{}); err != nil {
		return err
	}
	
	// Match events
	if err := serde.Register(&MatchCreated{}); err != nil {
		return err
	}
	if err := serde.Register(&MatchCancelled{}); err != nil {
		return err
	}
	if err := serde.Register(&MatchPostponed{}); err != nil {
		return err
	}
	if err := serde.Register(&SectorPriceUpdated{}); err != nil {
		return err
	}
	
	// Command registrations
	if err := serde.Register(&ReserveTicket{}); err != nil {
		return err
	}
	if err := serde.Register(&ReleaseTicket{}); err != nil {
		return err
	}
	if err := serde.Register(&ReserveTickets{}); err != nil {
		return err
	}
	if err := serde.Register(&ReleaseTickets{}); err != nil {
		return err
	}
	
	return nil
}

func (*TicketCreated) Key() string     { return TicketCreatedEvent }
func (*TicketPurchased) Key() string   { return TicketPurchasedEvent }
func (*TicketTransferred) Key() string { return TicketTransferredEvent }
func (*TicketCancelled) Key() string   { return TicketCancelledEvent }
func (*TicketRefunded) Key() string    { return TicketRefundedEvent }
func (*TicketValidated) Key() string   { return TicketValidatedEvent }
func (*TicketResold) Key() string      { return TicketResoldEvent }
func (*TicketReserved) Key() string    { return TicketReservedEvent }
func (*ReservationExpired) Key() string { return ReservationExpiredEvent }

func (*MatchCreated) Key() string      { return MatchCreatedEvent }
func (*MatchCancelled) Key() string    { return MatchCancelledEvent }
func (*MatchPostponed) Key() string    { return MatchPostponedEvent }
func (*SectorPriceUpdated) Key() string { return SectorPriceUpdatedEvent }

func (*ReserveTicket) Key() string  { return ReserveTicketCommand }
func (*ReleaseTicket) Key() string  { return ReleaseTicketCommand }
func (*ReserveTickets) Key() string { return ReserveTicketsCommand }
func (*ReleaseTickets) Key() string { return ReleaseTicketsCommand }