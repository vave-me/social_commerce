package queries

import (
	"context"
	"fmt"

	"middleman/streams/internal/domain"
)

type (
	ValidateStreamKey struct {
		StreamKey string
	}

	ValidateStreamKeyResult struct {
		Valid    bool
		StreamID string
		UserID   string
		Status   string
	}

	ValidateStreamKeyHandler struct {
		sessionRepo domain.StreamSessionRepository
	}
)

func NewValidateStreamKeyHandler(sessionRepo domain.StreamSessionRepository) ValidateStreamKeyHandler {
	return ValidateStreamKeyHandler{
		sessionRepo: sessionRepo,
	}
}

func (h ValidateStreamKeyHandler) ValidateStreamKey(ctx context.Context, query ValidateStreamKey) (*ValidateStreamKeyResult, error) {
	validation, err := h.sessionRepo.ValidateStreamKey(ctx, query.StreamKey)
	if err != nil {
		return nil, fmt.Errorf("failed to validate stream key: %w", err)
	}

	return &ValidateStreamKeyResult{
		Valid:    validation.Valid,
		StreamID: validation.StreamID,
		UserID:   validation.UserID,
		Status:   validation.Status,
	}, nil
}