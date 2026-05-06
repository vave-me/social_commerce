package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"middleman/internal/postgres"
	"middleman/tickets/internal/domain"

	"github.com/stackus/errors"
)

type TicketRepository struct {
	tableName string
	db        postgres.DB
}

var _ domain.TicketRepository = (*TicketRepository)(nil)
var _ domain.TicketSearchRepository = (*TicketRepository)(nil)

func NewTicketRepository(tableName string, db postgres.DB) TicketRepository {
	return TicketRepository{
		tableName: tableName,
		db:        db,
	}
}

// Find retrieves a ticket by ID
func (r TicketRepository) Find(ctx context.Context, ticketID string) (*domain.Ticket, error) {
	const query = `
		SELECT 
			id,
			match_id, match_date, home_team, away_team, competition,
			stadium_name, sector_id, sector_name, row_id, row_number, seat_number, entrance_gate,
			type, status, category, price,
			owner_id, owner_name, owner_email, owner_phone,
			purchaser_id, purchase_date, payment_id, order_id,
			qr_code, barcode, security_code,
			transferable, transfer_count,
			used_at, used_gate,
			created_at, updated_at, expires_at
		FROM %s 
		WHERE id = $1
	`

	row := r.db.QueryRowContext(ctx, r.table(query), ticketID)

	ticket := &domain.Ticket{}
	var (
		ownerPhone  sql.NullString
		usedAt      sql.NullTime
		usedGate    sql.NullString
		transferCount int
	)

	err := row.Scan(
		ticketID,
		&ticket.MatchID, &ticket.MatchDate, &ticket.HomeTeam, &ticket.AwayTeam, &ticket.Competition,
		&ticket.StadiumName, &ticket.SectorID, &ticket.SectorName, &ticket.RowID, &ticket.RowNumber, &ticket.SeatNumber, &ticket.EntranceGate,
		&ticket.Type, &ticket.Status, &ticket.Category, &ticket.Price,
		&ticket.OwnerID, &ticket.OwnerName, &ticket.OwnerEmail, &ownerPhone,
		&ticket.PurchaserID, &ticket.PurchaseDate, &ticket.PaymentID, &ticket.OrderID,
		&ticket.QRCode, &ticket.Barcode, &ticket.SecurityCode,
		&ticket.Transferable, &transferCount,
		&usedAt, &usedGate,
		&ticket.CreatedAt, &ticket.UpdatedAt, &ticket.ExpiresAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(errors.ErrNotFound, "ticket not found")
		}
		return nil, errors.Wrap(err, "scanning ticket")
	}

	// Set optional fields
	ticket.OwnerPhone = ownerPhone.String
	if usedAt.Valid {
		ticket.UsedAt = usedAt.Time
	}
	ticket.UsedGate = usedGate.String

	// Load transfer history
	transferHistory, err := r.getTransferHistory(ctx, ticketID)
	if err != nil {
		return nil, errors.Wrap(err, "loading transfer history")
	}
	ticket.TransferHistory = transferHistory

	// Load validation history
	validationHistory, err := r.getValidationHistory(ctx, ticketID)
	if err != nil {
		return nil, errors.Wrap(err, "loading validation history")
	}
	ticket.ValidationHistory = validationHistory

	return ticket, nil
}

// FindByMatch retrieves all tickets for a match
func (r TicketRepository) FindByMatch(ctx context.Context, matchID string) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE match_id = $1
		ORDER BY sector_id, row_number, seat_number
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), matchID)
	if err != nil {
		return nil, errors.Wrap(err, "querying tickets by match")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// FindByOwner retrieves tickets owned by a user
func (r TicketRepository) FindByOwner(ctx context.Context, ownerID string) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE owner_id = $1
		ORDER BY match_date DESC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), ownerID)
	if err != nil {
		return nil, errors.Wrap(err, "querying tickets by owner")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// FindByPurchaser retrieves tickets purchased by a user
func (r TicketRepository) FindByPurchaser(ctx context.Context, purchaserID string) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE purchaser_id = $1
		ORDER BY purchase_date DESC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), purchaserID)
	if err != nil {
		return nil, errors.Wrap(err, "querying tickets by purchaser")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// FindByOrder retrieves tickets in an order
func (r TicketRepository) FindByOrder(ctx context.Context, orderID string) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE order_id = $1
		ORDER BY sector_id, row_number, seat_number
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), orderID)
	if err != nil {
		return nil, errors.Wrap(err, "querying tickets by order")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// FindBySeat retrieves a ticket for a specific seat
func (r TicketRepository) FindBySeat(ctx context.Context, matchID, sectorID, rowID string, seatNumber int) (*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE match_id = $1 AND sector_id = $2 AND row_id = $3 AND seat_number = $4
		LIMIT 1
	`

	var ticketID string
	err := r.db.QueryRowContext(ctx, r.table(query), matchID, sectorID, rowID, seatNumber).Scan(&ticketID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(errors.ErrNotFound, "ticket not found for seat")
		}
		return nil, errors.Wrap(err, "querying ticket by seat")
	}

	return r.Find(ctx, ticketID)
}

// FindByQRCode retrieves a ticket by QR code
func (r TicketRepository) FindByQRCode(ctx context.Context, qrCode string) (*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE qr_code = $1
		LIMIT 1
	`

	var ticketID string
	err := r.db.QueryRowContext(ctx, r.table(query), qrCode).Scan(&ticketID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(errors.ErrNotFound, "ticket not found for QR code")
		}
		return nil, errors.Wrap(err, "querying ticket by QR code")
	}

	return r.Find(ctx, ticketID)
}

// FindByBarcode retrieves a ticket by barcode
func (r TicketRepository) FindByBarcode(ctx context.Context, barcode string) (*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE barcode = $1
		LIMIT 1
	`

	var ticketID string
	err := r.db.QueryRowContext(ctx, r.table(query), barcode).Scan(&ticketID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.Wrap(errors.ErrNotFound, "ticket not found for barcode")
		}
		return nil, errors.Wrap(err, "querying ticket by barcode")
	}

	return r.Find(ctx, ticketID)
}

// Save persists a ticket
func (r TicketRepository) Save(ctx context.Context, ticket *domain.Ticket) error {
	const query = `
		INSERT INTO %s (
			id,
			match_id, match_date, home_team, away_team, competition,
			stadium_name, sector_id, sector_name, row_id, row_number, seat_number, entrance_gate,
			type, status, category, price,
			owner_id, owner_name, owner_email, owner_phone,
			purchaser_id, purchase_date, payment_id, order_id,
			qr_code, barcode, security_code,
			transferable, transfer_count,
			used_at, used_gate,
			created_at, updated_at, expires_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34, $35
		)
	`

	var usedAt *time.Time
	if !ticket.UsedAt.IsZero() {
		usedAt = &ticket.UsedAt
	}

	_, err := r.db.ExecContext(ctx, r.table(query),
		ticket.ID(),
		ticket.MatchID, ticket.MatchDate, ticket.HomeTeam, ticket.AwayTeam, ticket.Competition,
		ticket.StadiumName, ticket.SectorID, ticket.SectorName, ticket.RowID, ticket.RowNumber, ticket.SeatNumber, ticket.EntranceGate,
		ticket.Type, ticket.Status, ticket.Category, ticket.Price,
		ticket.OwnerID, ticket.OwnerName, ticket.OwnerEmail, ticket.OwnerPhone,
		ticket.PurchaserID, ticket.PurchaseDate, ticket.PaymentID, ticket.OrderID,
		ticket.QRCode, ticket.Barcode, ticket.SecurityCode,
		ticket.Transferable, len(ticket.TransferHistory),
		usedAt, ticket.UsedGate,
		ticket.CreatedAt, ticket.UpdatedAt, ticket.ExpiresAt,
	)
	if err != nil {
		return errors.Wrap(err, "inserting ticket")
	}

	// Save transfer history
	if err := r.saveTransferHistory(ctx, ticket.ID(), ticket.TransferHistory); err != nil {
		return err
	}

	// Save validation history
	if err := r.saveValidationHistory(ctx, ticket.ID(), ticket.ValidationHistory); err != nil {
		return err
	}

	return nil
}

// Update updates an existing ticket
func (r TicketRepository) Update(ctx context.Context, ticket *domain.Ticket) error {
	const query = `
		UPDATE %s SET
			match_id = $2, match_date = $3, home_team = $4, away_team = $5, competition = $6,
			stadium_name = $7, sector_id = $8, sector_name = $9, row_id = $10, row_number = $11, seat_number = $12, entrance_gate = $13,
			type = $14, status = $15, category = $16, price = $17,
			owner_id = $18, owner_name = $19, owner_email = $20, owner_phone = $21,
			purchaser_id = $22, purchase_date = $23, payment_id = $24, order_id = $25,
			qr_code = $26, barcode = $27, security_code = $28,
			transferable = $29, transfer_count = $30,
			used_at = $31, used_gate = $32,
			updated_at = $33, expires_at = $34
		WHERE id = $1
	`

	var usedAt *time.Time
	if !ticket.UsedAt.IsZero() {
		usedAt = &ticket.UsedAt
	}

	result, err := r.db.ExecContext(ctx, r.table(query),
		ticket.ID(),
		ticket.MatchID, ticket.MatchDate, ticket.HomeTeam, ticket.AwayTeam, ticket.Competition,
		ticket.StadiumName, ticket.SectorID, ticket.SectorName, ticket.RowID, ticket.RowNumber, ticket.SeatNumber, ticket.EntranceGate,
		ticket.Type, ticket.Status, ticket.Category, ticket.Price,
		ticket.OwnerID, ticket.OwnerName, ticket.OwnerEmail, ticket.OwnerPhone,
		ticket.PurchaserID, ticket.PurchaseDate, ticket.PaymentID, ticket.OrderID,
		ticket.QRCode, ticket.Barcode, ticket.SecurityCode,
		ticket.Transferable, len(ticket.TransferHistory),
		usedAt, ticket.UsedGate,
		time.Now(), ticket.ExpiresAt,
	)
	if err != nil {
		return errors.Wrap(err, "updating ticket")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "getting rows affected")
	}
	if rowsAffected == 0 {
		return errors.Wrap(errors.ErrNotFound, "ticket not found")
	}

	// Update transfer history
	if err := r.saveTransferHistory(ctx, ticket.ID(), ticket.TransferHistory); err != nil {
		return err
	}

	// Update validation history
	if err := r.saveValidationHistory(ctx, ticket.ID(), ticket.ValidationHistory); err != nil {
		return err
	}

	return nil
}

// Delete removes a ticket
func (r TicketRepository) Delete(ctx context.Context, ticketID string) error {
	const query = `DELETE FROM %s WHERE id = $1`

	result, err := r.db.ExecContext(ctx, r.table(query), ticketID)
	if err != nil {
		return errors.Wrap(err, "deleting ticket")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "getting rows affected")
	}
	if rowsAffected == 0 {
		return errors.Wrap(errors.ErrNotFound, "ticket not found")
	}

	return nil
}

// GetUserUpcomingTickets retrieves upcoming match tickets for a user
func (r TicketRepository) GetUserUpcomingTickets(ctx context.Context, userID string) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE owner_id = $1 AND match_date > NOW()
		ORDER BY match_date ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), userID)
	if err != nil {
		return nil, errors.Wrap(err, "querying user upcoming tickets")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// GetUserPastTickets retrieves past match tickets for a user
func (r TicketRepository) GetUserPastTickets(ctx context.Context, userID string, limit int) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE owner_id = $1 AND match_date < NOW()
		ORDER BY match_date DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), userID, limit)
	if err != nil {
		return nil, errors.Wrap(err, "querying user past tickets")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// GetTransferableTickets retrieves tickets that can be transferred
func (r TicketRepository) GetTransferableTickets(ctx context.Context, userID string) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE owner_id = $1 AND transferable = true AND status = 'active' AND match_date > NOW()
		ORDER BY match_date ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), userID)
	if err != nil {
		return nil, errors.Wrap(err, "querying transferable tickets")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// CountTicketsByStatus counts tickets by status for a match
func (r TicketRepository) CountTicketsByStatus(ctx context.Context, matchID string) (map[domain.TicketStatus]int64, error) {
	query := `
		SELECT status, COUNT(*) as count
		FROM %s 
		WHERE match_id = $1
		GROUP BY status
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), matchID)
	if err != nil {
		return nil, errors.Wrap(err, "counting tickets by status")
	}
	defer rows.Close()

	counts := make(map[domain.TicketStatus]int64)
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, errors.Wrap(err, "scanning status count")
		}
		counts[domain.TicketStatus(status)] = count
	}

	return counts, rows.Err()
}

// GetExpiringTickets retrieves tickets expiring soon
func (r TicketRepository) GetExpiringTickets(ctx context.Context, before time.Time) ([]*domain.Ticket, error) {
	query := `
		SELECT id FROM %s 
		WHERE expires_at <= $1 AND status = 'active'
		ORDER BY expires_at ASC
	`

	rows, err := r.db.QueryContext(ctx, r.table(query), before)
	if err != nil {
		return nil, errors.Wrap(err, "querying expiring tickets")
	}
	defer rows.Close()

	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}

		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}

	return tickets, rows.Err()
}

// Helper methods for transfer and validation history

func (r TicketRepository) getTransferHistory(ctx context.Context, ticketID string) ([]domain.TransferRecord, error) {
	query := `
		SELECT from_user_id, to_user_id, transferred_at, reason
		FROM ticket_transfers 
		WHERE ticket_id = $1
		ORDER BY transferred_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, ticketID)
	if err != nil {
		return nil, errors.Wrap(err, "querying transfer history")
	}
	defer rows.Close()

	var history []domain.TransferRecord
	for rows.Next() {
		var record domain.TransferRecord
		var reason sql.NullString
		if err := rows.Scan(&record.FromUserID, &record.ToUserID, &record.TransferDate, &reason); err != nil {
			return nil, errors.Wrap(err, "scanning transfer record")
		}
		record.Reason = reason.String
		history = append(history, record)
	}

	return history, rows.Err()
}

func (r TicketRepository) getValidationHistory(ctx context.Context, ticketID string) ([]domain.ValidationRecord, error) {
	query := `
		SELECT validated_at, gate, result, reason
		FROM ticket_validations 
		WHERE ticket_id = $1
		ORDER BY validated_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, ticketID)
	if err != nil {
		return nil, errors.Wrap(err, "querying validation history")
	}
	defer rows.Close()

	var history []domain.ValidationRecord
	for rows.Next() {
		var record domain.ValidationRecord
		var reason sql.NullString
		if err := rows.Scan(&record.ValidatedAt, &record.Gate, &record.Result, &reason); err != nil {
			return nil, errors.Wrap(err, "scanning validation record")
		}
		record.Reason = reason.String
		history = append(history, record)
	}

	return history, rows.Err()
}

func (r TicketRepository) saveTransferHistory(ctx context.Context, ticketID string, history []domain.TransferRecord) error {
	// Delete existing records
	deleteQuery := `DELETE FROM ticket_transfers WHERE ticket_id = $1`
	if _, err := r.db.ExecContext(ctx, deleteQuery, ticketID); err != nil {
		return errors.Wrap(err, "deleting existing transfer history")
	}

	// Insert new records
	if len(history) == 0 {
		return nil
	}

	insertQuery := `
		INSERT INTO ticket_transfers (id, ticket_id, from_user_id, to_user_id, reason, transferred_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	for i, record := range history {
		transferID := fmt.Sprintf("%s-transfer-%d", ticketID, i)
		_, err := r.db.ExecContext(ctx, insertQuery,
			transferID, ticketID, record.FromUserID, record.ToUserID, record.Reason, record.TransferDate)
		if err != nil {
			return errors.Wrap(err, "inserting transfer record")
		}
	}

	return nil
}

func (r TicketRepository) saveValidationHistory(ctx context.Context, ticketID string, history []domain.ValidationRecord) error {
	// Delete existing records
	deleteQuery := `DELETE FROM ticket_validations WHERE ticket_id = $1`
	if _, err := r.db.ExecContext(ctx, deleteQuery, ticketID); err != nil {
		return errors.Wrap(err, "deleting existing validation history")
	}

	// Insert new records
	if len(history) == 0 {
		return nil
	}

	insertQuery := `
		INSERT INTO ticket_validations (id, ticket_id, gate, result, reason, validated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	for i, record := range history {
		validationID := fmt.Sprintf("%s-validation-%d", ticketID, i)
		_, err := r.db.ExecContext(ctx, insertQuery,
			validationID, ticketID, record.Gate, record.Result, record.Reason, record.ValidatedAt)
		if err != nil {
			return errors.Wrap(err, "inserting validation record")
		}
	}

	return nil
}

// GetSalesStatistics retrieves sales statistics for a match
func (r TicketRepository) GetSalesStatistics(ctx context.Context, matchID string) (*domain.SalesStatistics, error) {
	query := `
		SELECT 
			COUNT(*) as total_tickets,
			COUNT(CASE WHEN status = 'sold' THEN 1 END) as sold_tickets,
			COUNT(CASE WHEN status = 'available' THEN 1 END) as available_tickets,
			COALESCE(SUM(CASE WHEN status = 'sold' THEN price END), 0) as revenue,
			COALESCE(AVG(CASE WHEN status = 'sold' THEN price END), 0) as average_price
		FROM %s
		WHERE match_id = $1
	`

	row := r.db.QueryRowContext(ctx, r.table(query), matchID)

	stats := &domain.SalesStatistics{
		MatchID: matchID,
		SalesByCategory: make(map[string]domain.CategorySales),
		SalesByType: make(map[domain.TicketType]int64),
	}
	
	err := row.Scan(
		&stats.TotalTickets,
		&stats.SoldTickets,
		&stats.AvailableTickets,
		&stats.Revenue,
		&stats.AveragePrice,
	)
	if err != nil {
		return nil, errors.Wrap(err, "scanning sales statistics")
	}

	return stats, nil
}

// GetRevenueReport retrieves revenue information
func (r TicketRepository) GetRevenueReport(ctx context.Context, filters domain.RevenueFilters) (*domain.RevenueReport, error) {
	query := `
		SELECT 
			COUNT(*) as total_tickets,
			COALESCE(SUM(price), 0) as total_revenue,
			COALESCE(AVG(price), 0) as average_price,
			COUNT(DISTINCT match_id) as total_matches,
			COUNT(CASE WHEN status = 'sold' THEN 1 END) as sold_tickets,
			COUNT(CASE WHEN status = 'reserved' THEN 1 END) as reserved_tickets,
			COUNT(CASE WHEN status = 'cancelled' THEN 1 END) as cancelled_tickets
		FROM %s
		WHERE 1=1
	`

	var args []interface{}
	var conditions []string
	argIdx := 1

	if !filters.DateFrom.IsZero() {
		conditions = append(conditions, fmt.Sprintf(" AND purchase_date >= $%d", argIdx))
		args = append(args, filters.DateFrom)
		argIdx++
	}

	if !filters.DateTo.IsZero() {
		conditions = append(conditions, fmt.Sprintf(" AND purchase_date <= $%d", argIdx))
		args = append(args, filters.DateTo)
		argIdx++
	}

	if filters.TeamID != "" {
		conditions = append(conditions, fmt.Sprintf(" AND (home_team = $%d OR away_team = $%d)", argIdx, argIdx))
		args = append(args, filters.TeamID)
		argIdx++
	}

	if filters.CompetitionID != "" {
		conditions = append(conditions, fmt.Sprintf(" AND competition = $%d", argIdx))
		args = append(args, filters.CompetitionID)
		argIdx++
	}

	// Build final query
	for _, condition := range conditions {
		query += condition
	}

	row := r.db.QueryRowContext(ctx, r.table(query), args...)

	var totalTickets, soldTickets, reservedTickets, cancelledTickets int64
	var totalRevenue, avgPrice, totalMatches int64
	
	err := row.Scan(
		&totalTickets,
		&totalRevenue,
		&avgPrice,
		&totalMatches,
		&soldTickets,
		&reservedTickets,
		&cancelledTickets,
	)
	if err != nil {
		return nil, errors.Wrap(err, "scanning revenue report")
	}

	report := &domain.RevenueReport{
		TotalRevenue: totalRevenue,
		TicketsSold:  soldTickets,
		AveragePrice: avgPrice,
		RefundAmount: 0, // Calculate if needed
		NetRevenue:   totalRevenue, // Adjust for refunds if needed
	}

	return report, nil
}

// SearchTickets searches tickets based on criteria
func (r TicketRepository) SearchTickets(ctx context.Context, criteria domain.TicketSearchCriteria) ([]*domain.Ticket, error) {
	query := `SELECT id FROM %s WHERE 1=1`
	
	var args []interface{}
	argIdx := 1
	
	// Build query conditions
	if criteria.MatchID != "" {
		query += fmt.Sprintf(" AND match_id = $%d", argIdx)
		args = append(args, criteria.MatchID)
		argIdx++
	}
	
	if criteria.OwnerID != "" {
		query += fmt.Sprintf(" AND owner_id = $%d", argIdx)
		args = append(args, criteria.OwnerID)
		argIdx++
	}
	
	if criteria.PurchaserID != "" {
		query += fmt.Sprintf(" AND purchaser_id = $%d", argIdx)
		args = append(args, criteria.PurchaserID)
		argIdx++
	}
	
	if len(criteria.Status) > 0 {
		placeholders := make([]string, len(criteria.Status))
		for i, status := range criteria.Status {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, string(status))
			argIdx++
		}
		query += fmt.Sprintf(" AND status IN (%s)", strings.Join(placeholders, ","))
	}
	
	if len(criteria.Type) > 0 {
		placeholders := make([]string, len(criteria.Type))
		for i, ticketType := range criteria.Type {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, string(ticketType))
			argIdx++
		}
		query += fmt.Sprintf(" AND type IN (%s)", strings.Join(placeholders, ","))
	}
	
	if !criteria.DateFrom.IsZero() {
		query += fmt.Sprintf(" AND match_date >= $%d", argIdx)
		args = append(args, criteria.DateFrom)
		argIdx++
	}
	
	if !criteria.DateTo.IsZero() {
		query += fmt.Sprintf(" AND match_date <= $%d", argIdx)
		args = append(args, criteria.DateTo)
		argIdx++
	}
	
	if criteria.MinPrice > 0 {
		query += fmt.Sprintf(" AND price >= $%d", argIdx)
		args = append(args, criteria.MinPrice)
		argIdx++
	}
	
	if criteria.MaxPrice > 0 {
		query += fmt.Sprintf(" AND price <= $%d", argIdx)
		args = append(args, criteria.MaxPrice)
		argIdx++
	}
	
	if criteria.SectorID != "" {
		query += fmt.Sprintf(" AND sector_id = $%d", argIdx)
		args = append(args, criteria.SectorID)
		argIdx++
	}
	
	if criteria.Transferable != nil {
		query += fmt.Sprintf(" AND transferable = $%d", argIdx)
		args = append(args, *criteria.Transferable)
		argIdx++
	}
	
	// Add ordering
	query += " ORDER BY match_date DESC, sector_id, row_number, seat_number"
	
	// Add pagination
	if criteria.PageSize > 0 {
		query += fmt.Sprintf(" LIMIT %d", criteria.PageSize)
		if criteria.Page > 0 {
			query += fmt.Sprintf(" OFFSET %d", criteria.Page * criteria.PageSize)
		}
	}
	
	rows, err := r.db.QueryContext(ctx, r.table(query), args...)
	if err != nil {
		return nil, errors.Wrap(err, "searching tickets")
	}
	defer rows.Close()
	
	var tickets []*domain.Ticket
	for rows.Next() {
		var ticketID string
		if err := rows.Scan(&ticketID); err != nil {
			return nil, errors.Wrap(err, "scanning ticket ID")
		}
		
		ticket, err := r.Find(ctx, ticketID)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}
	
	return tickets, rows.Err()
}

// GetTicketHistory retrieves ticket history for a user
func (r TicketRepository) GetTicketHistory(ctx context.Context, filters domain.TicketHistoryFilters) (*domain.TicketHistory, error) {
	query := `
		SELECT 
			id, match_id, match_date, home_team, away_team,
			sector_id, row_number, seat_number,
			type, status, price, purchase_date
		FROM %s
		WHERE owner_id = $1
	`

	var args []interface{}
	args = append(args, filters.UserID)
	argIdx := 2

	// Add date filters if provided
	if !filters.DateFrom.IsZero() {
		query += fmt.Sprintf(" AND purchase_date >= $%d", argIdx)
		args = append(args, filters.DateFrom)
		argIdx++
	}

	if !filters.DateTo.IsZero() {
		query += fmt.Sprintf(" AND purchase_date <= $%d", argIdx)
		args = append(args, filters.DateTo)
		argIdx++
	}

	// Add status filter if provided
	if len(filters.Status) > 0 {
		placeholders := make([]string, len(filters.Status))
		for i, status := range filters.Status {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, string(status))
			argIdx++
		}
		query += fmt.Sprintf(" AND status IN (%s)", strings.Join(placeholders, ","))
	}

	// Add sorting
	if filters.SortBy != "" {
		switch filters.SortBy {
		case "date":
			query += " ORDER BY match_date DESC"
		case "purchase":
			query += " ORDER BY purchase_date DESC"
		default:
			query += " ORDER BY match_date DESC"
		}
	} else {
		query += " ORDER BY match_date DESC"
	}

	rows, err := r.db.QueryContext(ctx, r.table(query), args...)
	if err != nil {
		return nil, errors.Wrap(err, "querying ticket history")
	}
	defer rows.Close()

	history := &domain.TicketHistory{
		Tickets:    make([]*domain.TicketHistoryItem, 0),
		TotalSpent: 0,
	}

	for rows.Next() {
		item := &domain.TicketHistoryItem{}
		var purchaseDate sql.NullTime
		
		err := rows.Scan(
			&item.TicketID,
			&item.MatchID,
			&item.MatchDate,
			&item.HomeTeam,
			&item.AwayTeam,
			&item.SectorID,
			&item.RowNumber,
			&item.SeatNumber,
			&item.Type,
			&item.Status,
			&item.Price,
			&purchaseDate,
		)
		if err != nil {
			return nil, errors.Wrap(err, "scanning ticket history item")
		}

		if purchaseDate.Valid {
			item.PurchaseDate = purchaseDate.Time
		}

		history.Tickets = append(history.Tickets, item)
		history.TotalSpent += item.Price
		history.TotalCount++
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "iterating ticket history rows")
	}

	return history, nil
}

func (r TicketRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}