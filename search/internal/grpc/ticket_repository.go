package grpc

import (
	"context"
	"fmt"
	"time"
	
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"middleman/internal/rpc"
	"middleman/search/internal/application"
	"middleman/search/internal/models"
	"middleman/tickets/ticketspb"
)

// TicketRepository calls the remote tickets service (gRPC) as a fallback.
type TicketRepository struct {
	endpoint string
}

var _ application.TicketRepository = (*TicketRepository)(nil)

// NewTicketRepository instantiates the gRPC-based fallback repo.
func NewTicketRepository(endpoint string) TicketRepository {
	return TicketRepository{
		endpoint: endpoint,
	}
}

// Find retrieves a ticket by ID from the tickets microservice (via gRPC).
func (r TicketRepository) Find(ctx context.Context, ticketID string) (*models.Ticket, error) {
	log.Printf("Find: retrieving ticket with ID=%s via gRPC fallback", ticketID)

	conn, err := r.dial(ctx)
	if err != nil {
		log.Printf("Find: failed to dial gRPC: %v", err)
		return nil, err
	}
	defer conn.Close()

	client := ticketspb.NewTicketsServiceClient(conn)
	resp, err := client.GetTicket(ctx, &ticketspb.GetTicketRequest{TicketId: ticketID})
	if err != nil {
		return nil, fmt.Errorf("GetTicket RPC failed: %w", err)
	}
	return r.ticketToDomain(resp.GetTicket()), nil
}

// SearchWithFilters - placeholder implementation since tickets service might not have all search methods
func (r TicketRepository) SearchWithFilters(ctx context.Context, matchID, homeTeamID, awayTeamID, stadiumID, competitionType, matchStatus, ticketStatus, ownerID string, minPrice, maxPrice int64, matchDateFrom, matchDateTo time.Time, sectorType string, onlyAvailable, onlyResellable bool, searchText string, page, pageSize int64, sortBy, sortOrder string, lat, lng float64, radius int64) ([]*models.Ticket, int64, error) {
	// This would typically call a search method on the tickets service
	// For now, return empty results
	return []*models.Ticket{}, 0, nil
}

// SearchUpcomingMatches - placeholder implementation
func (r TicketRepository) SearchUpcomingMatches(ctx context.Context, teamID, stadiumID, competitionType string, daysAhead int, page, pageSize int64) ([]*models.Ticket, int64, error) {
	// This would typically call a search method on the tickets service
	// For now, return empty results
	return []*models.Ticket{}, 0, nil
}

// SearchWithTerm - placeholder implementation
func (r TicketRepository) SearchWithTerm(ctx context.Context, searchTerm string) ([]*models.Ticket, error) {
	// This would typically call a search method on the tickets service
	// For now, return empty results
	return []*models.Ticket{}, nil
}

// SuggestTickets - placeholder implementation
func (r TicketRepository) SuggestTickets(ctx context.Context, name string) ([]*models.Ticket, error) {
	// This would typically call a suggest method on the tickets service
	// For now, return empty results
	return []*models.Ticket{}, nil
}

// Add adds a ticket to the search index
func (r TicketRepository) Add(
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
) error {
	// This is typically handled by event handlers, not direct RPC
	return nil
}

// Update method
func (r TicketRepository) Update(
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
) error {
	// This would typically call an update method on the tickets service
	return nil
}

// Dedicated update methods
func (r TicketRepository) MarkAsSold(ctx context.Context, ticketID string, buyerID, buyerName string, purchasedAt time.Time) error {
	// This would typically call an update method on the tickets service
	return nil
}

func (r TicketRepository) MarkAsTransferred(ctx context.Context, ticketID string, toUserID, toUserName string) error {
	// This would typically call an update method on the tickets service
	return nil
}

func (r TicketRepository) MarkAsUsed(ctx context.Context, ticketID string, validatedAt time.Time) error {
	// This would typically call an update method on the tickets service
	return nil
}

func (r TicketRepository) MarkAsCancelled(ctx context.Context, ticketID string) error {
	// This would typically call an update method on the tickets service
	return nil
}

func (r TicketRepository) MarkAsRefunded(ctx context.Context, ticketID string) error {
	// This would typically call an update method on the tickets service
	return nil
}

func (r TicketRepository) UpdatePrice(ctx context.Context, ticketID string, newPrice int64) error {
	// This would typically call an update method on the tickets service
	return nil
}

func (r TicketRepository) UpdateThumbnail(ctx context.Context, ticketID, thumbnail string) error {
	// This would typically call an update method on the tickets service
	return nil
}

func (r TicketRepository) Remove(ctx context.Context, ticketID string) error {
	// This would typically call a remove method on the tickets service
	return nil
}

// dial establishes a gRPC connection
func (r TicketRepository) dial(ctx context.Context) (*grpc.ClientConn, error) {
	return rpc.Dial(ctx, r.endpoint)
}

// ticketToDomain converts a protobuf ticket to domain model
func (r TicketRepository) ticketToDomain(pb *ticketspb.Ticket) *models.Ticket {
	if pb == nil {
		return nil
	}
	
	// Note: The Ticket protobuf only contains basic ticket info
	// Match-related information would need to be fetched separately
	ticket := &models.Ticket{
		ID:              pb.GetId(),
		MatchID:         pb.GetMatchId(),
		HomeTeamID:      "", // not in Ticket protobuf
		HomeTeamName:    "", // not in Ticket protobuf
		AwayTeamID:      "", // not in Ticket protobuf
		AwayTeamName:    "", // not in Ticket protobuf
		StadiumID:       "", // not in Ticket protobuf
		StadiumName:     "", // not in Ticket protobuf
		StadiumCity:     "", // not in Ticket protobuf
		SectorID:        pb.GetSectorId(),
		SectorName:      "", // not in Ticket protobuf
		SectorType:      "", // not in Ticket protobuf
		RowNumber:       pb.GetRowNumber(),
		SeatNumber:      pb.GetSeatNumber(),
		MatchDate:       time.Time{}, // not in Ticket protobuf
		MatchStatus:     "", // not in Ticket protobuf
		TicketStatus:    pb.GetStatus().String(),
		CompetitionType: "", // not in Ticket protobuf
		CompetitionName: "", // not in Ticket protobuf
		Round:           0, // not in Ticket protobuf
		Season:          "", // not in Ticket protobuf
		Price:           pb.GetResalePrice(), // or original_price/paid_price
		OriginalPrice:   pb.GetOriginalPrice(),
		OwnerID:         pb.GetOwnerId(),
		OwnerName:       pb.GetOwnerName(),
		IsTransferable:  pb.GetIsTransferable(),
		IsResellable:    false, // not in Ticket protobuf
		QRCode:          "", // not in Ticket protobuf
		Barcode:         "", // not in Ticket protobuf
		SecurityCode:    "", // not in Ticket protobuf
		Tags:            []string{}, // not in Ticket protobuf
		Thumbnail:       "", // not in Ticket protobuf
		Lat:             0.0, // not in Ticket protobuf
		Lng:             0.0, // not in Ticket protobuf
		EntityType:      models.TicketType,
		Metrics:         nil, // not in Ticket protobuf
		CreatedAt:       time.Time{}, // Default to zero time if nil
		UpdatedAt:       time.Time{}, // not in Ticket protobuf
		ValidatedAt:     nil, // not in Ticket protobuf
		PurchasedAt:     nil, // not in Ticket protobuf
		ExpiresAt:       nil, // not in Ticket protobuf
	}
	
	// Safely handle timestamp conversion
	if createdAt := pb.GetCreatedAt(); createdAt != nil {
		ticket.CreatedAt = createdAt.AsTime()
	}
	
	return ticket
}

// SearchTicketsByTeam - placeholder implementation
func (r TicketRepository) SearchTicketsByTeam(ctx context.Context, teamID string, homeMatchesOnly, awayMatchesOnly bool, page, pageSize int64) ([]*models.Ticket, error) {
	// This would typically call a search method on the tickets service
	// For now, return empty results
	return []*models.Ticket{}, nil
}