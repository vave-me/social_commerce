package commands

import (
	"context"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type SetStreamPricing struct {
	StreamID       string
	RentalPrice    int64
	RentalDuration int64 // in hours
	PurchasePrice  int64
	PPVPrice       int64
}

type SetStreamPricingHandler struct {
	streams   domain.StreamRepository
	publisher ddd.EventPublisher[ddd.Event]
}

func NewSetStreamPricingHandler(
	streams domain.StreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) SetStreamPricingHandler {
	return SetStreamPricingHandler{
		streams:   streams,
		publisher: publisher,
	}
}

func (h SetStreamPricingHandler) SetStreamPricing(ctx context.Context, cmd SetStreamPricing) error {
	stream, err := h.streams.Load(ctx, cmd.StreamID)
	if err != nil {
		return err
	}

	// The SetPricing method only takes rental and purchase prices
	event, err := stream.SetPricing(
		cmd.RentalPrice,
		cmd.PurchasePrice,
	)
	if err != nil {
		return err
	}

	if err = h.streams.Save(ctx, stream); err != nil {
		return err
	}

	if err = h.publisher.Publish(ctx, event); err != nil {
		return err
	}

	return nil
}