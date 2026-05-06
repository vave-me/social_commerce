package grpc

import (
	"context"
	"database/sql"
	"middleman/internal/di"
	"middleman/streams/internal/application"
	"middleman/streams/internal/constants"
	"middleman/streams/streamspb"
)

// Live Streaming methods for serverTx

func (s serverTx) CreateLiveStream(ctx context.Context, request *streamspb.CreateLiveStreamRequest) (resp *streamspb.CreateLiveStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateLiveStream(ctx, request)
}

func (s serverTx) StartLiveStream(ctx context.Context, request *streamspb.StartLiveStreamRequest) (resp *streamspb.StartLiveStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.StartLiveStream(ctx, request)
}

func (s serverTx) StopLiveStream(ctx context.Context, request *streamspb.StopLiveStreamRequest) (resp *streamspb.StopLiveStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.StopLiveStream(ctx, request)
}

func (s serverTx) GetLiveStream(ctx context.Context, request *streamspb.GetLiveStreamRequest) (resp *streamspb.GetLiveStreamResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetLiveStream(ctx, request)
}

func (s serverTx) GetActiveLiveStreams(ctx context.Context, request *streamspb.GetActiveLiveStreamsRequest) (resp *streamspb.GetActiveLiveStreamsResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetActiveLiveStreams(ctx, request)
}

// Stream Session Management

func (s serverTx) CreateStreamSession(ctx context.Context, request *streamspb.CreateStreamSessionRequest) (resp *streamspb.CreateStreamSessionResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateStreamSession(ctx, request)
}

func (s serverTx) ValidateStreamKey(ctx context.Context, request *streamspb.ValidateStreamKeyRequest) (resp *streamspb.ValidateStreamKeyResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.ValidateStreamKey(ctx, request)
}

func (s serverTx) EndStreamSession(ctx context.Context, request *streamspb.EndStreamSessionRequest) (resp *streamspb.EndStreamSessionResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.EndStreamSession(ctx, request)
}

// HLS Streaming is handled via HTTP endpoints, not gRPC

func (s serverTx) RecordViewerMetrics(ctx context.Context, request *streamspb.RecordViewerMetricsRequest) (resp *streamspb.RecordViewerMetricsResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.RecordViewerMetrics(ctx, request)
}

// Recording Management

func (s serverTx) CreateRecording(ctx context.Context, request *streamspb.CreateRecordingRequest) (resp *streamspb.CreateRecordingResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.CreateRecording(ctx, request)
}

func (s serverTx) GetRecording(ctx context.Context, request *streamspb.GetRecordingRequest) (resp *streamspb.GetRecordingResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.GetRecording(ctx, request)
}

func (s serverTx) PublishRecording(ctx context.Context, request *streamspb.PublishRecordingRequest) (resp *streamspb.PublishRecordingResponse, err error) {
	ctx = s.c.Scoped(ctx)
	defer func(tx *sql.Tx) {
		err = s.closeTx(tx, err)
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))

	next := server{app: di.Get(ctx, constants.ApplicationKey).(application.App)}
	return next.PublishRecording(ctx, request)
}