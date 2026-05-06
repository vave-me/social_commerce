package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"

	"github.com/stackus/errors"
)

type CancelMatch struct {
	MatchID string
	Reason  string
}

type CancelMatchHandler struct {
	matches   domain.MatchDomainRepository
	tickets   domain.TicketDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewCancelMatchHandler(
	matches domain.MatchDomainRepository,
	tickets domain.TicketDomainRepository,
	publisher ddd.EventPublisher[ddd.Event],
) CancelMatchHandler {
	return CancelMatchHandler{
		matches:   matches,
		tickets:   tickets,
		publisher: publisher,
	}
}

func (h CancelMatchHandler) CancelMatch(ctx context.Context, cmd CancelMatch) (int32, error) {
	// Load the match
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return 0, err
	}

	// Check if match can be cancelled
	if match.Status == domain.MatchStatusCancelled {
		return 0, domain.ErrMatchCancelled
	}

	if match.Status == domain.MatchStatusCompleted {
		return 0, errors.Wrap(errors.ErrBadRequest, "cannot cancel completed match")
	}

	// Update match status to cancelled
	event, err := match.UpdateMatchStatus(domain.MatchStatusCancelled)
	if err != nil {
		return 0, err
	}

	// Create match cancelled event
	cancelEventPayload := &domain.MatchCancelled{
		MatchID:     cmd.MatchID,
		Reason:      cmd.Reason,
		CancelledAt: time.Now(),
	}
	cancelEvent := ddd.NewEvent(domain.MatchCancelledEvent, cancelEventPayload)

	// Save the match
	if err := h.matches.Save(ctx, match); err != nil {
		return 0, err
	}

	// Publish the status update event
	if event != nil {
		if err := h.publisher.Publish(ctx, event); err != nil {
			return 0, err
		}
	}

	// Publish the cancellation event
	if err := h.publisher.Publish(ctx, cancelEvent); err != nil {
		return 0, err
	}

	// Return affected tickets count as int32
	return int32(match.SoldTickets), nil
}