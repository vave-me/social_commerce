package queries

import (
	"context"
	"time"

	"middleman/streams/internal/domain"
)

type (
	GetStreamViewers struct {
		StreamID    string
		ActiveOnly  bool
		Limit       int
		Offset      int
		FilterBy    string // "country", "device", "quality"
		FilterValue string
	}

	GetStreamViewersHandler struct {
		liveStreams domain.LiveStreamRepository
	}
)

func NewGetStreamViewersHandler(liveStreams domain.LiveStreamRepository) GetStreamViewersHandler {
	return GetStreamViewersHandler{
		liveStreams: liveStreams,
	}
}

func (h GetStreamViewersHandler) GetStreamViewers(ctx context.Context, query GetStreamViewers) ([]*domain.ViewerInfo, int64, error) {
	// Load the stream
	stream, err := h.liveStreams.Load(ctx, query.StreamID)
	if err != nil {
		return nil, 0, err
	}

	// Set defaults
	if query.Limit <= 0 {
		query.Limit = 50
	}
	if query.Limit > 1000 {
		query.Limit = 1000
	}

	// Collect viewer info
	var viewers []*domain.ViewerInfo
	for _, session := range stream.ViewerSessions {
		// Skip inactive sessions if requested
		if query.ActiveOnly && session.EndTime != nil {
			continue
		}

		// Apply filters
		if query.FilterBy != "" && query.FilterValue != "" {
			switch query.FilterBy {
			case "quality":
				if session.Quality != query.FilterValue {
					continue
				}
			case "location":
				if session.Location != query.FilterValue {
					continue
				}
			// Other filters not supported with ViewerSession struct
			}
		}

		// Create viewer info
		viewerInfo := &domain.ViewerInfo{
			SessionID:       session.SessionID,
			UserID:          session.UserID,
			StartTime:       session.StartTime,
			EndTime:         session.EndTime,
			Duration:        int(session.Duration),
			CurrentQuality:  session.Quality,
			QualityChanges:  session.QualityChanges,
			BufferingEvents: session.BufferingEvents,
			IsActive:        session.EndTime == nil,
			// ClientInfo and other fields not available in ViewerSession
		}

		viewers = append(viewers, viewerInfo)
	}

	// Apply pagination
	total := int64(len(viewers))
	start := query.Offset
	end := query.Offset + query.Limit
	
	if start > len(viewers) {
		return []*domain.ViewerInfo{}, total, nil
	}
	if end > len(viewers) {
		end = len(viewers)
	}

	return viewers[start:end], total, nil
}

func calculateSessionDuration(session domain.ViewerSession) int {
	if session.EndTime != nil {
		return int(session.EndTime.Sub(session.StartTime).Seconds())
	}
	// Session still active
	return int(time.Since(session.StartTime).Seconds())
}