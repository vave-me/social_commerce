package queries

import (
	"context"

	"middleman/streams/internal/domain"
)

type (
	GetRecording struct {
		RecordingID string
		UserID      string // For access control
	}

	GetRecordingHandler struct {
		recordings domain.RecordingRepository
	}
)

func NewGetRecordingHandler(recordings domain.RecordingRepository) GetRecordingHandler {
	return GetRecordingHandler{
		recordings: recordings,
	}
}

func (h GetRecordingHandler) GetRecording(ctx context.Context, query GetRecording) (*domain.Recording, error) {
	// Get the recording
	recording, err := h.recordings.Load(ctx, query.RecordingID)
	if err != nil {
		return nil, err
	}

	// Check access permissions
	if !recording.CanAccess(query.UserID) {
		return nil, domain.ErrAccessDenied
	}

	return recording, nil
}