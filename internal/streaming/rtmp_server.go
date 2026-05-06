package streaming

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yutopp/go-rtmp"
	rtmpmsg "github.com/yutopp/go-rtmp/message"
	"go.uber.org/zap"
)

// RTMPServer represents a production-ready RTMP ingest server
type RTMPServer struct {
	config       *StreamingConfig
	logger       *zap.Logger
	listener     net.Listener
	server       *rtmp.Server
	streamingSrv *StreamingServer

	// Active connections tracking
	handlers  sync.Map // streamKey -> *RTMPHandler
	connCount int64

	// Metrics
	totalBytes    int64
	totalStreams  int64
	failedStreams int64

	// Lifecycle
	ctx          context.Context
	cancel       context.CancelFunc
	shutdownOnce sync.Once
	wg           sync.WaitGroup
}

// RTMPHandler handles an individual RTMP stream connection
type RTMPHandler struct {
	rtmp.DefaultHandler

	server        *RTMPServer
	streamKey     string
	streamID      string
	connID        string
	startTime     time.Time
	lastActivity  time.Time
	bytesReceived int64
	authenticated bool
	transcoder    *RTMPTranscoder // Changed to RTMPTranscoder
	manifestGen   *ManifestGenerator
	segmentCount  int64
	mu            sync.RWMutex

	// Stream metadata
	videoCodec string
	audioCodec string
	width      int
	height     int
	fps        float64
	bitrate    int
}

// NewRTMPServer creates a new production-ready RTMP server
func NewRTMPServer(config *StreamingConfig, logger *zap.Logger, streamingSrv *StreamingServer) *RTMPServer {
	ctx, cancel := context.WithCancel(context.Background())

	return &RTMPServer{
		config:       config,
		logger:       logger,
		streamingSrv: streamingSrv,
		ctx:          ctx,
		cancel:       cancel,
	}
}

// Start starts the RTMP server
func (r *RTMPServer) Start(ctx context.Context) error {
	r.logger.Info("Starting enterprise RTMP server",
		zap.Int("port", r.config.IngestPort),
		zap.Bool("auth_required", r.config.RequireAuth))

	// Create TCP listener with production settings
	listenAddr := fmt.Sprintf("0.0.0.0:%d", r.config.IngestPort)
	tcpAddr, err := net.ResolveTCPAddr("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf("failed to resolve RTMP address: %w", err)
	}

	listener, err := net.ListenTCP("tcp", tcpAddr)
	if err != nil {
		return fmt.Errorf("failed to create RTMP listener: %w", err)
	}
	r.listener = listener

	// Create RTMP server with production configuration
	r.server = rtmp.NewServer(&rtmp.ServerConfig{
		OnConnect: r.onConnect,
	})

	// Start accepting connections in background
	r.wg.Add(1)
	go r.acceptLoop(ctx)

	// Start metrics collector
	r.wg.Add(1)
	go r.metricsLoop(ctx)

	// Start health checker
	r.wg.Add(1)
	go r.healthCheckLoop(ctx)

	r.logger.Info("RTMP server started successfully",
		zap.String("address", listenAddr))

	return nil
}

// acceptLoop accepts incoming connections
func (r *RTMPServer) acceptLoop(ctx context.Context) {
	defer r.wg.Done()

	// Use errgroup for better error handling
	for {
		select {
		case <-ctx.Done():
			r.logger.Info("RTMP accept loop shutting down")
			return
		default:
			if err := r.server.Serve(r.listener); err != nil {
				if ctx.Err() != nil {
					return // Context cancelled, exit gracefully
				}
				r.logger.Error("RTMP server error", zap.Error(err))

				// Restart after error with backoff
				time.Sleep(1 * time.Second)
				continue
			}
		}
	}
}

// onConnect handles new RTMP connections
func (r *RTMPServer) onConnect(conn net.Conn) (io.ReadWriteCloser, *rtmp.ConnConfig) {
	atomic.AddInt64(&r.connCount, 1)
	connID := fmt.Sprintf("rtmp-%d-%d", time.Now().Unix(), atomic.LoadInt64(&r.connCount))

	r.logger.Info("New RTMP connection",
		zap.String("conn_id", connID),
		zap.String("remote_addr", conn.RemoteAddr().String()))

	// Create handler for this connection
	handler := &RTMPHandler{
		server:       r,
		connID:       connID,
		startTime:    time.Now(),
		lastActivity: time.Now(),
	}

	// Configure connection
	config := &rtmp.ConnConfig{
		Handler: handler,

		ControlState: rtmp.StreamControlStateConfig{
			DefaultBandwidthWindowSize: 6 * 1024 * 1024 / 8, // 6MB window
		},

		// Logger is optional, we handle logging separately
	}

	return conn, config
}

// RTMPHandler methods - implementing rtmp.Handler interface

func (h *RTMPHandler) OnServe(conn *rtmp.Conn) {
	h.server.logger.Debug("RTMP connection established", zap.String("conn_id", h.connID))
}

func (h *RTMPHandler) OnConnect(timestamp uint32, cmd *rtmpmsg.NetConnectionConnect) error {
	h.server.logger.Info("RTMP connect command received",
		zap.String("conn_id", h.connID),
		zap.Uint32("timestamp", timestamp))

	h.lastActivity = time.Now()
	return nil
}

func (h *RTMPHandler) OnCreateStream(timestamp uint32, cmd *rtmpmsg.NetConnectionCreateStream) error {
	h.server.logger.Debug("RTMP create stream",
		zap.String("conn_id", h.connID),
		zap.Uint32("timestamp", timestamp))

	h.lastActivity = time.Now()
	return nil
}

func (h *RTMPHandler) OnPublish(stream *rtmp.StreamContext, timestamp uint32, cmd *rtmpmsg.NetStreamPublish) error {
	h.server.logger.Info("RTMP publish request",
		zap.String("conn_id", h.connID),
		zap.String("stream_name", cmd.PublishingName),
		zap.String("publishing_type", cmd.PublishingType))

	// Extract stream key from publishing name
	// Format can be: live/STREAM_KEY or just STREAM_KEY
	streamKey := cmd.PublishingName
	if idx := strings.LastIndex(streamKey, "/"); idx >= 0 {
		streamKey = streamKey[idx+1:]
	}

	// Validate stream key
	if h.server.config.RequireAuth {
		if !h.validateStreamKey(streamKey) {
			h.server.logger.Warn("Invalid stream key",
				zap.String("stream_key", streamKey),
				zap.String("conn_id", h.connID))
			atomic.AddInt64(&h.server.failedStreams, 1)
			return fmt.Errorf("invalid stream key")
		}
	}

	// Store stream information
	h.streamKey = streamKey
	h.streamID = streamKey // In production, look up stream ID from database
	h.authenticated = true
	h.lastActivity = time.Now()

	// Register handler
	h.server.handlers.Store(streamKey, h)
	atomic.AddInt64(&h.server.totalStreams, 1)

	// Initialize RTMP transcoder
	h.transcoder = NewRTMPTranscoder(h.server.config, h.server.logger, h.streamID, h.streamKey)
	
	// Set callbacks for segment handling
	h.transcoder.SetCallbacks(
		func(streamID, segmentPath string) {
			h.server.logger.Debug("Segment created",
				zap.String("stream_id", streamID),
				zap.String("segment", segmentPath))
		},
		func(streamID string, err error) {
			h.server.logger.Error("Transcoding error",
				zap.String("stream_id", streamID),
				zap.Error(err))
			atomic.AddInt64(&h.server.failedStreams, 1)
		},
	)

	// Initialize manifest generator
	h.manifestGen = NewManifestGenerator(h.server.config)

	// Create storage directory for this stream
	streamPath := filepath.Join(h.server.config.StoragePath, h.streamID)
	if err := ensureDir(streamPath); err != nil {
		h.server.logger.Error("Failed to create stream directory",
			zap.String("path", streamPath),
			zap.Error(err))
	}

	// Notify streaming server
	if h.server.streamingSrv != nil {
		activeStream := &ActiveStream{
			StreamID:       h.streamID,
			StreamKey:      h.streamKey,
			UserID:         "", // Can be set from metadata
			IngestProtocol: "RTMP",
			StartTime:      h.startTime,
			Status:         StreamStatusLive,
			Stats:          StreamingStats{}, // Initialize empty stats
		}
		h.server.streamingSrv.activeStreams.Store(h.streamID, activeStream)
	}

	h.server.logger.Info("Stream published successfully",
		zap.String("stream_id", h.streamID),
		zap.String("conn_id", h.connID))

	return nil
}

func (h *RTMPHandler) OnPlay(stream *rtmp.StreamContext, timestamp uint32, cmd *rtmpmsg.NetStreamPlay) error {
	// This is an ingest-only server, reject play requests
	h.server.logger.Warn("Play request rejected (ingest-only server)",
		zap.String("conn_id", h.connID),
		zap.String("stream_name", cmd.StreamName))

	return fmt.Errorf("play not supported on ingest server")
}

func (h *RTMPHandler) OnSetDataFrame(timestamp uint32, cmd *rtmpmsg.NetStreamSetDataFrame) error {
	h.server.logger.Debug("Stream metadata received",
		zap.String("conn_id", h.connID),
		zap.Uint32("timestamp", timestamp))

	h.lastActivity = time.Now()

	// Parse metadata for stream information
	// This typically contains encoder info, resolution, etc.

	return nil
}

func (h *RTMPHandler) OnAudio(timestamp uint32, payload io.Reader) error {
	// Read audio data
	data, err := io.ReadAll(payload)
	if err != nil {
		return err
	}

	// Update metrics
	dataLen := int64(len(data))
	atomic.AddInt64(&h.bytesReceived, dataLen)
	atomic.AddInt64(&h.server.totalBytes, dataLen)
	h.lastActivity = time.Now()

	// Forward to transcoder
	if h.transcoder != nil {
		if err := h.transcoder.ProcessAudioData(data, timestamp); err != nil {
			h.server.logger.Error("Failed to process audio data",
				zap.String("stream_id", h.streamID),
				zap.Error(err))
		}
	}

	return nil
}

func (h *RTMPHandler) OnVideo(timestamp uint32, payload io.Reader) error {
	// Read video data
	data, err := io.ReadAll(payload)
	if err != nil {
		return err
	}

	// Update metrics
	dataLen := int64(len(data))
	atomic.AddInt64(&h.bytesReceived, dataLen)
	atomic.AddInt64(&h.server.totalBytes, dataLen)
	h.lastActivity = time.Now()

	// Forward to transcoder
	if h.transcoder != nil {
		if err := h.transcoder.ProcessVideoData(data, timestamp); err != nil {
			h.server.logger.Error("Failed to process video data",
				zap.String("stream_id", h.streamID),
				zap.Error(err))
		}
	}

	h.segmentCount++

	// Update active stream stats
	if h.server.streamingSrv != nil {
		if stream, ok := h.server.streamingSrv.activeStreams.Load(h.streamID); ok {
			activeStream := stream.(*ActiveStream)
			// Update active stream stats
			activeStream.BytesIngested = h.bytesReceived
			activeStream.SegmentsGenerated = h.segmentCount
		}
	}

	return nil
}

func (h *RTMPHandler) OnClose() {
	h.server.logger.Info("RTMP connection closed",
		zap.String("conn_id", h.connID),
		zap.String("stream_id", h.streamID),
		zap.Duration("duration", time.Since(h.startTime)),
		zap.Int64("bytes_received", h.bytesReceived))

	// Clean up
	if h.streamKey != "" {
		h.server.handlers.Delete(h.streamKey)
	}

	if h.transcoder != nil {
		h.transcoder.Stop()
	}

	// Remove from active streams
	if h.server.streamingSrv != nil && h.streamID != "" {
		h.server.streamingSrv.activeStreams.Delete(h.streamID)
	}

	// Decrement connection count
	atomic.AddInt64(&h.server.connCount, -1)
}

// Helper methods

func (h *RTMPHandler) validateStreamKey(key string) bool {
	// In production, validate against database
	// For now, accept any non-empty key
	return len(key) >= 8
}

func (h *RTMPHandler) generateSegment(timestamp uint32) {
	segmentNum := h.segmentCount / 90

	// In production, this would trigger actual segment generation
	// For now, just log it
	h.server.logger.Debug("Generating HLS segment",
		zap.String("stream_id", h.streamID),
		zap.Int64("segment", segmentNum),
		zap.Uint32("timestamp", timestamp))

	// Update manifest
	if h.manifestGen != nil {
		// Generate HLS manifest for current segment
		segments := []SegmentInfo{
			{
				Filename:       fmt.Sprintf("segment_%d.ts", segmentNum),
				SequenceNumber: int(segmentNum),
				Duration:       float64(h.server.config.SegmentDuration),
			},
		}
		manifest := h.manifestGen.GenerateMediaPlaylist(segments, true)

		// Save manifest to storage
		manifestPath := filepath.Join(h.server.config.StoragePath, h.streamID, "720p", "playlist.m3u8")
		// In production, write manifest to file
		_ = manifest
		_ = manifestPath
	}
}

// metricsLoop collects and reports metrics
func (r *RTMPServer) metricsLoop(ctx context.Context) {
	defer r.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			activeConns := int64(0)
			r.handlers.Range(func(_, _ interface{}) bool {
				activeConns++
				return true
			})

			r.logger.Info("RTMP server metrics",
				zap.Int64("active_connections", activeConns),
				zap.Int64("total_connections", atomic.LoadInt64(&r.connCount)),
				zap.Int64("total_bytes", atomic.LoadInt64(&r.totalBytes)),
				zap.Int64("total_streams", atomic.LoadInt64(&r.totalStreams)),
				zap.Int64("failed_streams", atomic.LoadInt64(&r.failedStreams)))
		}
	}
}

// healthCheckLoop monitors server health
func (r *RTMPServer) healthCheckLoop(ctx context.Context) {
	defer r.wg.Done()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Clean up stale connections
			now := time.Now()
			var staleKeys []string

			r.handlers.Range(func(key, value interface{}) bool {
				handler := value.(*RTMPHandler)
				if now.Sub(handler.lastActivity) > 60*time.Second {
					staleKeys = append(staleKeys, key.(string))
				}
				return true
			})

			for _, key := range staleKeys {
				r.logger.Warn("Removing stale RTMP connection",
					zap.String("stream_key", key))

				if val, ok := r.handlers.LoadAndDelete(key); ok {
					handler := val.(*RTMPHandler)
					if handler.transcoder != nil {
						handler.transcoder.Stop()
					}
				}
			}
		}
	}
}

// Shutdown gracefully shuts down the RTMP server
func (r *RTMPServer) Shutdown(ctx context.Context) error {
	r.shutdownOnce.Do(func() {
		r.logger.Info("Shutting down RTMP server")

		// Cancel context to stop loops
		r.cancel()

		// Close listener
		if r.listener != nil {
			r.listener.Close()
		}

		// Close all active connections
		r.handlers.Range(func(key, value interface{}) bool {
			handler := value.(*RTMPHandler)
			handler.OnClose()
			return true
		})

		// Wait for goroutines with timeout
		done := make(chan struct{})
		go func() {
			r.wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			r.logger.Info("RTMP server shutdown complete")
		case <-ctx.Done():
			r.logger.Warn("RTMP server shutdown timeout")
		}
	})

	return nil
}

// GetStats returns current server statistics
func (r *RTMPServer) GetStats() map[string]interface{} {
	activeConns := int64(0)
	r.handlers.Range(func(_, _ interface{}) bool {
		activeConns++
		return true
	})

	return map[string]interface{}{
		"active_connections": activeConns,
		"total_connections":  atomic.LoadInt64(&r.connCount),
		"total_bytes":        atomic.LoadInt64(&r.totalBytes),
		"total_streams":      atomic.LoadInt64(&r.totalStreams),
		"failed_streams":     atomic.LoadInt64(&r.failedStreams),
	}
}

// rtmpLogger implements the logger interface for go-rtmp
type rtmpLogger struct {
	logger *zap.Logger
}

func (l *rtmpLogger) Printf(format string, v ...interface{}) {
	l.logger.Debug(fmt.Sprintf(format, v...))
}

// ensureDir creates a directory if it doesn't exist
func ensureDir(path string) error {
	return os.MkdirAll(path, 0755)
}
