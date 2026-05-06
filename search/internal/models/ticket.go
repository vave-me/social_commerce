package models

import (
	"time"
)

// Ticket represents a ticket entity in the search index
type Ticket struct {
	ID               string
	MatchID          string
	HomeTeamID       string
	HomeTeamName     string
	AwayTeamID       string
	AwayTeamName     string
	StadiumID        string
	StadiumName      string
	StadiumCity      string
	SectorID         string
	SectorName       string
	SectorType       string // VIP, PREMIUM, STANDARD, FAMILY, AWAY, HOME
	RowNumber        string
	SeatNumber       int32
	MatchDate        time.Time
	MatchStatus      string // SCHEDULED, ON_SALE, SOLD_OUT, IN_PROGRESS, COMPLETED, CANCELLED, POSTPONED
	TicketStatus     string // AVAILABLE, RESERVED, SOLD, TRANSFERRED, USED, CANCELLED, REFUNDED
	CompetitionType  string // LEAGUE, CUP, FRIENDLY, CHAMPIONS_LEAGUE, etc.
	CompetitionName  string
	Round            int32
	Season           string
	Price            int64
	OriginalPrice    int64
	OwnerID          string
	OwnerName        string
	IsTransferable   bool
	IsResellable     bool
	QRCode           string
	Barcode          string
	SecurityCode     string
	Tags             []string
	Thumbnail        string
	Lat              float64 // Stadium location
	Lng              float64 // Stadium location
	EntityType       EntityType
	Metrics          *ItemMetric
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ValidatedAt      *time.Time
	PurchasedAt      *time.Time
	ExpiresAt        *time.Time
}