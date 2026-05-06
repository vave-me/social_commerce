package grpc

import (
	"context"
	"database/sql"
	"google.golang.org/grpc"
	"middleman/internal/di"
	"middleman/streams/internal/application"
	"middleman/streams/internal/constants"
	"middleman/streams/streamspb"
)

type serverTx struct {
	c di.Container
	streamspb.UnimplementedStreamsServiceServer
}

var _ streamspb.StreamsServiceServer = (*serverTx)(nil)

func RegisterServerTx(container di.Container, registrar grpc.ServiceRegistrar) error {
	streamspb.RegisterStreamsServiceServer(registrar, serverTx{
		c: container,
	})
	return nil
}

// Stream Management

func (s serverTx) CreateStream(ctx context.Context, request *streamspb.CreateStreamRequest) (resp *streamspb.CreateStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateStream(ctx, request)
}

func (s serverTx) GetStream(ctx context.Context, request *streamspb.GetStreamRequest) (resp *streamspb.GetStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetStream(ctx, request)
}

func (s serverTx) UpdateStream(ctx context.Context, request *streamspb.UpdateStreamRequest) (resp *streamspb.UpdateStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.UpdateStream(ctx, request)
}

func (s serverTx) PublishStream(ctx context.Context, request *streamspb.PublishStreamRequest) (resp *streamspb.PublishStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.PublishStream(ctx, request)
}

func (s serverTx) ArchiveStream(ctx context.Context, request *streamspb.ArchiveStreamRequest) (resp *streamspb.ArchiveStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.ArchiveStream(ctx, request)
}

// Stream Pricing and Access

func (s serverTx) SetStreamPricing(ctx context.Context, request *streamspb.SetStreamPricingRequest) (resp *streamspb.SetStreamPricingResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.SetStreamPricing(ctx, request)
}

func (s serverTx) GrantUserAccess(ctx context.Context, request *streamspb.GrantUserAccessRequest) (resp *streamspb.GrantUserAccessResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GrantUserAccess(ctx, request)
}

func (s serverTx) RevokeUserAccess(ctx context.Context, request *streamspb.RevokeUserAccessRequest) (resp *streamspb.RevokeUserAccessResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.RevokeUserAccess(ctx, request)
}

// User Interaction

func (s serverTx) UpdateWatchProgress(ctx context.Context, request *streamspb.UpdateWatchProgressRequest) (resp *streamspb.UpdateWatchProgressResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.UpdateWatchProgress(ctx, request)
}

func (s serverTx) RateStream(ctx context.Context, request *streamspb.RateStreamRequest) (resp *streamspb.RateStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.RateStream(ctx, request)
}

// Stream Discovery

func (s serverTx) GetCatalog(ctx context.Context, request *streamspb.GetCatalogRequest) (resp *streamspb.GetCatalogResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetCatalog(ctx, request)
}

func (s serverTx) SearchStreams(ctx context.Context, request *streamspb.SearchStreamsRequest) (resp *streamspb.SearchStreamsResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.SearchStreams(ctx, request)
}

func (s serverTx) GetUserStreams(ctx context.Context, request *streamspb.GetUserStreamsRequest) (resp *streamspb.GetUserStreamsResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetUserStreams(ctx, request)
}

func (s serverTx) GetContinueWatching(ctx context.Context, request *streamspb.GetContinueWatchingRequest) (resp *streamspb.GetContinueWatchingResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetContinueWatching(ctx, request)
}

// Series Management

func (s serverTx) CreateSeries(ctx context.Context, request *streamspb.CreateSeriesRequest) (resp *streamspb.CreateSeriesResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateSeries(ctx, request)
}

func (s serverTx) GetSeries(ctx context.Context, request *streamspb.GetSeriesRequest) (resp *streamspb.GetSeriesResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetSeries(ctx, request)
}

func (s serverTx) AddSeason(ctx context.Context, request *streamspb.AddSeasonRequest) (resp *streamspb.AddSeasonResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.AddSeason(ctx, request)
}

func (s serverTx) AddEpisode(ctx context.Context, request *streamspb.AddEpisodeRequest) (resp *streamspb.AddEpisodeResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.AddEpisode(ctx, request)
}

func (s serverTx) closeTx(tx *sql.Tx, err error) error {
	if p := recover(); p != nil {
		_ = tx.Rollback()
		panic(p)
	} else if err != nil {
		_ = tx.Rollback()
		return err
	} else {
		return tx.Commit()
	}
}