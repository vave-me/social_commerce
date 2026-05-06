package commands

import (
	"context"

	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type (
	UnpublishRecording struct {
		RecordingID string
		Reason      string
	}

	UnpublishRecordingHandler struct {
		recordings domain.RecordingRepository
		publisher  ddd.EventPublisher[ddd.Event]
	}
)

func NewUnpublishRecordingHandler(
	recordings domain.RecordingRepository,
	publisher ddd.EventPublisher[ddd.Event],
) UnpublishRecordingHandler {
	return UnpublishRecordingHandler{
		recordings: recordings,
		publisher:  publisher,
	}
}

func (h UnpublishRecordingHandler) UnpublishRecording(ctx context.Context, cmd UnpublishRecording) error {
	// Load the recording
	recording, err := h.recordings.Load(ctx, cmd.RecordingID)
	if err != nil {
		return err
	}

	// Unpublish the recording
	if err = recording.Unpublish(cmd.Reason); err != nil {
		return err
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