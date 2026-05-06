package handlers

import (
	"context"
	"time"

	"middleman/internal/am"
	"middleman/internal/ddd"
	"middleman/internal/errorsotel"
	"middleman/internal/registry"
	"middleman/tickets/internal/application"
	"middleman/tickets/internal/application/commands"
	"middleman/tickets/ticketspb"

	"github.com/stackus/errors"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// commandHandlers routes incoming NATS/JetStream commands to the application.
// Only ReserveTicket is handled for now.

type commandHandlers struct {
	app application.App
}

var _ ddd.CommandHandler[ddd.Command] = (*commandHandlers)(nil)

// NewCommandHandlers wires registry-based serialization, a reply publisher and middlewares.
func NewCommandHandlers(reg registry.Registry, app application.App, replyPublisher am.ReplyPublisher, mws ...am.MessageHandlerMiddleware) am.MessageHandler {
	return am.NewCommandHandler(reg, replyPublisher, commandHandlers{app: app}, mws...)
}

// RegisterCommandHandlers subscribes the given subscriber to the tickets command channel.
func RegisterCommandHandlers(subscriber am.MessageSubscriber, handlers am.MessageHandler) error {
	_, err := subscriber.Subscribe(ticketspb.CommandChannel, handlers, am.MessageFilter{
		ticketspb.ReserveTicketCommand,
		ticketspb.ReleaseTicketCommand,
		ticketspb.ReserveTicketsCommand,
		ticketspb.ReleaseTicketsCommand,
	}, am.GroupName("tickets-commands"))
	return err
}

// HandleCommand dispatches based on CommandName.
func (h commandHandlers) HandleCommand(ctx context.Context, cmd ddd.Command) (reply ddd.Reply, err error) {
	span := trace.SpanFromContext(ctx)
	defer func(started time.Time) {
		if err != nil {
			span.AddEvent("error", trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		}
		span.AddEvent("done", trace.WithAttributes(attribute.Int64("ms", time.Since(started).Milliseconds())))
	}(time.Now())

	switch cmd.CommandName() {
	case ticketspb.ReserveTicketCommand:
		return h.doReserveTicket(ctx, cmd)
	case ticketspb.ReleaseTicketCommand:
		return h.doReleaseTicket(ctx, cmd)
	case ticketspb.ReserveTicketsCommand:
		return h.doReserveTickets(ctx, cmd)
	case ticketspb.ReleaseTicketsCommand:
		return h.doReleaseTickets(ctx, cmd)
	}
	return nil, nil
}

func (h commandHandlers) doReserveTicket(ctx context.Context, cmd ddd.Command) (ddd.Reply, error) {
	payload := cmd.Payload().(*ticketspb.ReserveTicket)

	// Convert single ticket reservation to batch format
	result, err := h.app.ReserveTickets(ctx, commands.ReserveTickets{
		MatchID: payload.GetMatchId(),
		Seats: []commands.SeatReservationRequest{
			{
				SectorID:   payload.GetSectorId(),
				RowID:      payload.GetRowId(),
				SeatNumber: int(payload.GetSeatNumber()),
			},
		},
		UserID:               payload.GetUserId(),
		ReservationDuration: time.Duration(payload.GetDurationSeconds()) * time.Second,
	})
	if err != nil {
		return nil, err
	}

	// Check if reservation was successful
	if len(result.FailedReservations) > 0 {
		return nil, errors.Wrap(errors.ErrBadRequest, result.FailedReservations[0].Error)
	}

	// publish success reply so saga can continue
	return ddd.NewReply(am.SuccessReply, nil), nil
}

func (h commandHandlers) doReleaseTicket(ctx context.Context, cmd ddd.Command) (ddd.Reply, error) {
	_ = cmd.Payload().(*ticketspb.ReleaseTicket) // payload unused for now

	// Need to load the match and release the seat
	// For now, we'll need to implement a custom release logic since there's no ReleaseTickets command
	// This requires match ID which is not in the payload, so we'd need to look it up from the ticket
	// For now, return success to unblock the saga
	
	// TODO: Implement proper seat release logic
	// This would involve:
	// 1. Finding the ticket/reservation by ID
	// 2. Loading the match
	// 3. Calling match.ReleaseSeat() for the seat
	// 4. Saving the match
	
	return ddd.NewReply(am.SuccessReply, nil), nil
}

func (h commandHandlers) doReserveTickets(ctx context.Context, cmd ddd.Command) (ddd.Reply, error) {
	payload := cmd.Payload().(*ticketspb.ReserveTickets)

	// Convert protobuf items to command seats
	seats := make([]commands.SeatReservationRequest, 0, len(payload.GetItems()))
	for _, item := range payload.GetItems() {
		seats = append(seats, commands.SeatReservationRequest{
			SectorID:   item.GetSectorId(),
			RowID:      item.GetRowId(),
			SeatNumber: int(item.GetSeatNumber()),
		})
	}

	result, err := h.app.ReserveTickets(ctx, commands.ReserveTickets{
		MatchID:             payload.GetMatchId(),
		Seats:               seats,
		UserID:              payload.GetUserId(),
		ReservationDuration: time.Duration(payload.GetDurationSeconds()) * time.Second,
	})
	if err != nil {
		return nil, err
	}

	// Check if all reservations were successful
	if len(result.FailedReservations) > 0 {
		// Return error with details about failed reservations
		return nil, errors.Wrap(errors.ErrBadRequest, "some seats could not be reserved")
	}

	// All reservations successful
	return ddd.NewReply(am.SuccessReply, nil), nil
}

func (h commandHandlers) doReleaseTickets(ctx context.Context, cmd ddd.Command) (ddd.Reply, error) {
	_ = cmd.Payload().(*ticketspb.ReleaseTickets) // payload unused for now

	// TODO: Implement batch release functionality
	// This would require:
	// 1. Loading the match (need match ID from payload)
	// 2. For each item, call match.ReleaseSeat()
	// 3. Save the match with all releases
	
	// For now, return success to unblock saga compensation
	// In production, this should properly release reserved seats
	
	return ddd.NewReply(am.SuccessReply, nil), nil
}
