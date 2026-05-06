package commands

import (
	"context"
	"middleman/streams/internal/domain"
)

type CreateSeries struct {
	SeriesID     string
	Title        string
	Description  string
	ThumbnailURL string
	Genre        []string
	Studio       string
}

type CreateSeriesHandler struct {
	series domain.SeriesRepository
}

func NewCreateSeriesHandler(series domain.SeriesRepository) CreateSeriesHandler {
	return CreateSeriesHandler{
		series: series,
	}
}

func (h CreateSeriesHandler) CreateSeries(ctx context.Context, cmd CreateSeries) error {
	series := domain.NewSeries(cmd.SeriesID)

	_, err := series.InitSeries(
		cmd.Title,
		cmd.Description,
		cmd.ThumbnailURL,
		cmd.Genre,
		cmd.Studio,
	)
	if err != nil {
		return err
	}

	return h.series.Save(ctx, series)
}