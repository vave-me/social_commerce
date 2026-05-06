package grpc_test

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"middleman/streams/internal/application"
	"middleman/streams/internal/application/commands"
	"middleman/streams/internal/application/queries"
	"middleman/streams/internal/domain"
	"middleman/streams/internal/grpc"
	"middleman/streams/streamspb"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func init() {
	lis = bufconn.Listen(bufSize)
}

func bufDialer(context.Context, string) (net.Conn, error) {
	return lis.Dial()
}

// MockApp is a mock implementation of the application.App interface
type MockApp struct {
	mock.Mock
	application.App
}

func TestCreateStream(t *testing.T) {
	// Setup
	mockApp := new(MockApp)
	s := grpc.NewServer()
	grpc.RegisterServer(mockApp, s)
	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// Create client
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(bufDialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	assert.NoError(t, err)
	defer conn.Close()

	client := streamspb.NewStreamsServiceClient(conn)

	// Test CreateStream
	t.Run("CreateStream_Success", func(t *testing.T) {
		req := &streamspb.CreateStreamRequest{
			Title:       "Test Stream",
			Description: "Test Description",
			StreamType:  streamspb.StreamType_STREAM_TYPE_MOVIE,
			StreamUrl:   "https://example.com/stream.m3u8",
		}

		mockApp.On("CreateStream", mock.Anything, mock.Anything).Return(nil).Once()

		resp, err := client.CreateStream(ctx, req)
		assert.NoError(t, err)
		assert.NotEmpty(t, resp.StreamId)
		mockApp.AssertExpectations(t)
	})
}

func TestGetStream(t *testing.T) {
	// Setup
	mockApp := new(MockApp)
	s := grpc.NewServer()
	grpc.RegisterServer(mockApp, s)
	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// Create client
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(bufDialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	assert.NoError(t, err)
	defer conn.Close()

	client := streamspb.NewStreamsServiceClient(conn)

	t.Run("GetStream_Success", func(t *testing.T) {
		streamID := "test-stream-id"
		mockStream := &domain.CatalogStream{
			ID:          streamID,
			Name:        "Test Stream",
			Description: "Test Description",
			StreamType:  "MOVIE",
			Status:      "PUBLISHED",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		mockApp.On("GetStream", mock.Anything, mock.Anything).Return(mockStream, nil).Once()

		req := &streamspb.GetStreamRequest{
			StreamId: streamID,
		}

		resp, err := client.GetStream(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, resp.Stream)
		assert.Equal(t, streamID, resp.Stream.Id)
		assert.Equal(t, "Test Stream", resp.Stream.Title)
		mockApp.AssertExpectations(t)
	})

	t.Run("GetStream_NotFound", func(t *testing.T) {
		mockApp.On("GetStream", mock.Anything, mock.Anything).Return(nil, domain.ErrStreamNotFound).Once()

		req := &streamspb.GetStreamRequest{
			StreamId: "non-existent",
		}

		_, err := client.GetStream(ctx, req)
		assert.Error(t, err)
		mockApp.AssertExpectations(t)
	})
}

func TestLiveStreamingRPCs(t *testing.T) {
	// Setup
	mockApp := new(MockApp)
	s := grpc.NewServer()
	grpc.RegisterServer(mockApp, s)
	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// Create client
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(bufDialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	assert.NoError(t, err)
	defer conn.Close()

	client := streamspb.NewStreamsServiceClient(conn)

	t.Run("CreateLiveStream_Success", func(t *testing.T) {
		req := &streamspb.CreateLiveStreamRequest{
			Title:       "Live Stream Test",
			Description: "Testing live stream",
			UserId:      "user-123",
		}

		resp, err := client.CreateLiveStream(ctx, req)
		assert.NoError(t, err)
		assert.NotEmpty(t, resp.LiveStreamId)
		assert.NotEmpty(t, resp.StreamKey)
		assert.Equal(t, "rtmp://localhost:1935/live", resp.RtmpUrl)
	})

	t.Run("StartLiveStream_Success", func(t *testing.T) {
		req := &streamspb.StartLiveStreamRequest{
			LiveStreamId: "live-stream-123",
			StreamKey:    "test-key",
		}

		resp, err := client.StartLiveStream(ctx, req)
		assert.NoError(t, err)
		assert.True(t, resp.Success)
		assert.NotEmpty(t, resp.SessionId)
		assert.Contains(t, resp.HlsUrl, "/hls/live/")
	})

	// HLS endpoints are now handled via HTTP, not gRPC
	// See internal/rest/streaming_routes.go for HLS implementation
}

func TestStreamSessionManagement(t *testing.T) {
	// Setup
	mockApp := new(MockApp)
	s := grpc.NewServer()
	grpc.RegisterServer(mockApp, s)
	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// Create client
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(bufDialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	assert.NoError(t, err)
	defer conn.Close()

	client := streamspb.NewStreamsServiceClient(conn)

	t.Run("CreateStreamSession_Success", func(t *testing.T) {
		req := &streamspb.CreateStreamSessionRequest{
			StreamId:   "stream-123",
			UserId:     "user-456",
			StreamType: "live",
		}

		resp, err := client.CreateStreamSession(ctx, req)
		assert.NoError(t, err)
		assert.NotEmpty(t, resp.SessionId)
		assert.NotEmpty(t, resp.StreamKey)
		assert.NotNil(t, resp.ExpiresAt)
	})

	t.Run("ValidateStreamKey_Invalid", func(t *testing.T) {
		req := &streamspb.ValidateStreamKeyRequest{
			StreamKey: "invalid-key",
		}

		resp, err := client.ValidateStreamKey(ctx, req)
		assert.NoError(t, err)
		assert.False(t, resp.Valid)
	})

	t.Run("EndStreamSession_Success", func(t *testing.T) {
		req := &streamspb.EndStreamSessionRequest{
			SessionId: "session-123",
		}

		resp, err := client.EndStreamSession(ctx, req)
		assert.NoError(t, err)
		assert.True(t, resp.Success)
	})
}

func TestRecordingManagement(t *testing.T) {
	// Setup
	mockApp := new(MockApp)
	s := grpc.NewServer()
	grpc.RegisterServer(mockApp, s)
	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// Create client
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(bufDialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	assert.NoError(t, err)
	defer conn.Close()

	client := streamspb.NewStreamsServiceClient(conn)

	t.Run("CreateRecording_Success", func(t *testing.T) {
		req := &streamspb.CreateRecordingRequest{
			LiveStreamId: "live-123",
			SessionId:    "session-456",
			Title:        "Recording Test",
			Description:  "Test recording",
		}

		resp, err := client.CreateRecording(ctx, req)
		assert.NoError(t, err)
		assert.NotEmpty(t, resp.RecordingId)
	})

	t.Run("GetRecording_NotFound", func(t *testing.T) {
		req := &streamspb.GetRecordingRequest{
			RecordingId: "non-existent",
		}

		resp, err := client.GetRecording(ctx, req)
		assert.NoError(t, err)
		assert.Nil(t, resp.Recording)
	})

	t.Run("PublishRecording_Success", func(t *testing.T) {
		req := &streamspb.PublishRecordingRequest{
			RecordingId: "recording-123",
			StreamId:    "stream-456",
		}

		resp, err := client.PublishRecording(ctx, req)
		assert.NoError(t, err)
		assert.True(t, resp.Success)
	})
}

func TestRecordViewerMetrics(t *testing.T) {
	// Setup
	mockApp := new(MockApp)
	s := grpc.NewServer()
	grpc.RegisterServer(mockApp, s)
	go func() {
		if err := s.Serve(lis); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// Create client
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(bufDialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	assert.NoError(t, err)
	defer conn.Close()

	client := streamspb.NewStreamsServiceClient(conn)

	t.Run("RecordViewerMetrics_Success", func(t *testing.T) {
		req := &streamspb.RecordViewerMetricsRequest{
			StreamId:       "stream-123",
			SessionId:      "session-456",
			UserId:         "user-789",
			WatchTime:      120,
			BufferEvents:   2,
			QualityLevel:   "720p",
			AverageBitrate: 2500.0,
		}

		resp, err := client.RecordViewerMetrics(ctx, req)
		assert.NoError(t, err)
		assert.True(t, resp.Success)
	})
}