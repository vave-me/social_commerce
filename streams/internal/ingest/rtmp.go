package ingest

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/nareix/joy4/av"
	"github.com/nareix/joy4/av/pubsub"
	"github.com/nareix/joy4/format/rtmp"
	"github.com/rs/zerolog"
)

// RTMPServer handles RTMP stream ingestion using joy4
type RTMPServer struct {
	port          int
	authSecret    string
	streamManager StreamManager
	logger        zerolog.Logger
	server        *rtmp.Server
	queue         *pubsub.Queue
	activeStreams sync.Map // map[string]*RTMPStream
	mu            sync.RWMutex
}

// RTMPStream represents an active RTMP stream
type RTMPStream struct {
	StreamID      string
	StreamKey     string
	UserID        string
	Conn          *rtmp.Conn
	StartTime     time.Time
	BytesReceived int64
	LastActivity  time.Time
	VideoCodec    string
	AudioCodec    string
	Width         int
	Height        int
	FPS           float64
	Bitrate       int
	mu            sync.RWMutex
}

// StreamManager interface for managing streams
type StreamManager interface {
	StartStream(ctx context.Context, streamID, streamKey, userID, protocol string) error
	StopStream(ctx context.Context, streamID string) error
	WriteSegment(ctx context.Context, streamID string, data []byte, timestamp time.Duration) error
	ValidateStreamKey(ctx context.Context, streamKey string) (streamID, userID string, err error)
}

// NewRTMPServer creates a new RTMP server
func NewRTMPServer(port int, authSecret string, streamManager StreamManager, logger zerolog.Logger) *RTMPServer {
	fmt.Printf("[STREAMS-INGEST-RTMP] Initializing RTMP server on port %d\n", port)
	return &RTMPServer{
		port:          port,
		authSecret:    authSecret,
		streamManager: streamManager,
		logger:        logger,
		queue:         pubsub.NewQueue(),
	}
}

// Start starts the RTMP server
func (rs *RTMPServer) Start(ctx context.Context) error {
	fmt.Printf("[STREAMS-INGEST-RTMP] Starting RTMP server on port %d\n", rs.port)
	rs.logger.Info().Int("port", rs.port).Msg("Starting RTMP server")

	// Create RTMP server
	rs.server = &rtmp.Server{
		Addr: fmt.Sprintf(":%d", rs.port),
	}

	// Set handler
	rs.server.HandlePublish = rs.handlePublish
	rs.server.HandlePlay = rs.handlePlay

	// Start listening in a goroutine
	go func() {
		if err := rs.server.ListenAndServe(); err != nil {
			rs.logger.Error().Err(err).Msg("RTMP server error")
		}
	}()

	// Monitor active streams
	go rs.monitorStreams(ctx)

	// Wait for context cancellation
	<-ctx.Done()
	rs.logger.Info().Msg("RTMP server stopped")
	return nil
}

// handlePublish handles RTMP publish connections
func (rs *RTMPServer) handlePublish(conn *rtmp.Conn) {
	rs.logger.Info().
		Str("url", conn.URL.String()).
		Str("path", conn.URL.Path).
		Msg("RTMP publish request")

	// Extract stream key from path
	streamKey := conn.URL.Path
	if len(streamKey) > 0 && streamKey[0] == '/' {
		streamKey = streamKey[1:]
	}

	// Validate stream key
	streamID, userID, err := rs.streamManager.ValidateStreamKey(context.Background(), streamKey)
	if err != nil {
		rs.logger.Error().Err(err).Str("stream_key", streamKey).Msg("Invalid stream key")
		conn.Close()
		return
	}

	// Start the stream
	if err := rs.streamManager.StartStream(context.Background(), streamID, streamKey, userID, "rtmp"); err != nil {
		rs.logger.Error().Err(err).Str("stream_id", streamID).Msg("Failed to start stream")
		conn.Close()
		return
	}

	// Create RTMP stream object
	rtmpStream := &RTMPStream{
		StreamID:     streamID,
		StreamKey:    streamKey,
		UserID:       userID,
		Conn:         conn,
		StartTime:    time.Now(),
		LastActivity: time.Now(),
	}

	// Store active stream
	rs.activeStreams.Store(streamID, rtmpStream)
	defer func() {
		rs.activeStreams.Delete(streamID)
		rs.streamManager.StopStream(context.Background(), streamID)
		rs.logger.Info().Str("stream_id", streamID).Msg("Stream ended")
	}()

	// Read stream headers
	streams, err := conn.Streams()
	if err != nil {
		rs.logger.Error().Err(err).Msg("Failed to read stream headers")
		return
	}

	// Extract codec information
	for _, stream := range streams {
		if stream.Type().IsVideo() {
			rtmpStream.mu.Lock()
			// Get codec type from stream
			rtmpStream.VideoCodec = "H.264" // Default for most RTMP streams
			rtmpStream.mu.Unlock()
		} else if stream.Type().IsAudio() {
			rtmpStream.mu.Lock()
			// Get codec type from stream
			rtmpStream.AudioCodec = "AAC" // Default for most RTMP streams
			rtmpStream.mu.Unlock()
		}
	}

	// Create a cursor for publishing to queue
	cursor := rs.queue.Latest()
	
	// Publish stream to queue for distribution
	rs.queue.WriteHeader(streams)

	// Process incoming packets
	for {
		packet, err := conn.ReadPacket()
		if err != nil {
			if err == io.EOF {
				break
			}
			rs.logger.Error().Err(err).Msg("Failed to read packet")
			break
		}

		// Update stream activity
		rtmpStream.mu.Lock()
		rtmpStream.LastActivity = time.Now()
		rtmpStream.BytesReceived += int64(len(packet.Data))
		rtmpStream.mu.Unlock()

		// Write packet to queue for redistribution
		if err := rs.queue.WritePacket(packet); err != nil {
			rs.logger.Error().Err(err).Msg("Failed to write packet to queue")
			break
		}

		// Forward to stream manager for recording/transcoding
		timestamp := time.Since(rtmpStream.StartTime)
		if err := rs.streamManager.WriteSegment(context.Background(), streamID, packet.Data, timestamp); err != nil {
			rs.logger.Error().Err(err).Msg("Failed to write segment")
		}
	}

	// Close cursor
	if cursor != nil {
		rs.queue.Close()
	}
}

// handlePlay handles RTMP play connections (viewers)
func (rs *RTMPServer) handlePlay(conn *rtmp.Conn) {
	rs.logger.Info().
		Str("url", conn.URL.String()).
		Str("path", conn.URL.Path).
		Msg("RTMP play request")

	// Extract stream ID from path
	streamID := conn.URL.Path
	if len(streamID) > 0 && streamID[0] == '/' {
		streamID = streamID[1:]
	}

	// Check if stream exists
	_, exists := rs.activeStreams.Load(streamID)
	if !exists {
		rs.logger.Warn().Str("stream_id", streamID).Msg("Stream not found")
		conn.Close()
		return
	}

	// Create cursor to read from queue
	cursor := rs.queue.Latest()
	defer rs.queue.Close()

	// Get stream headers
	streams, err := cursor.Streams()
	if err != nil {
		rs.logger.Error().Err(err).Msg("Failed to get streams")
		conn.Close()
		return
	}

	// Write headers to viewer
	if err := conn.WriteHeader(streams); err != nil {
		rs.logger.Error().Err(err).Msg("Failed to write headers")
		return
	}

	// Send packets to viewer
	for {
		packet, err := cursor.ReadPacket()
		if err != nil {
			if err == io.EOF {
				break
			}
			rs.logger.Error().Err(err).Msg("Failed to read packet from queue")
			break
		}

		if err := conn.WritePacket(packet); err != nil {
			rs.logger.Error().Err(err).Msg("Failed to write packet to viewer")
			break
		}
	}
}

// monitorStreams monitors active streams for timeouts
func (rs *RTMPServer) monitorStreams(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now()
			rs.activeStreams.Range(func(key, value interface{}) bool {
				stream := value.(*RTMPStream)
				stream.mu.RLock()
				lastActivity := stream.LastActivity
				stream.mu.RUnlock()

				// Check for inactive streams (no data for 30 seconds)
				if now.Sub(lastActivity) > 30*time.Second {
					rs.logger.Warn().
						Str("stream_id", stream.StreamID).
						Dur("inactive_for", now.Sub(lastActivity)).
						Msg("Stream inactive, closing")
					
					// Close the stream
					rs.activeStreams.Delete(key)
					rs.streamManager.StopStream(context.Background(), stream.StreamID)
					if stream.Conn != nil {
						stream.Conn.Close()
					}
				}
				return true
			})
		}
	}
}

// GetActiveStreams returns information about active streams
func (rs *RTMPServer) GetActiveStreams() []StreamInfo {
	var streams []StreamInfo
	
	rs.activeStreams.Range(func(key, value interface{}) bool {
		stream := value.(*RTMPStream)
		stream.mu.RLock()
		info := StreamInfo{
			StreamID:      stream.StreamID,
			UserID:        stream.UserID,
			Protocol:      "RTMP",
			StartTime:     stream.StartTime,
			Duration:      time.Since(stream.StartTime),
			BytesReceived: stream.BytesReceived,
			VideoCodec:    stream.VideoCodec,
			AudioCodec:    stream.AudioCodec,
			Width:         stream.Width,
			Height:        stream.Height,
			FPS:           stream.FPS,
			Bitrate:       stream.Bitrate,
		}
		stream.mu.RUnlock()
		
		streams = append(streams, info)
		return true
	})
	
	return streams
}

// StreamInfo contains information about an active stream
type StreamInfo struct {
	StreamID      string
	UserID        string
	Protocol      string
	StartTime     time.Time
	Duration      time.Duration
	BytesReceived int64
	VideoCodec    string
	AudioCodec    string
	Width         int
	Height        int
	FPS           float64
	Bitrate       int
}

// Stop stops the RTMP server
func (rs *RTMPServer) Stop() error {
	fmt.Println("[STREAMS-INGEST-RTMP] Stopping RTMP server")
	rs.logger.Info().Msg("Stopping RTMP server")
	
	// Close all active streams
	rs.activeStreams.Range(func(key, value interface{}) bool {
		stream := value.(*RTMPStream)
		if stream.Conn != nil {
			stream.Conn.Close()
		}
		rs.streamManager.StopStream(context.Background(), stream.StreamID)
		return true
	})
	
	// Clear active streams
	rs.activeStreams = sync.Map{}
	
	// Close the queue
	if rs.queue != nil {
		rs.queue.Close()
	}
	
	return nil
}

