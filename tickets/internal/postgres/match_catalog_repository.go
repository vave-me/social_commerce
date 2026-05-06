package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"middleman/internal/postgres"
	"middleman/tickets/internal/domain"

	"github.com/stackus/errors"
)

type MatchCatalogRepository struct {
	matchesTable string
	sectorsTable string
	rowsTable    string
	seatsTable   string
	db           postgres.DB
}

var _ domain.MatchCatalogRepository = (*MatchCatalogRepository)(nil)

func NewMatchCatalogRepository(matchesTable, sectorsTable, rowsTable, seatsTable string, db postgres.DB) MatchCatalogRepository {
	return MatchCatalogRepository{
		matchesTable: matchesTable,
		sectorsTable: sectorsTable,
		rowsTable:    rowsTable,
		seatsTable:   seatsTable,
		db:           db,
	}
}

// GetMatchCatalog retrieves matches for display
func (r MatchCatalogRepository) GetMatchCatalog(ctx context.Context, filters domain.MatchCatalogFilters) (*domain.MatchCatalog, error) {
	whereClauses := []string{"m.deleted_at IS NULL"}
	args := make([]interface{}, 0)
	argIndex := 1

	// Helper to add a clause
	addClause := func(clause string, arg interface{}) {
		whereClauses = append(whereClauses, fmt.Sprintf(clause, argIndex))
		args = append(args, arg)
		argIndex++
	}

	// Add filters
	if filters.TeamID != "" {
		addClause("(m.home_team_id = $%d OR m.away_team_id = $%d)", filters.TeamID)
		args = append(args, filters.TeamID) // Add second argument for away team
		argIndex++
	}

	if filters.CompetitionID != "" {
		addClause("m.competition_id = $%d", filters.CompetitionID)
	}

	if filters.Month > 0 && filters.Year > 0 {
		addClause("EXTRACT(MONTH FROM m.match_date) = $%d", filters.Month)
		addClause("EXTRACT(YEAR FROM m.match_date) = $%d", filters.Year)
	}

	if !filters.ShowSoldOut {
		whereClauses = append(whereClauses, "m.available_tickets > 0")
	}

	// Build WHERE clause
	whereSQL := "WHERE " + joinClauses(whereClauses, " AND ")

	// Count total matches
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) 
		FROM %s m 
		%s
	`, r.matchesTable, whereSQL)

	var totalCount int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount); err != nil {
		return nil, errors.Wrap(err, "counting matches")
	}

	// Build pagination
	offset := 0
	limit := 20
	if filters.PageSize > 0 {
		limit = filters.PageSize
		if filters.Page > 0 {
			offset = (filters.Page - 1) * filters.PageSize
		}
	}

	// Get matches with pricing info
	matchQuery := fmt.Sprintf(`
		SELECT 
			m.id,
			m.home_team_id, m.home_team_name,
			m.away_team_id, m.away_team_name,
			m.competition_id, m.competition_name, m.competition_type,
			m.match_date,
			m.stadium_id, m.stadium_name, m.stadium_city, m.stadium_country, m.stadium_capacity,
			m.status,
			m.available_tickets, m.total_capacity,
			m.thumbnail_url,
			COALESCE(MIN(s.base_price), 0) as min_price,
			COALESCE(MAX(s.base_price), 0) as max_price
		FROM %s m
		LEFT JOIN %s s ON m.id = s.match_id
		%s
		GROUP BY m.id, m.home_team_id, m.home_team_name, m.away_team_id, m.away_team_name,
				 m.competition_id, m.competition_name, m.competition_type, m.match_date,
				 m.stadium_id, m.stadium_name, m.stadium_city, m.stadium_country, m.stadium_capacity,
				 m.status, m.available_tickets, m.total_capacity, m.thumbnail_url
		ORDER BY m.match_date ASC
		LIMIT $%d OFFSET $%d
	`, r.matchesTable, r.sectorsTable, whereSQL, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, matchQuery, args...)
	if err != nil {
		return nil, errors.Wrap(err, "querying matches for catalog")
	}
	defer rows.Close()

	var matches []*domain.MatchSummary
	for rows.Next() {
		var match domain.MatchSummary
		var thumbnailURL sql.NullString

		err := rows.Scan(
			&match.MatchID,
			&match.HomeTeam.ID, &match.HomeTeam.Name,
			&match.AwayTeam.ID, &match.AwayTeam.Name,
			&match.Competition.ID, &match.Competition.Name, &match.Competition.Type,
			&match.MatchDate,
			&match.Stadium.ID, &match.Stadium.Name, &match.Stadium.City, &match.Stadium.Country, &match.Stadium.Capacity,
			&match.Status,
			&match.AvailableTickets, &match.TotalCapacity,
			&thumbnailURL,
			&match.MinPrice, &match.MaxPrice,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning match summary")
		}

		match.ThumbnailURL = thumbnailURL.String
		matches = append(matches, &match)
	}

	catalog := &domain.MatchCatalog{
		Matches:    matches,
		TotalCount: totalCount,
		Page:       filters.Page,
		PageSize:   filters.PageSize,
		HasMore:    offset+len(matches) < totalCount,
	}

	return catalog, rows.Err()
}

// GetMatchDetails retrieves detailed match information
func (r MatchCatalogRepository) GetMatchDetails(ctx context.Context, matchID string) (*domain.MatchDetails, error) {
	// First, get the basic match info
	matchQuery := fmt.Sprintf(`
		SELECT 
			id, home_team_id, home_team_name, away_team_id, away_team_name,
			competition_id, competition_name, competition_type, season, round, stage,
			match_date, status,
			stadium_id, stadium_name, stadium_city, stadium_country, stadium_capacity,
			total_capacity, available_tickets, sold_tickets,
			sales_start_date, sales_end_date, early_sales_date,
			referee, var_official, weather, temperature, attendance,
			thumbnail_url, banner_url, dynamic_pricing,
			created_at, updated_at, published_at
		FROM %s 
		WHERE id = $1 AND deleted_at IS NULL
	`, r.matchesTable)

	row := r.db.QueryRowContext(ctx, matchQuery, matchID)

	match := domain.NewMatch(matchID)
	var (
		matchIDScan  string // For scanning, even though we already have it
		season       sql.NullString
		round        sql.NullInt64
		stage        sql.NullString
		referee      sql.NullString
		varOfficial  sql.NullString
		weather      sql.NullString
		temperature  sql.NullInt64
		attendance   sql.NullInt64
		thumbnailURL sql.NullString
		bannerURL    sql.NullString
		publishedAt  sql.NullTime
	)

	var homeTeam, awayTeam domain.Team
	var competition domain.Competition
	var stadium domain.StadiumInfo

	err := row.Scan(
		&matchIDScan,
		&homeTeam.ID, &homeTeam.Name,
		&awayTeam.ID, &awayTeam.Name,
		&competition.ID, &competition.Name, &competition.Type,
		&season, &round, &stage,
		&match.MatchDate, &match.Status,
		&stadium.ID, &stadium.Name, &stadium.City, &stadium.Country, &stadium.Capacity,
		&match.TotalCapacity, &match.AvailableTickets, &match.SoldTickets,
		&match.SalesStartDate, &match.SalesEndDate, &match.EarlySalesDate,
		&referee, &varOfficial,
		&weather, &temperature, &attendance,
		&thumbnailURL, &bannerURL, &match.DynamicPricing,
		&match.CreatedAt, &match.UpdatedAt, &publishedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(errors.ErrNotFound, "match not found")
		}
		return nil, errors.Wrap(err, "scanning match details")
	}

	// Set optional fields
	competition.Season = season.String
	competition.Round = int(round.Int64)
	competition.Stage = stage.String
	match.Referee = referee.String
	match.VAR = varOfficial.String
	match.Weather = weather.String
	match.Temperature = int(temperature.Int64)
	match.Attendance = attendance.Int64
	match.ThumbnailURL = thumbnailURL.String
	match.BannerURL = bannerURL.String
	if publishedAt.Valid {
		match.PublishedAt = publishedAt.Time
	}

	match.HomeTeam = homeTeam
	match.AwayTeam = awayTeam
	match.Competition = competition
	match.Stadium = stadium

	// Get sector information
	sectors, err := r.getSectorInfo(ctx, matchID)
	if err != nil {
		return nil, errors.Wrap(err, "getting sector info")
	}

	// Calculate price range
	var minPrice, maxPrice int64
	if len(sectors) > 0 {
		minPrice = sectors[0].MinPrice
		maxPrice = sectors[0].MaxPrice
		for _, sector := range sectors {
			if sector.MinPrice < minPrice {
				minPrice = sector.MinPrice
			}
			if sector.MaxPrice > maxPrice {
				maxPrice = sector.MaxPrice
			}
		}
	}

	details := &domain.MatchDetails{
		Match:   match,
		Sectors: sectors,
		PriceRange: domain.PriceRange{
			Min: minPrice,
			Max: maxPrice,
		},
		// Weather forecast and transport info would be implemented with external APIs
		WeatherForecast: domain.WeatherInfo{
			Temperature: match.Temperature,
			Condition:   match.Weather,
		},
		TransportInfo: []domain.TransportOption{},
		NearbyEvents:  []*domain.MatchSummary{}, // Could be implemented with spatial queries
	}

	return details, nil
}

// GetSectorAvailability retrieves availability for all sectors
func (r MatchCatalogRepository) GetSectorAvailability(ctx context.Context, matchID string) ([]domain.SectorAvailability, error) {
	query := fmt.Sprintf(`
		SELECT 
			s.id, s.name, s.category,
			s.available_seats, s.total_seats,
			s.base_price, s.base_price as max_price
		FROM %s s
		WHERE s.match_id = $1
		ORDER BY s.level, s.name
	`, r.sectorsTable)

	rows, err := r.db.QueryContext(ctx, query, matchID)
	if err != nil {
		return nil, errors.Wrap(err, "querying sector availability")
	}
	defer rows.Close()

	var availability []domain.SectorAvailability
	for rows.Next() {
		var sector domain.SectorAvailability
		err := rows.Scan(
			&sector.SectorID, &sector.SectorName, &sector.Category,
			&sector.Available, &sector.Total,
			&sector.PriceRange.Min, &sector.PriceRange.Max,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning sector availability")
		}

		// Calculate percentage full
		if sector.Total > 0 {
			sector.PercentageFull = float64(sector.Total-sector.Available) / float64(sector.Total) * 100
		}

		availability = append(availability, sector)
	}

	return availability, rows.Err()
}

// GetSeatMap retrieves the complete seat map for a sector
func (r MatchCatalogRepository) GetSeatMap(ctx context.Context, matchID, sectorID string) (*domain.SectorSeatMap, error) {
	// Get sector info
	sectorQuery := fmt.Sprintf(`
		SELECT name FROM %s WHERE id = $1 AND match_id = $2
	`, r.sectorsTable)

	var sectorName string
	err := r.db.QueryRowContext(ctx, sectorQuery, sectorID, matchID).Scan(&sectorName)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(errors.ErrNotFound, "sector not found")
		}
		return nil, errors.Wrap(err, "getting sector name")
	}

	// Get rows in the sector
	rowsQuery := fmt.Sprintf(`
		SELECT id, row_number 
		FROM %s 
		WHERE sector_id = $1
		ORDER BY row_number
	`, r.rowsTable)

	rows, err := r.db.QueryContext(ctx, rowsQuery, sectorID)
	if err != nil {
		return nil, errors.Wrap(err, "querying rows")
	}
	defer rows.Close()

	var seatMap []domain.RowSeatMap
	for rows.Next() {
		var rowID, rowNumber string
		if err := rows.Scan(&rowID, &rowNumber); err != nil {
			return nil, errors.Wrap(err, "scanning row")
		}

		// Get seats in the row
		seats, err := r.getSeatsInRow(ctx, rowID)
		if err != nil {
			return nil, errors.Wrap(err, "getting seats in row")
		}

		rowSeatMap := domain.RowSeatMap{
			RowID:     rowID,
			RowNumber: rowNumber,
			Seats:     seats,
		}
		seatMap = append(seatMap, rowSeatMap)
	}

	sectorSeatMap := &domain.SectorSeatMap{
		SectorID:   sectorID,
		SectorName: sectorName,
		Rows:       seatMap,
	}

	return sectorSeatMap, rows.Err()
}

// Helper methods

func (r MatchCatalogRepository) getSectorInfo(ctx context.Context, matchID string) ([]domain.SectorInfo, error) {
	query := fmt.Sprintf(`
		SELECT 
			s.id, s.name, s.category, s.level,
			s.total_seats, s.available_seats,
			s.base_price, s.base_price as max_price,
			s.amenities
		FROM %s s
		WHERE s.match_id = $1
		ORDER BY s.level, s.name
	`, r.sectorsTable)

	rows, err := r.db.QueryContext(ctx, query, matchID)
	if err != nil {
		return nil, errors.Wrap(err, "querying sector info")
	}
	defer rows.Close()

	var sectors []domain.SectorInfo
	for rows.Next() {
		var sector domain.SectorInfo
		var amenitiesArray sql.NullString // PostgreSQL array as string

		err := rows.Scan(
			&sector.ID, &sector.Name, &sector.Category, &sector.Level,
			&sector.TotalSeats, &sector.AvailableSeats,
			&sector.MinPrice, &sector.MaxPrice,
			&amenitiesArray,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning sector info")
		}

		// Parse amenities (simplified - in production, you'd use proper array parsing)
		if amenitiesArray.Valid {
			// This is a simplified parsing - in production, use pq.Array
			sector.Amenities = []string{amenitiesArray.String}
		}

		sectors = append(sectors, sector)
	}

	return sectors, rows.Err()
}

func (r MatchCatalogRepository) getSeatsInRow(ctx context.Context, rowID string) ([]domain.SeatInfo, error) {
	query := fmt.Sprintf(`
		SELECT seat_number, status, category, price, features
		FROM %s
		WHERE row_id = $1
		ORDER BY seat_number
	`, r.seatsTable)

	rows, err := r.db.QueryContext(ctx, query, rowID)
	if err != nil {
		return nil, errors.Wrap(err, "querying seats in row")
	}
	defer rows.Close()

	var seats []domain.SeatInfo
	for rows.Next() {
		var seat domain.SeatInfo
		var category sql.NullString
		var featuresArray sql.NullString // PostgreSQL array as string

		err := rows.Scan(
			&seat.Number, &seat.Status, &category, &seat.Price, &featuresArray,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning seat info")
		}

		seat.Category = category.String

		// Parse features (simplified - in production, you'd use proper array parsing)
		if featuresArray.Valid {
			// This is a simplified parsing - in production, use pq.Array
			seat.Features = []string{featuresArray.String}
		}

		seats = append(seats, seat)
	}

	return seats, rows.Err()
}

func joinClauses(clauses []string, separator string) string {
	if len(clauses) == 0 {
		return ""
	}
	result := clauses[0]
	for i := 1; i < len(clauses); i++ {
		result += separator + clauses[i]
	}
	return result
}

// Write methods for handling domain events

// AddMatch adds a new match to the catalog
func (r MatchCatalogRepository) AddMatch(ctx context.Context, match *domain.Match) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (
			id, home_team_id, home_team_name, away_team_id, away_team_name,
			competition_id, competition_name, competition_type, season, round, stage,
			match_date, status, stadium_id, stadium_name, stadium_city, stadium_country, stadium_capacity,
			total_capacity, available_tickets, sold_tickets,
			sales_start_date, sales_end_date, early_sales_date,
			dynamic_pricing, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, NOW(), NOW()
		)
	`, r.matchesTable)

	_, err := r.db.ExecContext(ctx, query,
		match.ID(),
		match.HomeTeam.ID, match.HomeTeam.Name,
		match.AwayTeam.ID, match.AwayTeam.Name,
		match.Competition.ID, match.Competition.Name, match.Competition.Type,
		match.Competition.Season, match.Competition.Round, match.Competition.Stage,
		match.MatchDate, match.Status,
		match.Stadium.ID, match.Stadium.Name, match.Stadium.City, match.Stadium.Country, match.Stadium.Capacity,
		match.TotalCapacity, match.AvailableTickets, match.SoldTickets,
		match.SalesStartDate, match.SalesEndDate, match.EarlySalesDate,
		match.DynamicPricing,
	)
	return err
}

// UpdateMatch updates match information in the catalog
func (r MatchCatalogRepository) UpdateMatch(ctx context.Context, match *domain.Match) error {
	query := fmt.Sprintf(`
		UPDATE %s SET
			home_team_name = $2, away_team_name = $3,
			competition_name = $4, competition_type = $5,
			season = $6, round = $7, stage = $8,
			match_date = $9, status = $10,
			stadium_name = $11, stadium_city = $12, stadium_country = $13,
			total_capacity = $14, available_tickets = $15, sold_tickets = $16,
			updated_at = NOW()
		WHERE id = $1
	`, r.matchesTable)

	_, err := r.db.ExecContext(ctx, query,
		match.ID(),
		match.HomeTeam.Name, match.AwayTeam.Name,
		match.Competition.Name, match.Competition.Type,
		match.Competition.Season, match.Competition.Round, match.Competition.Stage,
		match.MatchDate, match.Status,
		match.Stadium.Name, match.Stadium.City, match.Stadium.Country,
		match.TotalCapacity, match.AvailableTickets, match.SoldTickets,
	)
	return err
}

// UpdateMatchDate updates the match date
func (r MatchCatalogRepository) UpdateMatchDate(ctx context.Context, matchID string, newDate time.Time) error {
	query := fmt.Sprintf(`
		UPDATE %s SET match_date = $2, updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID, newDate)
	return err
}

// UpdateMatchStatus updates the match status
func (r MatchCatalogRepository) UpdateMatchStatus(ctx context.Context, matchID string, status domain.MatchStatus) error {
	query := fmt.Sprintf(`
		UPDATE %s SET status = $2, updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID, status)
	return err
}

// AddSector adds a new sector to a match
func (r MatchCatalogRepository) AddSector(ctx context.Context, matchID string, sector domain.Sector) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (
			id, match_id, name, level, category,
			total_seats, available_seats, sold_seats, base_price
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, r.sectorsTable)

	_, err := r.db.ExecContext(ctx, query,
		sector.ID, matchID, sector.Name, sector.Level, sector.Category,
		sector.TotalSeats, sector.AvailableSeats, sector.SoldSeats, sector.BasePrice,
	)
	return err
}

// AddRowToSector adds a new row to a sector
func (r MatchCatalogRepository) AddRowToSector(ctx context.Context, matchID, sectorID string, row domain.SectorRow) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (id, sector_id, row_number, total_seats)
		VALUES ($1, $2, $3, $4)
	`, r.rowsTable)

	_, err := r.db.ExecContext(ctx, query, row.ID, sectorID, row.Number, len(row.Seats))
	return err
}

// InitializeSeats initializes seats in a row
func (r MatchCatalogRepository) InitializeSeats(ctx context.Context, matchID, sectorID, rowID string, seats []domain.MatchSeat) error {
	if len(seats) == 0 {
		return nil
	}

	// Build batch insert query
	query := fmt.Sprintf(`
		INSERT INTO %s (id, row_id, seat_number, status, category, price)
		VALUES 
	`, r.seatsTable)

	values := make([]string, 0, len(seats))
	args := make([]interface{}, 0, len(seats)*6)
	argIdx := 1

	for i, seat := range seats {
		seatID := fmt.Sprintf("%s-seat-%d", rowID, i)
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d)",
			argIdx, argIdx+1, argIdx+2, argIdx+3, argIdx+4, argIdx+5))
		args = append(args, seatID, rowID, seat.Number, seat.Status, seat.Category, seat.Price)
		argIdx += 6
	}

	query += joinClauses(values, ", ")
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

// SetDynamicPricing enables or disables dynamic pricing for a match
func (r MatchCatalogRepository) SetDynamicPricing(ctx context.Context, matchID string, enabled bool) error {
	query := fmt.Sprintf(`
		UPDATE %s SET dynamic_pricing = $2, updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID, enabled)
	return err
}

// PublishMatch publishes a match
func (r MatchCatalogRepository) PublishMatch(ctx context.Context, matchID string) error {
	query := fmt.Sprintf(`
		UPDATE %s SET status = 'published', published_at = NOW(), updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID)
	return err
}

// StartTicketSales starts ticket sales for a match
func (r MatchCatalogRepository) StartTicketSales(ctx context.Context, matchID string, startDate time.Time) error {
	query := fmt.Sprintf(`
		UPDATE %s SET sales_start_date = $2, status = 'on_sale', updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID, startDate)
	return err
}

// ReserveSeat reserves a seat
func (r MatchCatalogRepository) ReserveSeat(ctx context.Context, matchID, sectorID, rowID string, seatNumber int, ticketID string, reservedUntil time.Time) error {
	query := fmt.Sprintf(`
		UPDATE %s 
		SET status = 'reserved', ticket_id = $4, reserved_until = $5
		WHERE row_id = $1 AND seat_number = $2 AND status = 'available'
	`, r.seatsTable)
	
	result, err := r.db.ExecContext(ctx, query, rowID, seatNumber, ticketID, reservedUntil)
	if err != nil {
		return err
	}
	
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.Wrap(errors.ErrNotFound, "seat not available")
	}
	
	// Update sector availability
	updateSectorQuery := fmt.Sprintf(`
		UPDATE %s SET available_seats = available_seats - 1 WHERE id = $1
	`, r.sectorsTable)
	_, err = r.db.ExecContext(ctx, updateSectorQuery, sectorID)
	
	return err
}

// ReleaseSeat releases a reserved seat
func (r MatchCatalogRepository) ReleaseSeat(ctx context.Context, matchID, sectorID, rowID string, seatNumber int) error {
	query := fmt.Sprintf(`
		UPDATE %s 
		SET status = 'available', ticket_id = NULL, reserved_until = NULL
		WHERE row_id = $1 AND seat_number = $2
	`, r.seatsTable)
	
	_, err := r.db.ExecContext(ctx, query, rowID, seatNumber)
	if err != nil {
		return err
	}
	
	// Update sector availability
	updateSectorQuery := fmt.Sprintf(`
		UPDATE %s SET available_seats = available_seats + 1 WHERE id = $1
	`, r.sectorsTable)
	_, err = r.db.ExecContext(ctx, updateSectorQuery, sectorID)
	
	return err
}

// CancelMatch cancels a match
func (r MatchCatalogRepository) CancelMatch(ctx context.Context, matchID string, reason string) error {
	query := fmt.Sprintf(`
		UPDATE %s SET status = 'cancelled', updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID)
	return err
}

// PostponeMatch postpones a match
func (r MatchCatalogRepository) PostponeMatch(ctx context.Context, matchID string, newDate time.Time, reason string) error {
	query := fmt.Sprintf(`
		UPDATE %s SET match_date = $2, status = 'postponed', updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID, newDate)
	return err
}

// UpdateAttendance updates match attendance
func (r MatchCatalogRepository) UpdateAttendance(ctx context.Context, matchID string, attendance int) error {
	query := fmt.Sprintf(`
		UPDATE %s SET attendance = $2, updated_at = NOW() WHERE id = $1
	`, r.matchesTable)
	_, err := r.db.ExecContext(ctx, query, matchID, attendance)
	return err
}