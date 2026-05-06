// File: search/internal/redis/ticket_cache_repository.go
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/RediSearch/redisearch-go/redisearch"
	"github.com/stackus/errors"

	"middleman/internal/di"
	"middleman/search/internal/application"
	"middleman/search/internal/constants"
	"middleman/search/internal/models"
	"middleman/search/internal/utils"
)

type TicketCacheRepository struct {
	tableName      string
	fallback       application.TicketRepository
	circuitBreaker *utils.CircuitBreaker
}

var _ application.TicketCacheRepository = (*TicketCacheRepository)(nil)

func NewTicketCacheRepository(fallback application.TicketRepository) *TicketCacheRepository {
	return &TicketCacheRepository{
		fallback:       fallback,
		circuitBreaker: utils.NewCircuitBreaker(5, 30*time.Second), // Open after 5 failures, reset after 30s
	}
}

// getPanicHandler creates a panic handler for safe goroutine execution
func (r *TicketCacheRepository) getPanicHandler() *utils.PanicHandler {
	return utils.NewPanicHandler(func(ctx context.Context, format string, args ...interface{}) {
		log.Printf(format, args...)
	})
}

func (r *TicketCacheRepository) createIndex(ctx context.Context) error {
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	log.Printf("[createIndex] Verifying unified index exists and is ready")

	// Check if the unified index exists and get its info
	info, err := client.Info()
	if err != nil {
		log.Printf("[createIndex] Index verification failed: %v", err)
		return fmt.Errorf("unified index not available: %w", err)
	}

	log.Printf("[createIndex] Unified index verified successfully")
	log.Printf("[createIndex] Index contains %v documents", info.DocCount)

	return nil
}

func (r *TicketCacheRepository) Add(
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
	log.Printf("[Add] Adding ticket %s to search index with status: %s", ticketID, ticketStatus)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		log.Printf("[Add] Error marshaling tags for %s: %v", ticketID, err)
		tagsJSON = []byte("[]")
	}

	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	// Set all the fields
	doc.Set("id", ticketID).
		Set("entity_type", entityType.String()).
		Set("match_id", matchID).
		Set("home_team_id", homeTeamID).
		Set("home_team_name", homeTeamName).
		Set("away_team_id", awayTeamID).
		Set("away_team_name", awayTeamName).
		Set("stadium_id", stadiumID).
		Set("stadium_name", stadiumName).
		Set("stadium_city", stadiumCity).
		Set("sector_id", sectorID).
		Set("sector_name", sectorName).
		Set("sector_type", sectorType).
		Set("row_number", rowNumber).
		Set("seat_number", seatNumber).
		Set("match_date", matchDate.Unix()).
		Set("match_status", matchStatus).
		Set("ticket_status", ticketStatus).
		Set("competition_type", competitionType).
		Set("competition_name", competitionName).
		Set("round", round).
		Set("season", season).
		Set("price", price).
		Set("original_price", originalPrice).
		Set("owner_id", ownerID).
		Set("owner_name", ownerName).
		Set("is_transferable", boolToString(isTransferable)).
		Set("is_resellable", boolToString(isResellable)).
		Set("tags", string(tagsJSON)).
		Set("tags_searchable", strings.Join(tags, " ")).
		Set("thumbnail", thumbnail).
		Set("geo", fmt.Sprintf("%f,%f", lng, lat)).
		Set("created_at", time.Now().Unix()).
		Set("updated_at", time.Now().Unix())

	// QR code, barcode, security code are internal and not indexed


	// Add the document with REPLACE option to update if exists
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true}, doc); err != nil {
		log.Printf("[Add] Error adding ticket %s to search index: %v", ticketID, err)
		return fmt.Errorf("failed to add ticket to search index: %w", err)
	}

	log.Printf("[Add] Successfully added ticket %s to search index", ticketID)
	return nil
}

func (r *TicketCacheRepository) Find(ctx context.Context, ticketID string) (*models.Ticket, error) {
	log.Printf("[Find] Looking up ticket %s in search index", ticketID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Escape ticket ID for TAG field
	escapedTicketID := redisearch.EscapeTextFileString(ticketID)
	q := redisearch.NewQuery(fmt.Sprintf("@entity_type:{%s} @id:{%s}", models.TicketType.String(), escapedTicketID)).
		SetReturnFields(r.getReturnFields()...).
		Limit(0, 1)

	docs, total, err := client.Search(q)
	if err != nil {
		log.Printf("[Find] Error searching for ticket %s: %v", ticketID, err)
		return nil, fmt.Errorf("failed to search for ticket: %w", err)
	}

	if total == 0 {
		log.Printf("[Find] Ticket %s not found in search index", ticketID)
		return nil, errors.Wrap(errors.ErrNotFound, "ticket not found")
	}

	ticket, err := r.documentToTicket(docs[0])
	if err != nil {
		log.Printf("[Find] Error converting document to ticket for %s: %v", ticketID, err)
		return nil, err
	}

	log.Printf("[Find] Successfully retrieved ticket %s", ticketID)
	return ticket, nil
}

func (r *TicketCacheRepository) SearchWithFilters(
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
) ([]*models.Ticket, int64, error) {
	log.Printf("[SearchWithFilters] Searching tickets with filters")

	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Use QueryBuilder pattern for consistent query construction
	qb := NewQueryBuilder(models.TicketType)

	// Add filters
	if matchID != "" {
		qb.WithTag("match_id", matchID)
	}
	if homeTeamID != "" {
		qb.WithTag("home_team_id", homeTeamID)
	}
	if awayTeamID != "" {
		qb.WithTag("away_team_id", awayTeamID)
	}
	if stadiumID != "" {
		qb.WithTag("stadium_id", stadiumID)
	}
	if competitionType != "" {
		qb.WithTag("competition_type", competitionType)
	}
	if matchStatus != "" {
		qb.WithTag("match_status", matchStatus)
	}
	if ticketStatus != "" {
		qb.WithTag("ticket_status", ticketStatus)
	}
	if sectorType != "" {
		qb.WithTag("sector_type", sectorType)
	}
	if ownerID != "" {
		qb.WithTag("owner_id", ownerID)
	}

	// Price range
	if minPrice > 0 || maxPrice > 0 {
		qb.WithPriceRange(minPrice, maxPrice)
	}

	// Date range
	if !matchDateFrom.IsZero() || !matchDateTo.IsZero() {
		fromUnix := int64(0)
		toUnix := time.Now().AddDate(10, 0, 0).Unix() // 10 years in future as max
		
		if !matchDateFrom.IsZero() {
			fromUnix = matchDateFrom.Unix()
		}
		if !matchDateTo.IsZero() {
			toUnix = matchDateTo.Unix()
		}
		
		qb.WithNumberRange("match_date", fromUnix, toUnix)
	}

	// Boolean filters
	if onlyAvailable {
		qb.WithTag("ticket_status", "AVAILABLE")
	}
	if onlyResellable {
		qb.WithTag("is_resellable", "true")
	}

	// Search text
	if searchText != "" {
		qb.WithSearchText(searchText, "home_team_name", "away_team_name", "stadium_name", "competition_name")
	}

	// Geo filter
	if lat != 0 && lng != 0 && radius > 0 {
		qb.WithGeoFilter(lat, lng, radius)
	}

	// Sort
	if sortBy != "" {
		qb.WithSort(sortBy, sortOrder == "desc")
	}

	// Pagination
	qb.WithPagination(int(page), int(pageSize))

	queryStr, query := qb.Build()
	log.Printf("[SearchWithFilters] Executing query: %s", queryStr)

	// Execute search with retry
	var docs []redisearch.Document
	var total int
	err := r.circuitBreaker.Call(ctx, func() error {
		var searchErr error
		docs, total, searchErr = client.Search(query)
		return searchErr
	})

	if err != nil {
		log.Printf("[SearchWithFilters] Circuit breaker error: %v", err)
		if r.fallback != nil {
			return r.fallback.SearchWithFilters(ctx, matchID, homeTeamID, awayTeamID, stadiumID, 
				competitionType, matchStatus, ticketStatus, ownerID, minPrice, maxPrice,
				matchDateFrom, matchDateTo, sectorType, onlyAvailable, onlyResellable,
				searchText, page, pageSize, sortBy, sortOrder, lat, lng, radius)
		}
		return nil, 0, fmt.Errorf("search failed: %w", err)
	}

	// Convert documents to tickets
	tickets := make([]*models.Ticket, 0, len(docs))
	for _, doc := range docs {
		ticket, err := r.documentToTicket(doc)
		if err != nil {
			log.Printf("[SearchWithFilters] Error converting document %s: %v", doc.Id, err)
			continue
		}
		tickets = append(tickets, ticket)
	}

	log.Printf("[SearchWithFilters] Found %d tickets out of %d total", len(tickets), total)
	return tickets, int64(total), nil
}

func (r *TicketCacheRepository) SearchUpcomingMatches(ctx context.Context, teamID, stadiumID, competitionType string, daysAhead int, page, pageSize int64) ([]*models.Ticket, int64, error) {
	log.Printf("[SearchUpcomingMatches] Searching for upcoming matches")
	
	// Call SearchWithFilters with the appropriate parameters
	return r.SearchWithFilters(
		ctx,
		"",                             // matchID
		teamID,                         // homeTeamID (simplified - would need OR logic for away matches)
		"",                             // awayTeamID
		stadiumID,                      // stadiumID
		competitionType,                // competitionType
		"SCHEDULED",                    // matchStatus
		"AVAILABLE",                    // ticketStatus
		"",                             // ownerID
		0,                              // minPrice
		0,                              // maxPrice
		time.Now(),                     // matchDateFrom
		time.Now().AddDate(0, 0, daysAhead), // matchDateTo
		"",                             // sectorType
		true,                           // onlyAvailable
		false,                          // onlyResellable
		"",                             // searchText
		page,                           // page
		pageSize,                       // pageSize
		"match_date",                   // sortBy
		"asc",                          // sortOrder
		0,                              // lat
		0,                              // lng
		0,                              // radius
	)
}

func (r *TicketCacheRepository) SearchWithTerm(ctx context.Context, name string) ([]*models.Ticket, error) {
	log.Printf("[SearchWithTerm] Searching tickets with term: %s", name)

	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Build query with search term
	qb := NewQueryBuilder(models.TicketType)
	qb.WithSearchText(name, "home_team_name", "away_team_name", "stadium_name", "competition_name")
	qb.WithPagination(0, 100) // Default limit

	queryStr, query := qb.Build()
	log.Printf("[SearchWithTerm] Executing query: %s", queryStr)

	docs, _, err := client.Search(query)
	if err != nil {
		log.Printf("[SearchWithTerm] Error searching: %v", err)
		return nil, fmt.Errorf("failed to search tickets: %w", err)
	}

	// Convert documents to tickets
	tickets := make([]*models.Ticket, 0, len(docs))
	for _, doc := range docs {
		ticket, err := r.documentToTicket(doc)
		if err != nil {
			log.Printf("[SearchWithTerm] Error converting document %s: %v", doc.Id, err)
			continue
		}
		tickets = append(tickets, ticket)
	}

	log.Printf("[SearchWithTerm] Found %d tickets", len(tickets))
	return tickets, nil
}

func (r *TicketCacheRepository) SuggestTickets(ctx context.Context, name string) ([]*models.Ticket, error) {
	log.Printf("[SuggestTickets] Suggesting tickets for: %s", name)

	// For suggestions, we can use fuzzy search with lower threshold
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)

	// Build query with fuzzy search
	qb := NewQueryBuilder(models.TicketType)
	// Add fuzzy search by prefixing with %
	fuzzyTerm := fmt.Sprintf("%%%s%%", name)
	qb.WithSearchText(fuzzyTerm, "home_team_name", "away_team_name", "stadium_name", "competition_name")
	qb.WithPagination(0, 10) // Limit suggestions

	queryStr, query := qb.Build()
	log.Printf("[SuggestTickets] Executing query: %s", queryStr)

	docs, _, err := client.Search(query)
	if err != nil {
		log.Printf("[SuggestTickets] Error searching: %v", err)
		return nil, fmt.Errorf("failed to suggest tickets: %w", err)
	}

	// Convert documents to tickets
	tickets := make([]*models.Ticket, 0, len(docs))
	for _, doc := range docs {
		ticket, err := r.documentToTicket(doc)
		if err != nil {
			log.Printf("[SuggestTickets] Error converting document %s: %v", doc.Id, err)
			continue
		}
		tickets = append(tickets, ticket)
	}

	log.Printf("[SuggestTickets] Found %d suggestions", len(tickets))
	return tickets, nil
}

func (r *TicketCacheRepository) Remove(ctx context.Context, ticketID string) error {
	log.Printf("[Remove] Removing ticket %s from search index", ticketID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("ticket:%s", ticketID)
	deleted := client.DeleteDocument(docID)
	
	log.Printf("[Remove] Ticket %s removal result: %v", ticketID, deleted)
	return nil
}

func (r *TicketCacheRepository) Update(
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
	log.Printf("[Update] Updating ticket %s in search index", ticketID)
	
	// Get existing ticket to preserve some fields
	existing, err := r.Find(ctx, ticketID)
	if err != nil {
		log.Printf("[Update] Error finding existing ticket %s: %v", ticketID, err)
		return err
	}
	
	// Call Add with all parameters, preserving originalPrice and location
	return r.Add(
		ctx,
		ticketID, matchID, homeTeamID, homeTeamName,
		awayTeamID, awayTeamName, stadiumID, stadiumName,
		stadiumCity, sectorID, sectorName, sectorType,
		rowNumber, seatNumber,
		matchDate, matchStatus, ticketStatus,
		competitionType, competitionName,
		round, season,
		price, existing.OriginalPrice,
		ownerID, ownerName,
		isTransferable, isResellable,
		existing.QRCode, existing.Barcode, existing.SecurityCode,
		tags, thumbnail,
		existing.Lat, existing.Lng,
		models.TicketType,
	)
}

func (r *TicketCacheRepository) MarkAsSold(ctx context.Context, ticketID string, buyerID, buyerName string, purchasedAt time.Time) error {
	log.Printf("[MarkAsSold] Marking ticket %s as sold to %s", ticketID, buyerID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	// Update only the relevant fields
	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("ticket_status", "SOLD").
		Set("owner_id", buyerID).
		Set("owner_name", buyerName).
		Set("purchased_at", purchasedAt.Unix()).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[MarkAsSold] Error updating ticket %s: %v", ticketID, err)
		return fmt.Errorf("failed to mark ticket as sold: %w", err)
	}
	
	log.Printf("[MarkAsSold] Successfully marked ticket %s as sold", ticketID)
	return nil
}

func (r *TicketCacheRepository) MarkAsTransferred(ctx context.Context, ticketID string, toUserID, toUserName string) error {
	log.Printf("[MarkAsTransferred] Transferring ticket %s to %s", ticketID, toUserID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("owner_id", toUserID).
		Set("owner_name", toUserName).
		Set("ticket_status", "TRANSFERRED").
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[MarkAsTransferred] Error updating ticket %s: %v", ticketID, err)
		return fmt.Errorf("failed to mark ticket as transferred: %w", err)
	}
	
	log.Printf("[MarkAsTransferred] Successfully transferred ticket %s", ticketID)
	return nil
}

func (r *TicketCacheRepository) MarkAsUsed(ctx context.Context, ticketID string, validatedAt time.Time) error {
	log.Printf("[MarkAsUsed] Marking ticket %s as used", ticketID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("ticket_status", "USED").
		Set("validated_at", validatedAt.Unix()).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[MarkAsUsed] Error updating ticket %s: %v", ticketID, err)
		return fmt.Errorf("failed to mark ticket as used: %w", err)
	}
	
	log.Printf("[MarkAsUsed] Successfully marked ticket %s as used", ticketID)
	return nil
}

func (r *TicketCacheRepository) MarkAsCancelled(ctx context.Context, ticketID string) error {
	log.Printf("[MarkAsCancelled] Marking ticket %s as cancelled", ticketID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("ticket_status", "CANCELLED").
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[MarkAsCancelled] Error updating ticket %s: %v", ticketID, err)
		return fmt.Errorf("failed to mark ticket as cancelled: %w", err)
	}
	
	log.Printf("[MarkAsCancelled] Successfully marked ticket %s as cancelled", ticketID)
	return nil
}

func (r *TicketCacheRepository) MarkAsRefunded(ctx context.Context, ticketID string) error {
	log.Printf("[MarkAsRefunded] Marking ticket %s as refunded", ticketID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("ticket_status", "REFUNDED").
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[MarkAsRefunded] Error updating ticket %s: %v", ticketID, err)
		return fmt.Errorf("failed to mark ticket as refunded: %w", err)
	}
	
	log.Printf("[MarkAsRefunded] Successfully marked ticket %s as refunded", ticketID)
	return nil
}

func (r *TicketCacheRepository) UpdatePrice(ctx context.Context, ticketID string, newPrice int64) error {
	log.Printf("[UpdatePrice] Updating price for ticket %s to %d", ticketID, newPrice)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("price", newPrice).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[UpdatePrice] Error updating ticket %s: %v", ticketID, err)
		return fmt.Errorf("failed to update ticket price: %w", err)
	}
	
	log.Printf("[UpdatePrice] Successfully updated price for ticket %s", ticketID)
	return nil
}

func (r *TicketCacheRepository) UpdateThumbnail(ctx context.Context, ticketID string, thumbnail string) error {
	log.Printf("[UpdateThumbnail] Updating thumbnail for ticket %s", ticketID)
	
	client := di.Get(ctx, constants.RedisearchClientKey).(redisearch.Client)
	
	docID := fmt.Sprintf("ticket:%s", ticketID)
	doc := redisearch.NewDocument(docID, 1.0)
	
	doc.Set("thumbnail", thumbnail).
		Set("updated_at", time.Now().Unix())
	
	if err := client.IndexOptions(redisearch.IndexingOptions{Replace: true, Partial: true}, doc); err != nil {
		log.Printf("[UpdateThumbnail] Error updating ticket %s: %v", ticketID, err)
		return fmt.Errorf("failed to update ticket thumbnail: %w", err)
	}
	
	log.Printf("[UpdateThumbnail] Successfully updated thumbnail for ticket %s", ticketID)
	return nil
}

// Helper functions

func (r *TicketCacheRepository) getReturnFields() []string {
	return []string{
		"id", "entity_type", "match_id", "home_team_id", "home_team_name",
		"away_team_id", "away_team_name", "stadium_id", "stadium_name", "stadium_city",
		"sector_id", "sector_name", "sector_type", "row_number", "seat_number",
		"match_date", "match_status", "ticket_status", "competition_type", "competition_name",
		"round", "season", "price", "original_price", "owner_id", "owner_name",
		"is_transferable", "is_resellable", "tags", "thumbnail", "geo",
		"created_at", "updated_at", "validated_at", "purchased_at", "expires_at", "metrics",
	}
}

func (r *TicketCacheRepository) documentToTicket(doc redisearch.Document) (*models.Ticket, error) {
	ticket := &models.Ticket{}

	// Basic fields
	if v, ok := doc.Properties["id"].(string); ok {
		ticket.ID = v
	}
	if v, ok := doc.Properties["entity_type"].(string); ok {
		ticket.EntityType = models.ToEntityType(v)
	}
	if v, ok := doc.Properties["match_id"].(string); ok {
		ticket.MatchID = v
	}
	if v, ok := doc.Properties["home_team_id"].(string); ok {
		ticket.HomeTeamID = v
	}
	if v, ok := doc.Properties["home_team_name"].(string); ok {
		ticket.HomeTeamName = v
	}
	if v, ok := doc.Properties["away_team_id"].(string); ok {
		ticket.AwayTeamID = v
	}
	if v, ok := doc.Properties["away_team_name"].(string); ok {
		ticket.AwayTeamName = v
	}
	if v, ok := doc.Properties["stadium_id"].(string); ok {
		ticket.StadiumID = v
	}
	if v, ok := doc.Properties["stadium_name"].(string); ok {
		ticket.StadiumName = v
	}
	if v, ok := doc.Properties["stadium_city"].(string); ok {
		ticket.StadiumCity = v
	}
	if v, ok := doc.Properties["sector_id"].(string); ok {
		ticket.SectorID = v
	}
	if v, ok := doc.Properties["sector_name"].(string); ok {
		ticket.SectorName = v
	}
	if v, ok := doc.Properties["sector_type"].(string); ok {
		ticket.SectorType = v
	}
	if v, ok := doc.Properties["row_number"].(string); ok {
		ticket.RowNumber = v
	}
	if v, ok := doc.Properties["seat_number"].(string); ok {
		if seatNum, err := strconv.Atoi(v); err == nil {
			ticket.SeatNumber = int32(seatNum)
		}
	}

	// Date fields
	if v, ok := doc.Properties["match_date"].(string); ok {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			ticket.MatchDate = time.Unix(timestamp, 0)
		}
	}

	// Status fields
	if v, ok := doc.Properties["match_status"].(string); ok {
		ticket.MatchStatus = v
	}
	if v, ok := doc.Properties["ticket_status"].(string); ok {
		ticket.TicketStatus = v
	}

	// Competition fields
	if v, ok := doc.Properties["competition_type"].(string); ok {
		ticket.CompetitionType = v
	}
	if v, ok := doc.Properties["competition_name"].(string); ok {
		ticket.CompetitionName = v
	}
	if v, ok := doc.Properties["round"].(string); ok {
		if round, err := strconv.Atoi(v); err == nil {
			ticket.Round = int32(round)
		}
	}
	if v, ok := doc.Properties["season"].(string); ok {
		ticket.Season = v
	}

	// Price fields
	if v, ok := doc.Properties["price"].(string); ok {
		if price, err := strconv.ParseInt(v, 10, 64); err == nil {
			ticket.Price = price
		}
	}
	if v, ok := doc.Properties["original_price"].(string); ok {
		if price, err := strconv.ParseInt(v, 10, 64); err == nil {
			ticket.OriginalPrice = price
		}
	}

	// Owner fields
	if v, ok := doc.Properties["owner_id"].(string); ok {
		ticket.OwnerID = v
	}
	if v, ok := doc.Properties["owner_name"].(string); ok {
		ticket.OwnerName = v
	}

	// Boolean fields
	if v, ok := doc.Properties["is_transferable"].(string); ok {
		ticket.IsTransferable = v == "true"
	}
	if v, ok := doc.Properties["is_resellable"].(string); ok {
		ticket.IsResellable = v == "true"
	}

	// Tags
	if v, ok := doc.Properties["tags"].(string); ok && v != "" {
		if err := json.Unmarshal([]byte(v), &ticket.Tags); err != nil {
			log.Printf("[documentToTicket] Error unmarshaling tags: %v", err)
		}
	}

	// Thumbnail
	if v, ok := doc.Properties["thumbnail"].(string); ok {
		ticket.Thumbnail = v
	}

	// Geo location
	if v, ok := doc.Properties["geo"].(string); ok {
		parts := strings.Split(v, ",")
		if len(parts) == 2 {
			if lng, err := strconv.ParseFloat(parts[0], 64); err == nil {
				ticket.Lng = lng
			}
			if lat, err := strconv.ParseFloat(parts[1], 64); err == nil {
				ticket.Lat = lat
			}
		}
	}

	// Timestamps
	if v, ok := doc.Properties["created_at"].(string); ok {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			ticket.CreatedAt = time.Unix(timestamp, 0)
		}
	}
	if v, ok := doc.Properties["updated_at"].(string); ok {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			ticket.UpdatedAt = time.Unix(timestamp, 0)
		}
	}

	// Optional timestamps
	if v, ok := doc.Properties["validated_at"].(string); ok && v != "" {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			t := time.Unix(timestamp, 0)
			ticket.ValidatedAt = &t
		}
	}
	if v, ok := doc.Properties["purchased_at"].(string); ok && v != "" {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			t := time.Unix(timestamp, 0)
			ticket.PurchasedAt = &t
		}
	}
	if v, ok := doc.Properties["expires_at"].(string); ok && v != "" {
		if timestamp, err := strconv.ParseInt(v, 10, 64); err == nil {
			t := time.Unix(timestamp, 0)
			ticket.ExpiresAt = &t
		}
	}

	// Metrics
	if v, ok := doc.Properties["metrics"].(string); ok && v != "" {
		var metrics models.ItemMetric
		if err := json.Unmarshal([]byte(v), &metrics); err == nil {
			ticket.Metrics = &metrics
		}
	}

	return ticket, nil
}

func (r *TicketCacheRepository) SearchTicketsByTeam(ctx context.Context, teamID string, homeMatchesOnly, awayMatchesOnly bool, page, pageSize int64) ([]*models.Ticket, error) {
	// Use SearchWithFilters with appropriate team filters
	homeTeamID := ""
	awayTeamID := ""
	
	if homeMatchesOnly {
		homeTeamID = teamID
	} else if awayMatchesOnly {
		awayTeamID = teamID
	} else {
		// For both home and away, we need OR logic which requires a custom query
		// For now, fallback to searching home matches
		homeTeamID = teamID
	}
	
	tickets, _, err := r.SearchWithFilters(
		ctx,
		"",         // matchID
		homeTeamID,
		awayTeamID,
		"",         // stadiumID
		"",         // competitionType
		"",         // matchStatus
		"",         // ticketStatus
		"",         // ownerID
		0,          // minPrice
		0,          // maxPrice
		time.Time{}, // matchDateFrom
		time.Time{}, // matchDateTo
		"",         // sectorType
		false,      // onlyAvailable
		false,      // onlyResellable
		"",         // searchText
		page,
		pageSize,
		"match_date", // sortBy
		"asc",        // sortOrder
		0,          // lat
		0,          // lng
		0,          // radius
	)
	
	return tickets, err
}

func boolToString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}