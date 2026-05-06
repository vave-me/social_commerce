package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"

	"github.com/stackus/errors"
)

type PostponeMatch struct {
	MatchID string
	NewDate time.Time
	Reason  string
}

type PostponeMatchHandler struct {
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewPostponeMatchHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) PostponeMatchHandler {
	return PostponeMatchHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h PostponeMatchHandler) PostponeMatch(ctx context.Context, cmd PostponeMatch) error {
	// Load the match
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return err
	}

	// Check if match can be postponed
	if match.Status == domain.MatchStatusCancelled {
		return domain.ErrMatchCancelled
	}

	if match.Status == domain.MatchStatusCompleted {
		return errors.Wrap(errors.ErrBadRequest, "cannot postpone completed match")
	}

	// Store old date for event
	oldDate := match.MatchDate

	// Update match date
	if dateEvent, err := match.UpdateDate(cmd.NewDate); err != nil {
		return err
	} else if dateEvent != nil {
		// Publish date update event
		if err := h.publisher.Publish(ctx, dateEvent); err != nil {
			return err
		}
	}

	// Update match status to postponed
	statusEvent, err := match.UpdateMatchStatus(domain.MatchStatusPostponed)
	if err != nil {
		return err
	}

	// Create and wrap match postponed event
	postponeEventPayload := &domain.MatchPostponed{
		MatchID:     cmd.MatchID,
		OldDate:     oldDate,
		NewDate:     cmd.NewDate,
		Reason:      cmd.Reason,
		PostponedAt: time.Now(),
	}
	postponeEvent := ddd.NewEvent(domain.MatchPostponedEvent, postponeEventPayload)

	// Save the match
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish the status update event
	if statusEvent != nil {
		if err := h.publisher.Publish(ctx, statusEvent); err != nil {
			return err
		}
	}

	// Publish the postponement event
	return h.publisher.Publish(ctx, postponeEvent)
}