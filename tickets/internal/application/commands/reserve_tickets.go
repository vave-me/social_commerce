package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"

	"github.com/stackus/errors"
)

type SeatReservationRequest struct {
	SectorID   string
	RowID      string
	SeatNumber int
}

type ReserveTickets struct {
	MatchID        string
	UserID         string
	Seats          []SeatReservationRequest
	ReservationDuration time.Duration // How long to reserve the seats
}

type ReserveTicketsResult struct {
	SuccessfulReservations []SeatReservationRequest
	FailedReservations     []SeatReservationFailure
	ReservationExpiresAt   time.Time
}

type SeatReservationFailure struct {
	SectorID   string
	RowID      string
	SeatNumber int
	Error      string
}

type ReserveTicketsHandler struct {
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewReserveTicketsHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) ReserveTicketsHandler {
	return ReserveTicketsHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h ReserveTicketsHandler) ReserveTickets(ctx context.Context, cmd ReserveTickets) (*ReserveTicketsResult, error) {
	// Load the match
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return nil, err
	}

	// Validate match status
	if match.Status == domain.MatchStatusCancelled {
		return nil, domain.ErrMatchCancelled
	}

	if match.Status != domain.MatchStatusOnSale && match.Status != domain.MatchStatusPublished {
		return nil, errors.Wrap(errors.ErrBadRequest, "tickets are not available for reservation")
	}

	// Default reservation duration if not specified
	reservationDuration := cmd.ReservationDuration
	if reservationDuration == 0 {
		reservationDuration = 15 * time.Minute // Default 15 minutes
	}

	var successfulReservations []SeatReservationRequest
	var failedReservations []SeatReservationFailure
	reservationExpiresAt := time.Now().Add(reservationDuration)

	// Process each seat reservation request
	for _, seatReq := range cmd.Seats {
		// Validate sector exists
		sector := match.Sectors[seatReq.SectorID]
		if sector == nil {
			failedReservations = append(failedReservations, SeatReservationFailure{
				SectorID:   seatReq.SectorID,
				RowID:      seatReq.RowID,
				SeatNumber: seatReq.SeatNumber,
				Error:      "sector not found",
			})
			continue
		}

		// Validate row exists
		row := sector.Rows[seatReq.RowID]
		if row == nil {
			failedReservations = append(failedReservations, SeatReservationFailure{
				SectorID:   seatReq.SectorID,
				RowID:      seatReq.RowID,
				SeatNumber: seatReq.SeatNumber,
				Error:      "row not found",
			})
			continue
		}

		// Validate seat exists
		seat := row.Seats[seatReq.SeatNumber]
		if seat == nil {
			failedReservations = append(failedReservations, SeatReservationFailure{
				SectorID:   seatReq.SectorID,
				RowID:      seatReq.RowID,
				SeatNumber: seatReq.SeatNumber,
				Error:      "seat not found",
			})
			continue
		}

		// Check if seat is available
		if seat.Status != domain.SeatStatusAvailable {
			failedReservations = append(failedReservations, SeatReservationFailure{
				SectorID:   seatReq.SectorID,
				RowID:      seatReq.RowID,
				SeatNumber: seatReq.SeatNumber,
				Error:      "seat not available",
			})
			continue
		}

		// Reserve the seat using match method
		if reservationEvent, err := match.ReserveSeat(seatReq.SectorID, seatReq.RowID, seatReq.SeatNumber, reservationDuration); err != nil {
			failedReservations = append(failedReservations, SeatReservationFailure{
				SectorID:   seatReq.SectorID,
				RowID:      seatReq.RowID,
				SeatNumber: seatReq.SeatNumber,
				Error:      err.Error(),
			})
			continue
		} else {
			// Store event for publishing after save
			if reservationEvent != nil {
				// We'll publish this after saving the match
				_ = reservationEvent
			}
			successfulReservations = append(successfulReservations, seatReq)
		}
	}

	// Save the match with all reservations
	if err := h.matches.Save(ctx, match); err != nil {
		return nil, err
	}

	// Note: In a more sophisticated implementation, we'd collect and publish
	// all reservation events here. For now, the domain handles the event storage.

	return &ReserveTicketsResult{
		SuccessfulReservations: successfulReservations,
		FailedReservations:     failedReservations,
		ReservationExpiresAt:   reservationExpiresAt,
	}, nil
}