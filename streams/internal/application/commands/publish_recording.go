package commands

import (
	"context"
	"time"

	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type (
	PublishRecording struct {
		RecordingID  string
		StreamID     string
		Title        string
		Description  string
		Thumbnail    string
		Tags         []string
		Categories   []string
		Duration     int // seconds
		FileSize     int64
		VideoCodec   string
		AudioCodec   string
		Resolution   string
		Bitrate      int
		Language     string
		Subtitles    []string
		AccessLevel  string // "public", "private", "premium"
		Price        float64
		ValidUntil   *time.Time
	}

	PublishRecordingHandler struct {
		recordings domain.RecordingRepository
		publisher  ddd.EventPublisher[ddd.Event]
	}
)

func NewPublishRecordingHandler(
	recordings domain.RecordingRepository,
	publisher ddd.EventPublisher[ddd.Event],
) PublishRecordingHandler {
	return PublishRecordingHandler{
		recordings: recordings,
		publisher:  publisher,
	}
}

func (h PublishRecordingHandler) PublishRecording(ctx context.Context, cmd PublishRecording) error {
	// Create new recording
	recording, err := domain.NewRecording(
		cmd.RecordingID,
		cmd.StreamID,
		cmd.Title,
		cmd.Description,
		cmd.Duration,
		cmd.FileSize,
	)
	if err != nil {
		return err
	}

	// Set metadata
	recording.SetVideoMetadata(cmd.VideoCodec, cmd.AudioCodec, cmd.Resolution, cmd.Bitrate)
	recording.SetContentMetadata(cmd.Language, cmd.Subtitles, cmd.Tags, cmd.Categories)
	
	// Set access and pricing
	if err = recording.SetAccessLevel(cmd.AccessLevel, cmd.Price, cmd.ValidUntil); err != nil {
		return err
	}

	// Publish the recording
	if err = recording.Publish(); err != nil {
		return err
	}

	// Save the recording
	if err = h.recordings.Save(ctx, recording); err != nil {
		return err
	}

	// Publish domain events
	for _, event := range recording.Events() {
		if err = h.publisher.Publish(ctx, event); err != nil {
			return err
		}
	}

	return nil
}