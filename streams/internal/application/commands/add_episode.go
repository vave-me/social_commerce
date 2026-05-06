package commands

import (
	"context"
	"middleman/streams/internal/domain"
	"time"
)

type AddEpisode struct {
	SeriesID      string
	SeasonNumber  int
	EpisodeNumber int
	StreamID      string
	Title         string
	Duration      int64
	AirDate       time.Time
}

type AddEpisodeHandler struct {
	series domain.SeriesRepository
}

func NewAddEpisodeHandler(series domain.SeriesRepository) AddEpisodeHandler {
	return AddEpisodeHandler{
		series: series,
	}
}

func (h AddEpisodeHandler) AddEpisode(ctx context.Context, cmd AddEpisode) error {
	series, err := h.series.Load(ctx, cmd.SeriesID)
	if err != nil {
		return err
	}

	// AddEpisode returns (ddd.Event, error) but the event is nil in the stub
	_, err = series.AddEpisode(
		cmd.SeasonNumber,
		cmd.EpisodeNumber,
		cmd.StreamID,
		cmd.Title,
		cmd.Duration,
		cmd.AirDate,
	)
	if err != nil {
		return err
	}

	return h.series.Save(ctx, series)
}