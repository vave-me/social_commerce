package domain

import "time"

// Event names
const (
	SeasonTicketCreatedEvent = "tickets.SeasonTicketCreated"
	SeasonTicketRenewedEvent = "tickets.SeasonTicketRenewed"
)

// SeasonTicketCreated event payload
type SeasonTicketCreated struct {
	SeasonTicketID       string
	OwnerID              string
	TeamID               string
	SectorID             string
	RowNumber            string
	SeatNumber           int32
	Season               string
	IncludedCompetitions []string
	Price                int64
	ValidFrom            time.Time
	ValidUntil           time.Time
	CreatedAt            time.Time
}

// Key implements registry.Registerable
func (SeasonTicketCreated) Key() string { return SeasonTicketCreatedEvent }

// SeasonTicketRenewed event payload
type SeasonTicketRenewed struct {
	SeasonTicketID string
	OldSeason      string
	NewSeason      string
	RenewalPrice   int64
	ValidFrom      time.Time
	ValidUntil     time.Time
	RenewedAt      time.Time
}

// Key implements registry.Registerable
func (SeasonTicketRenewed) Key() string { return SeasonTicketRenewedEvent }