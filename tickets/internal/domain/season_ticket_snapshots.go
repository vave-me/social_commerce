package domain

import "time"

// SeasonTicketV1 snapshot
type SeasonTicketV1 struct {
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

// SnapshotName implements es.Snapshot
func (SeasonTicketV1) SnapshotName() string { return "tickets.SeasonTicketV1" }