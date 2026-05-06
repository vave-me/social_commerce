package application

import (
	"context"
	"middleman/search/internal/models"
	"time"
)

type TicketRepository interface {
	Find(ctx context.Context, ticketID string) (*models.Ticket, error)
	SearchWithFilters(
		ctx context.Context,
		matchID string,
		homeTeamID string,
		awayTeamID string,
		stadiumID string,
		competitionType string,
		matchStatus string,
		ticketStatus string,
		ownerID string,
		minPrice int64,
		maxPrice int64,
		matchDateFrom time.Time,
		matchDateTo time.Time,
		sectorType string,
		onlyAvailable bool,
		onlyResellable bool,
		searchText string,
		page int64,
		pageSize int64,
		sortBy string,
		sortOrder string,
		lat float64,
		lng float64,
		radius int64,
	) ([]*models.Ticket, int64, error)
	SearchUpcomingMatches(ctx context.Context, teamID, stadiumID, competitionType string, daysAhead int, page, pageSize int64) ([]*models.Ticket, int64, error)
	SearchWithTerm(ctx context.Context, name string) ([]*models.Ticket, error)
	SuggestTickets(ctx context.Context, name string) ([]*models.Ticket, error)
	SearchTicketsByTeam(ctx context.Context, teamID string, homeMatchesOnly, awayMatchesOnly bool, page, pageSize int64) ([]*models.Ticket, error)
}

type TicketCacheRepository interface {
	TicketRepository
	Add(
		ctx context.Context,
		ticketID, matchID, homeTeamID, homeTeamName string,
		awayTeamID, awayTeamName, stadiumID, stadiumName string,
		stadiumCity, sectorID, sectorName, sectorType string,
		rowNumber string, seatNumber int32,
		matchDate time.Time, matchStatus, ticketStatus string,
		competitionType, competitionName string,
		round int32, season string,
		price, originalPrice int64,
		ownerID, ownerName string,
		isTransferable, isResellable bool,
		qrCode, barcode, securityCode string,
		tags []string, thumbnail string,
		lat, lng float64,
		entityType models.EntityType,
	) error
	Remove(ctx context.Context, ticketID string) error
	Update(
		ctx context.Context,
		ticketID, matchID, homeTeamID, homeTeamName string,
		awayTeamID, awayTeamName, stadiumID, stadiumName string,
		stadiumCity, sectorID, sectorName, sectorType string,
		rowNumber string, seatNumber int32,
		matchDate time.Time, matchStatus, ticketStatus string,
		competitionType, competitionName string,
		round int32, season string,
		price int64,
		ownerID, ownerName string,
		isTransferable, isResellable bool,
		tags []string, thumbnail string,
	) error
	
	// Dedicated methods for each event type to avoid bottlenecks
	MarkAsSold(ctx context.Context, ticketID string, buyerID, buyerName string, purchasedAt time.Time) error
	MarkAsTransferred(ctx context.Context, ticketID string, toUserID, toUserName string) error
	MarkAsUsed(ctx context.Context, ticketID string, validatedAt time.Time) error
	MarkAsCancelled(ctx context.Context, ticketID string) error
	MarkAsRefunded(ctx context.Context, ticketID string) error
	UpdatePrice(ctx context.Context, ticketID string, newPrice int64) error
	UpdateThumbnail(ctx context.Context, ticketID string, thumbnail string) error
}