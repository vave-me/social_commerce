package domain

import (
	"middleman/internal/ddd"
	"middleman/internal/es"
	"time"

	"github.com/stackus/errors"
)

const SeasonTicketAggregate = "tickets.SeasonTicket"

var (
	ErrInvalidSeason      = errors.Wrap(errors.ErrBadRequest, "invalid season format")
	ErrSeasonTicketExpired = errors.Wrap(errors.ErrBadRequest, "season ticket has expired")
)

// SeasonTicket represents a season ticket aggregate
type SeasonTicket struct {
	es.Aggregate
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
	UpdatedAt            time.Time
}

// Key implements registry.Registerable
func (SeasonTicket) Key() string { return SeasonTicketAggregate }

// NewSeasonTicket creates a new season ticket
func NewSeasonTicket(id string) *SeasonTicket {
	return &SeasonTicket{
		Aggregate: es.NewAggregate(id, SeasonTicketAggregate),
	}
}

// InitSeasonTicket initializes a new season ticket
func (st *SeasonTicket) InitSeasonTicket(
	ownerID, teamID, sectorID, rowNumber string,
	seatNumber int32,
	season string,
	includedCompetitions []string,
	price int64,
) (ddd.Event, error) {
	if season == "" {
		return nil, ErrInvalidSeason
	}

	// Calculate validity period based on season (e.g., "2023-2024")
	validFrom := time.Now()
	validUntil := validFrom.AddDate(1, 0, 0) // Default to 1 year

	st.OwnerID = ownerID
	st.TeamID = teamID
	st.SectorID = sectorID
	st.RowNumber = rowNumber
	st.SeatNumber = seatNumber
	st.Season = season
	st.IncludedCompetitions = includedCompetitions
	st.Price = price
	st.ValidFrom = validFrom
	st.ValidUntil = validUntil
	st.CreatedAt = time.Now()
	st.UpdatedAt = time.Now()

	st.AddEvent(SeasonTicketCreatedEvent, &SeasonTicketCreated{
		SeasonTicketID:       st.ID(),
		OwnerID:              ownerID,
		TeamID:               teamID,
		SectorID:             sectorID,
		RowNumber:            rowNumber,
		SeatNumber:           seatNumber,
		Season:               season,
		IncludedCompetitions: includedCompetitions,
		Price:                price,
		ValidFrom:            validFrom,
		ValidUntil:           validUntil,
		CreatedAt:            st.CreatedAt,
	})

	return ddd.NewEvent(SeasonTicketCreatedEvent, st), nil
}

// Renew renews the season ticket for a new season
func (st *SeasonTicket) Renew(newSeason string, renewalPrice int64) (ddd.Event, error) {
	if st.ValidUntil.Before(time.Now()) {
		return nil, ErrSeasonTicketExpired
	}

	oldSeason := st.Season
	st.Season = newSeason
	st.Price = renewalPrice
	st.ValidFrom = time.Now()
	st.ValidUntil = st.ValidFrom.AddDate(1, 0, 0)
	st.UpdatedAt = time.Now()

	st.AddEvent(SeasonTicketRenewedEvent, &SeasonTicketRenewed{
		SeasonTicketID: st.ID(),
		OldSeason:      oldSeason,
		NewSeason:      newSeason,
		RenewalPrice:   renewalPrice,
		ValidFrom:      st.ValidFrom,
		ValidUntil:     st.ValidUntil,
		RenewedAt:      st.UpdatedAt,
	})

	return ddd.NewEvent(SeasonTicketRenewedEvent, st), nil
}

// ApplyEvent implements es.EventApplier
func (st *SeasonTicket) ApplyEvent(event ddd.Event) error {
	switch e := event.Payload().(type) {
	case *SeasonTicketCreated:
		st.OwnerID = e.OwnerID
		st.TeamID = e.TeamID
		st.SectorID = e.SectorID
		st.RowNumber = e.RowNumber
		st.SeatNumber = e.SeatNumber
		st.Season = e.Season
		st.IncludedCompetitions = e.IncludedCompetitions
		st.Price = e.Price
		st.ValidFrom = e.ValidFrom
		st.ValidUntil = e.ValidUntil
		st.CreatedAt = e.CreatedAt
		st.UpdatedAt = e.CreatedAt

	case *SeasonTicketRenewed:
		st.Season = e.NewSeason
		st.Price = e.RenewalPrice
		st.ValidFrom = e.ValidFrom
		st.ValidUntil = e.ValidUntil
		st.UpdatedAt = e.RenewedAt

	default:
		return errors.ErrInternal.Msgf(
			"%T received the event %s with unexpected payload %T",
			st, event.EventName(), e)
	}
	return nil
}

// ToSnapshot implements es.Snapshotter
func (st SeasonTicket) ToSnapshot() es.Snapshot {
	return SeasonTicketV1{
		OwnerID:              st.OwnerID,
		TeamID:               st.TeamID,
		SectorID:             st.SectorID,
		RowNumber:            st.RowNumber,
		SeatNumber:           st.SeatNumber,
		Season:               st.Season,
		IncludedCompetitions: st.IncludedCompetitions,
		Price:                st.Price,
		ValidFrom:            st.ValidFrom,
		ValidUntil:           st.ValidUntil,
		CreatedAt:            st.CreatedAt,
		UpdatedAt:            st.UpdatedAt,
	}
}

// ApplySnapshot implements es.Snapshotter
func (st *SeasonTicket) ApplySnapshot(snapshot es.Snapshot) error {
	switch v := snapshot.(type) {
	case *SeasonTicketV1:
		st.OwnerID = v.OwnerID
		st.TeamID = v.TeamID
		st.SectorID = v.SectorID
		st.RowNumber = v.RowNumber
		st.SeatNumber = v.SeatNumber
		st.Season = v.Season
		st.IncludedCompetitions = v.IncludedCompetitions
		st.Price = v.Price
		st.ValidFrom = v.ValidFrom
		st.ValidUntil = v.ValidUntil
		st.CreatedAt = v.CreatedAt
		st.UpdatedAt = v.UpdatedAt

	default:
		return errors.ErrInternal.Msgf("%T is not a supported snapshot type", v)
	}
	return nil
}