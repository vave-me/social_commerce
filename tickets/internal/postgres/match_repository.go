package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"middleman/internal/postgres"
	"middleman/tickets/internal/domain"

	"github.com/lib/pq"
	"github.com/stackus/errors"
)

type MatchRepository struct {
	tableName string
	db        postgres.DB
}

var _ domain.MatchRepository = (*MatchRepository)(nil)

func NewMatchRepository(tableName string, db postgres.DB) MatchRepository {
	return MatchRepository{
		tableName: tableName,
		db:        db,
	}
}

// Find retrieves a match by ID
func (r MatchRepository) Find(ctx context.Context, matchID string) (*domain.Match, error) {
	const query = `
		SELECT 
			id,
			home_team_id, home_team_name,
			away_team_id, away_team_name,
			competition_id, competition_name, competition_type,
			season, round, stage,
			match_date, status,
			stadium_id, stadium_name, stadium_city, stadium_country, stadium_capacity,
			total_capacity, available_tickets, sold_tickets,
			sales_start_date, sales_end_date, early_sales_date,
			referee, linesmen, var_official,
			weather, temperature, attendance,
			thumbnail_url, banner_url,
			dynamic_pricing,
			created_at, updated_at, published_at
		FROM %s 
		WHERE id = $1 AND deleted_at IS NULL
	`

	row := r.db.QueryRowContext(ctx, r.table(query), matchID)

	match := domain.NewMatch(matchID)
	var (
		matchIDScan  string // For scanning, even though we already have it
		season       sql.NullString
		round        sql.NullInt64
		stage        sql.NullString
		linesmen     pq.StringArray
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
		&referee, &linesmen, &varOfficial,
		&weather, &temperature, &attendance,
		&thumbnailURL, &bannerURL,
		&match.DynamicPricing,
		&match.CreatedAt, &match.UpdatedAt, &publishedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(errors.ErrNotFound, "match not found")
		}
		return nil, errors.Wrap(err, "scanning match")
	}

	// Set optional fields
	competition.Season = season.String
	competition.Round = int(round.Int64)
	competition.Stage = stage.String
	match.Referee = referee.String
	match.Linesmen = []string(linesmen)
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

	return match, nil
}

// FindByTeams retrieves matches by teams
func (r MatchRepository) FindByTeams(ctx context.Context, teamID string, isHome bool) ([]*domain.Match, error) {
	var query string
	if isHome {
		query = `
			SELECT id FROM %s 
			WHERE home_team_id = $1 AND deleted_at IS NULL
			ORDER BY match_date DESC
		`
	} else {
		query = `
			SELECT id FROM %s 
			WHERE away_team_id = $1 AND deleted_at IS NULL
			ORDER BY match_date DESC
		`
	}

	rows, err := r.db.QueryContext(ctx, r.table(query), teamID)
	if err != nil {
		return nil, errors.Wrap(err, "querying matches by team")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// FindByDate retrieves matches on a specific date
func (r MatchRepository) FindByDate(ctx context.Context, date time.Time) ([]*domain.Match, error) {
	query := `
		SELECT id FROM %s 
		WHERE DATE(match_date) = DATE($1) AND deleted_at IS NULL
		ORDER BY match_date ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), date)
	if err != nil {
		return nil, errors.Wrap(err, "querying matches by date")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// FindByDateRange retrieves matches within a date range
func (r MatchRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*domain.Match, error) {
	query := `
		SELECT id FROM %s 
		WHERE match_date >= $1 AND match_date <= $2 AND deleted_at IS NULL
		ORDER BY match_date ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), startDate, endDate)
	if err != nil {
		return nil, errors.Wrap(err, "querying matches by date range")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// FindByCompetition retrieves matches for a competition
func (r MatchRepository) FindByCompetition(ctx context.Context, competitionID string) ([]*domain.Match, error) {
	query := `
		SELECT id FROM %s 
		WHERE competition_id = $1 AND deleted_at IS NULL
		ORDER BY match_date DESC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), competitionID)
	if err != nil {
		return nil, errors.Wrap(err, "querying matches by competition")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// FindByStadium retrieves matches at a specific stadium
func (r MatchRepository) FindByStadium(ctx context.Context, stadiumID string) ([]*domain.Match, error) {
	query := `
		SELECT id FROM %s 
		WHERE stadium_id = $1 AND deleted_at IS NULL
		ORDER BY match_date DESC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), stadiumID)
	if err != nil {
		return nil, errors.Wrap(err, "querying matches by stadium")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// FindByStatus retrieves matches by status
func (r MatchRepository) FindByStatus(ctx context.Context, status domain.MatchStatus) ([]*domain.Match, error) {
	query := `
		SELECT id FROM %s 
		WHERE status = $1 AND deleted_at IS NULL
		ORDER BY match_date ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), string(status))
	if err != nil {
		return nil, errors.Wrap(err, "querying matches by status")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// Save persists a match
func (r MatchRepository) Save(ctx context.Context, match *domain.Match) error {
	const query = `
		INSERT INTO %s (
			id,
			home_team_id, home_team_name,
			away_team_id, away_team_name,
			competition_id, competition_name, competition_type,
			season, round, stage,
			match_date, status,
			stadium_id, stadium_name, stadium_city, stadium_country, stadium_capacity,
			total_capacity, available_tickets, sold_tickets,
			sales_start_date, sales_end_date, early_sales_date,
			referee, linesmen, var_official,
			weather, temperature, attendance,
			thumbnail_url, banner_url,
			dynamic_pricing,
			created_at, updated_at, published_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
			$19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35, $36
		)
	`

	var publishedAt *time.Time
	if !match.PublishedAt.IsZero() {
		publishedAt = &match.PublishedAt
	}

	_, err := r.db.ExecContext(ctx, r.table(query),
		match.ID(),
		match.HomeTeam.ID, match.HomeTeam.Name,
		match.AwayTeam.ID, match.AwayTeam.Name,
		match.Competition.ID, match.Competition.Name, match.Competition.Type,
		match.Competition.Season, match.Competition.Round, match.Competition.Stage,
		match.MatchDate, match.Status,
		match.Stadium.ID, match.Stadium.Name, match.Stadium.City, match.Stadium.Country, match.Stadium.Capacity,
		match.TotalCapacity, match.AvailableTickets, match.SoldTickets,
		match.SalesStartDate, match.SalesEndDate, match.EarlySalesDate,
		match.Referee, pq.Array(match.Linesmen), match.VAR,
		match.Weather, match.Temperature, match.Attendance,
		match.ThumbnailURL, match.BannerURL,
		match.DynamicPricing,
		match.CreatedAt, match.UpdatedAt, publishedAt,
	)
	return errors.Wrap(err, "inserting match")
}

// Update updates an existing match
func (r MatchRepository) Update(ctx context.Context, match *domain.Match) error {
	const query = `
		UPDATE %s SET
			home_team_id = $2, home_team_name = $3,
			away_team_id = $4, away_team_name = $5,
			competition_id = $6, competition_name = $7, competition_type = $8,
			season = $9, round = $10, stage = $11,
			match_date = $12, status = $13,
			stadium_id = $14, stadium_name = $15, stadium_city = $16, stadium_country = $17, stadium_capacity = $18,
			total_capacity = $19, available_tickets = $20, sold_tickets = $21,
			sales_start_date = $22, sales_end_date = $23, early_sales_date = $24,
			referee = $25, linesmen = $26, var_official = $27,
			weather = $28, temperature = $29, attendance = $30,
			thumbnail_url = $31, banner_url = $32,
			dynamic_pricing = $33,
			updated_at = $34, published_at = $35
		WHERE id = $1 AND deleted_at IS NULL
	`

	var publishedAt *time.Time
	if !match.PublishedAt.IsZero() {
		publishedAt = &match.PublishedAt
	}

	result, err := r.db.ExecContext(ctx, r.table(query),
		match.ID(),
		match.HomeTeam.ID, match.HomeTeam.Name,
		match.AwayTeam.ID, match.AwayTeam.Name,
		match.Competition.ID, match.Competition.Name, match.Competition.Type,
		match.Competition.Season, match.Competition.Round, match.Competition.Stage,
		match.MatchDate, match.Status,
		match.Stadium.ID, match.Stadium.Name, match.Stadium.City, match.Stadium.Country, match.Stadium.Capacity,
		match.TotalCapacity, match.AvailableTickets, match.SoldTickets,
		match.SalesStartDate, match.SalesEndDate, match.EarlySalesDate,
		match.Referee, pq.Array(match.Linesmen), match.VAR,
		match.Weather, match.Temperature, match.Attendance,
		match.ThumbnailURL, match.BannerURL,
		match.DynamicPricing,
		time.Now(), publishedAt,
	)
	if err != nil {
		return errors.Wrap(err, "updating match")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "getting rows affected")
	}
	if rowsAffected == 0 {
		return errors.Wrap(errors.ErrNotFound, "match not found")
	}

	return nil
}

// Delete removes a match (soft delete)
func (r MatchRepository) Delete(ctx context.Context, matchID string) error {
	const query = `
		UPDATE %s SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, r.table(query), matchID)
	if err != nil {
		return errors.Wrap(err, "deleting match")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "getting rows affected")
	}
	if rowsAffected == 0 {
		return errors.Wrap(errors.ErrNotFound, "match not found")
	}

	return nil
}

// GetUpcoming retrieves upcoming matches
func (r MatchRepository) GetUpcoming(ctx context.Context, limit int) ([]*domain.Match, error) {
	query := `
		SELECT id FROM %s 
		WHERE match_date > NOW() AND deleted_at IS NULL
		ORDER BY match_date ASC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), limit)
	if err != nil {
		return nil, errors.Wrap(err, "querying upcoming matches")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// GetOnSale retrieves matches currently on sale
func (r MatchRepository) GetOnSale(ctx context.Context) ([]*domain.Match, error) {
	query := `
		SELECT id FROM %s 
		WHERE status = 'on_sale' AND deleted_at IS NULL
		ORDER BY match_date ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query))
	if err != nil {
		return nil, errors.Wrap(err, "querying matches on sale")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

// SearchMatches searches matches based on criteria
func (r MatchRepository) SearchMatches(ctx context.Context, criteria domain.MatchSearchCriteria) ([]*domain.Match, error) {
	// Build dynamic WHERE clauses
	whereClauses := []string{"deleted_at IS NULL"}
	args := make([]interface{}, 0)
	argIndex := 1

	// Helper to add a clause
	addClause := func(clause string, arg interface{}) {
		whereClauses = append(whereClauses, fmt.Sprintf(clause, argIndex))
		args = append(args, arg)
		argIndex++
	}

	// Add filters
	if len(criteria.TeamIDs) > 0 {
		placeholders := make([]string, len(criteria.TeamIDs))
		for i, teamID := range criteria.TeamIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, teamID)
			argIndex++
		}
		whereClauses = append(whereClauses, fmt.Sprintf("(home_team_id IN (%s) OR away_team_id IN (%s))", 
			strings.Join(placeholders, ","), strings.Join(placeholders, ",")))
	}

	if criteria.CompetitionID != "" {
		addClause("competition_id = $%d", criteria.CompetitionID)
	}

	if criteria.StadiumID != "" {
		addClause("stadium_id = $%d", criteria.StadiumID)
	}

	if !criteria.DateFrom.IsZero() {
		addClause("match_date >= $%d", criteria.DateFrom)
	}

	if !criteria.DateTo.IsZero() {
		addClause("match_date <= $%d", criteria.DateTo)
	}

	if len(criteria.Status) > 0 {
		placeholders := make([]string, len(criteria.Status))
		for i, status := range criteria.Status {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, string(status))
			argIndex++
		}
		whereClauses = append(whereClauses, fmt.Sprintf("status IN (%s)", strings.Join(placeholders, ",")))
	}

	if criteria.HasAvailability {
		whereClauses = append(whereClauses, "available_tickets > 0")
	}

	// Build ORDER BY
	orderBy := "match_date ASC"
	if criteria.SortBy != "" {
		validSorts := map[string]string{
			"date":         "match_date",
			"availability": "available_tickets",
		}
		if sortField, ok := validSorts[criteria.SortBy]; ok {
			sortOrder := "ASC"
			if criteria.SortOrder == "desc" {
				sortOrder = "DESC"
			}
			orderBy = fmt.Sprintf("%s %s", sortField, sortOrder)
		}
	}

	// Build pagination
	offset := 0
	limit := 50
	if criteria.PageSize > 0 {
		limit = criteria.PageSize
		if criteria.Page > 0 {
			offset = (criteria.Page - 1) * criteria.PageSize
		}
	}

	// Build final query
	whereSQL := strings.Join(whereClauses, " AND ")
	query := fmt.Sprintf(`
		SELECT id FROM %s 
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, r.tableName, whereSQL, orderBy, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "searching matches")
	}
	defer rows.Close()

	var matches []*domain.Match
	for rows.Next() {
		var matchID string
		if err := rows.Scan(&matchID); err != nil {
			return nil, errors.Wrap(err, "scanning match ID")
		}

		match, err := r.Find(ctx, matchID)
		if err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}

	return matches, rows.Err()
}

func (r MatchRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}