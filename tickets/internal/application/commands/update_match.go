package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
	"time"
)

type (
	UpdateMatch struct {
		ID        string
		MatchDate time.Time
		Referee   string
		Officials []string
	}

	UpdateMatchHandler struct {
		matches   domain.MatchDomainRepository
		publisher ddd.EventPublisher[ddd.Event]
	}
)

func NewUpdateMatchHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) UpdateMatchHandler {
	return UpdateMatchHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h UpdateMatchHandler) UpdateMatch(ctx context.Context, cmd UpdateMatch) error {
	match, err := h.matches.Load(ctx, cmd.ID)
	if err != nil {
		return err
	}

	// Update match details and collect events
	var events []ddd.Event
	
	if !cmd.MatchDate.IsZero() {
		if event, err := match.UpdateDate(cmd.MatchDate); err != nil {
			return err
		} else if event != nil {
			events = append(events, event)
		}
	}

	if cmd.Referee != "" {
		if event, err := match.SetReferee(cmd.Referee); err != nil {
			return err
		} else if event != nil {
			events = append(events, event)
		}
	}

	if len(cmd.Officials) > 0 {
		if event, err := match.SetOfficials(cmd.Officials); err != nil {
			return err
		} else if event != nil {
			events = append(events, event)
		}
	}

	// Save the aggregate
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish all generated events
	for _, event := range events {
		if err := h.publisher.Publish(ctx, event); err != nil {
			return err
		}
	}

	return nil
}