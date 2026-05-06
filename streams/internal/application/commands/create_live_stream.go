package commands

import (
	"context"
	"time"
	
	"github.com/stackus/errors"
	"middleman/internal/ddd"
	"middleman/streams/internal/domain"
)

type CreateLiveStream struct {
	ID                 string
	UserID             string
	Title              string
	Description        string
	EventType          string
	HomeTeam           string
	AwayTeam           string
	Competition        string
	Season             string
	MatchDay           int
	Stadium            string
	ScheduledStartTime time.Time
	ScheduledEndTime   time.Time
}

type CreateLiveStreamHandler struct {
	liveStreams  domain.LiveStreamRepository
	liveCatalog  domain.LiveStreamCatalogRepository
	publisher    ddd.EventPublisher[ddd.Event]
}

func NewCreateLiveStreamHandler(
	liveStreams domain.LiveStreamRepository,
	liveCatalog domain.LiveStreamCatalogRepository,
	publisher ddd.EventPublisher[ddd.Event],
) CreateLiveStreamHandler {
	return CreateLiveStreamHandler{
		liveStreams: liveStreams,
		liveCatalog: liveCatalog,
		publisher:   publisher,
	}
}

func (h CreateLiveStreamHandler) CreateLiveStream(ctx context.Context, cmd CreateLiveStream) error {
	stream, err := h.liveStreams.Load(ctx, cmd.ID)
	if err != nil {
		return errors.Wrap(err, "error loading live stream")
	}

	event, err := stream.InitLiveStream(
		cmd.UserID,
		cmd.Title,
		cmd.Description,
		cmd.EventType,
		cmd.HomeTeam,
		cmd.AwayTeam,
		cmd.Competition,
		cmd.Season,
		cmd.MatchDay,
		cmd.Stadium,
		cmd.ScheduledStartTime,
		cmd.ScheduledEndTime,
	)
	if err != nil {
		return errors.Wrap(err, "initializing live stream")
	}

	err = h.liveStreams.Save(ctx, stream)
	if err != nil {
		return errors.Wrap(err, "error saving live stream")
	}

	// Following the products pattern exactly - single return statement
	return errors.Wrap(h.publisher.Publish(ctx, event), "publishing domain event")
}