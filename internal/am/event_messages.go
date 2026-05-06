package am

import (
	"context"
	"fmt"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
	"middleman/internal/ddd"
	"middleman/internal/registry"
	"time"

	"github.com/rs/zerolog"
)

type (
	EventMessage interface {
		MessageBase
		ddd.Event
	}

	IncomingEventMessage interface {
		IncomingMessageBase
		ddd.Event
	}

	EventPublisher interface {
		Publish(ctx context.Context, topicName string, event ddd.Event) error
	}

	eventPublisher struct {
		reg       registry.Registry
		publisher MessagePublisher
		logger    zerolog.Logger
	}

	eventMessage struct {
		id         string
		name       string
		payload    ddd.EventPayload
		occurredAt time.Time
		msg        IncomingMessageBase
	}
)

var _ EventMessage = (*eventMessage)(nil)
var _ EventPublisher = (*eventPublisher)(nil)

func NewEventPublisher(reg registry.Registry, msgPublisher MessagePublisher, logger zerolog.Logger, mws ...MessagePublisherMiddleware) EventPublisher {

	return eventPublisher{
		reg:       reg,
		publisher: MessagePublisherWithMiddleware(msgPublisher, mws...),
		logger:    logger,
	}
}

func (s eventPublisher) Publish(ctx context.Context, topicName string, event ddd.Event) error {

	payload, err := s.reg.Serialize(event.EventName(), event.Payload())
	if err != nil {

		return err
	}

	data, err := proto.Marshal(&EventMessageData{
		Payload:    payload,
		OccurredAt: timestamppb.New(event.OccurredAt()),
	})
	if err != nil {

		return err
	}

	err = s.publisher.Publish(ctx, topicName, message{
		id:       event.ID(),
		name:     event.EventName(),
		subject:  topicName,
		data:     data,
		metadata: event.Metadata(),
		sentAt:   time.Now(),
	})
	if err != nil {

		return err
	}

	return nil
}

func (e eventMessage) ID() string                { return e.id }
func (e eventMessage) EventName() string         { return e.name }
func (e eventMessage) Payload() ddd.EventPayload { return e.payload }
func (e eventMessage) Metadata() ddd.Metadata    { return e.msg.Metadata() }
func (e eventMessage) OccurredAt() time.Time     { return e.occurredAt }
func (e eventMessage) Subject() string           { return e.msg.Subject() }
func (e eventMessage) MessageName() string       { return e.msg.MessageName() }
func (e eventMessage) SentAt() time.Time         { return e.msg.SentAt() }
func (e eventMessage) ReceivedAt() time.Time     { return e.msg.ReceivedAt() }
func (e eventMessage) Ack() error                { return e.msg.Ack() }
func (e eventMessage) NAck() error               { return e.msg.NAck() }
func (e eventMessage) Extend() error             { return e.msg.Extend() }
func (e eventMessage) Kill() error               { return e.msg.Kill() }

type eventMsgHandler struct {
	reg     registry.Registry
	handler ddd.EventHandler[ddd.Event]
	logger  zerolog.Logger
}

func NewEventHandler(reg registry.Registry, handler ddd.EventHandler[ddd.Event], logger zerolog.Logger, mws ...MessageHandlerMiddleware) MessageHandler {

	return MessageHandlerWithMiddleware(eventMsgHandler{
		reg:     reg,
		handler: handler,
		logger:  logger,
	}, mws...)
}
func (h eventMsgHandler) HandleMessage(ctx context.Context, msg IncomingMessage) error {
	var eventData EventMessageData

	h.logger.Info().
		Str("message_name", msg.MessageName()).
		Str("message_id", msg.ID()).
		Msg("HandleMessage called")

	err := proto.Unmarshal(msg.Data(), &eventData)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to unmarshal event data")
		return err
	}

	eventName := msg.MessageName()
	h.logger.Info().
		Str("event_name", eventName).
		Int("payload_size", len(eventData.GetPayload())).
		Msg("Attempting to deserialize event")

	payload, err := h.reg.Deserialize(eventName, eventData.GetPayload())

	fmt.Println(payload)
	if err != nil {
		h.logger.Error().
			Err(err).
			Str("event_name", eventName).
			Msg("Failed to deserialize event payload")
		return err
	}

	// TODO either this should be a ddd.Event or the handler is a HandleMessage[am.EventMessage]
	eventMsg := eventMessage{
		id:         msg.ID(),
		name:       eventName,
		payload:    payload,
		occurredAt: eventData.GetOccurredAt().AsTime(),
		msg:        msg,
	}

	return h.handler.HandleEvent(ctx, eventMsg)
}
