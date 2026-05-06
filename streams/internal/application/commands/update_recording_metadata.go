package commands

import (
	"context"
	"time"

	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type (
	UpdateRecordingMetadata struct {
		RecordingID string
		Title       *string
		Description *string
		Thumbnail   *string
		Tags        []string
		Categories  []string
		Language    *string
		Subtitles   []string
		AccessLevel *string
		Price       *float64
		ValidUntil  *time.Time
	}

	UpdateRecordingMetadataHandler struct {
		recordings domain.RecordingRepository
		publisher  ddd.EventPublisher[ddd.Event]
	}
)

func NewUpdateRecordingMetadataHandler(
	recordings domain.RecordingRepository,
	publisher ddd.EventPublisher[ddd.Event],
) UpdateRecordingMetadataHandler {
	return UpdateRecordingMetadataHandler{
		recordings: recordings,
		publisher:  publisher,
	}
}

func (h UpdateRecordingMetadataHandler) UpdateRecordingMetadata(ctx context.Context, cmd UpdateRecordingMetadata) error {
	// Load the recording
	recording, err := h.recordings.Load(ctx, cmd.RecordingID)
	if err != nil {
		return err
	}

	// Update basic metadata if provided
	if cmd.Title != nil || cmd.Description != nil || cmd.Thumbnail != nil {
		recording.UpdateMetadata(cmd.Title, cmd.Description, cmd.Thumbnail)
	}

	// Update content metadata if provided
	if cmd.Language != nil || len(cmd.Subtitles) > 0 || len(cmd.Tags) > 0 || len(cmd.Categories) > 0 {
		lang := ""
		if cmd.Language != nil {
			lang = *cmd.Language
		}
		recording.SetContentMetadata(lang, cmd.Subtitles, cmd.Tags, cmd.Categories)
	}

	// Update access level if provided
	if cmd.AccessLevel != nil || cmd.Price != nil || cmd.ValidUntil != nil {
		level := recording.AccessLevel
		if cmd.AccessLevel != nil {
			level = *cmd.AccessLevel
		}
		price := recording.Price
		if cmd.Price != nil {
			price = *cmd.Price
		}
		if err = recording.SetAccessLevel(level, price, cmd.ValidUntil); err != nil {
			return err
		}
	}

	// Save the recording
	if err = h.recordings.Save(ctx, recording); err != nil {
		return err
	}

	// Publish domain events individually
	for _, event := range recording.Events() {
		if err = h.publisher.Publish(ctx, ddd.Event(event)); err != nil {
			return err
		}
	}

	return nil
}