package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/tickets/internal/domain"
)

type PublishMatch struct {
	MatchID string
}

type PublishMatchHandler struct {
	matches   domain.MatchDomainRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewPublishMatchHandler(matches domain.MatchDomainRepository, publisher ddd.EventPublisher[ddd.Event]) PublishMatchHandler {
	return PublishMatchHandler{
		matches:   matches,
		publisher: publisher,
	}
}

func (h PublishMatchHandler) PublishMatch(ctx context.Context, cmd PublishMatch) error {
	match, err := h.matches.Load(ctx, cmd.MatchID)
	if err != nil {
		return err
	}

	event, err := match.PublishMatch()
	if err != nil {
		return err
	}

	// Save the aggregate
	if err := h.matches.Save(ctx, match); err != nil {
		return err
	}

	// Publish the domain event
	return h.publisher.Publish(ctx, event)
}