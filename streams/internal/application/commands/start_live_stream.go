package commands

import (
	"context"
	
	"github.com/stackus/errors"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type StartLiveStream struct {
	StreamID        string
	IngestProtocol  domain.StreamingProtocol
	IngestURL       string
	BackupIngestURL string
	StreamKey       string
}

type StartLiveStreamHandler struct {
	liveStreams     domain.LiveStreamRepository
	publisher       ddd.EventPublisher[ddd.Event]
}

func NewStartLiveStreamHandler(
	liveStreams domain.LiveStreamRepository,
	publisher ddd.EventPublisher[ddd.Event],
) StartLiveStreamHandler {
	return StartLiveStreamHandler{
		liveStreams:     liveStreams,
		publisher:       publisher,
	}
}

func (h StartLiveStreamHandler) StartLiveStream(ctx context.Context, cmd StartLiveStream) error {
	// Start tracing span
	tracer := otel.Tracer("streams/commands")
	ctx, span := tracer.Start(ctx, "StartLiveStream",
		trace.WithAttributes(
			attribute.String("stream.id", cmd.StreamID),
			attribute.String("stream.key", cmd.StreamKey),
			attribute.String("ingest.protocol", string(cmd.IngestProtocol)),
		),
	)
	defer span.End()
	
	// Check context cancellation at the start
	if err := ctx.Err(); err != nil {
		span.RecordError(err)
		return err
	}
	
	stream, err := h.liveStreams.Load(ctx, cmd.StreamID)
	if err != nil {
		span.RecordError(err)
		return errors.Wrap(err, "loading live stream")
	}

	// Set ingestion configuration
	span.AddEvent("Setting ingestion config")
	if _, err := stream.SetIngestionConfig(
		cmd.IngestProtocol,
		cmd.IngestURL,
		cmd.BackupIngestURL,
		cmd.StreamKey,
	); err != nil {
		span.RecordError(err)
		return err
	}

	// Check context before starting the stream
	if err := ctx.Err(); err != nil {
		span.RecordError(err)
		return err
	}

	// Start the stream
	span.AddEvent("Starting stream")
	if _, err := stream.StartStream(); err != nil {
		span.RecordError(err)
		return err
	}

	// Note: Actual streaming infrastructure would be handled by external service
	// This is just the domain logic for starting a stream

	if err := h.liveStreams.Save(ctx, stream); err != nil {
		span.RecordError(err)
		return errors.Wrap(err, "saving live stream")
	}

	// Publish domain events
	span.AddEvent("Publishing domain events")
	for _, event := range stream.Events() {
		if err := h.publisher.Publish(ctx, event); err != nil {
			span.RecordError(err)
			return errors.Wrap(err, "publishing domain event")
		}
	}

	return nil
}