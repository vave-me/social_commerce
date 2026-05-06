package commands

import (
	"context"
	"middleman/streams/internal/domain"
)

type AddSeason struct {
	SeriesID     string
	SeasonNumber int
	Title        string
	Description  string
	ThumbnailURL string
}

type AddSeasonHandler struct {
	series domain.SeriesRepository
}

func NewAddSeasonHandler(series domain.SeriesRepository) AddSeasonHandler {
	return AddSeasonHandler{
		series: series,
	}
}

func (h AddSeasonHandler) AddSeason(ctx context.Context, cmd AddSeason) error {
	series, err := h.series.Load(ctx, cmd.SeriesID)
	if err != nil {
		return err
	}

	// AddSeason returns (ddd.Event, error) but the event is nil in the stub
	_, err = series.AddSeason(
		cmd.SeasonNumber,
		cmd.Title,
		cmd.Description,
		cmd.ThumbnailURL,
	)
	if err != nil {
		return err
	}

	return h.series.Save(ctx, series)
}