package ingest

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"middleman/internal/streaming"
	"middleman/streams/internal/application"
	"middleman/streams/internal/application/commands"
	"middleman/streams/internal/application/queries"
	"middleman/streams/internal/domain"

	"github.com/rs/zerolog"
)

// ProductionStreamManager handles all stream operations for ingest servers
type ProductionStreamManager struct {
	app             application.App
	streamingServer *streaming.StreamingServer
	storagePath     string
	logger          zerolog.Logger
	activeStreams   sync.Map // map[string]*ManagedStream
	ffmpegProcs     sync.Map // map[string]*FFmpegProcess
	mu              sync.RWMutex
}

// ManagedStream represents a stream being managed
type ManagedStream struct {
	StreamID      string
	StreamKey     string
	UserID        string
	Protocol      string
	SessionID     string
	StartTime     time.Time
	SegmentBuffer []byte
	SegmentCount  int
	HLSPath       string
	FFmpegCmd     *exec.Cmd
	mu            sync.RWMutex
}

// FFmpegProcess manages FFmpeg transcoding
type FFmpegProcess struct {
	Cmd        *exec.Cmd
	InputPipe  io.WriteCloser
	OutputPath string
	StreamID   string
}

// NewProductionStreamManager creates a production-ready stream manager
func NewProductionStreamManager(
	app application.App,
	streamingServer *streaming.StreamingServer,
	storagePath string,
	logger zerolog.Logger,
) *ProductionStreamManager {
	return &ProductionStreamManager{
		app:             app,
		streamingServer: streamingServer,
		storagePath:     storagePath,
		logger:          logger,
	}
}

// ValidateStreamKey validates a stream key through the application layer
func (m *ProductionStreamManager) ValidateStreamKey(ctx context.Context, streamKey string) (streamID, userID string, err error) {
	// Use the application query handler
	result, err := m.app.ValidateStreamKey(ctx, queries.ValidateStreamKey{
		StreamKey: streamKey,
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to validate stream key: %w", err)
	}

	if !result.Valid {
		return "", "", fmt.Errorf("invalid stream key")
	}

	return result.StreamID, result.UserID, nil
}

// StartStream starts a new streaming session
func (m *ProductionStreamManager) StartStream(ctx context.Context, streamID, streamKey, userID, protocol string) error {
	m.logger.Info().
		Str("stream_id", streamID).
		Str("user_id", userID).
		Str("protocol", protocol).
		Msg("Starting stream")

	// Check if stream already active
	if _, exists := m.activeStreams.Load(streamID); exists {
		return fmt.Errorf("stream %s is already active", streamID)
	}

	// Start the stream through application layer
	err := m.app.StartLiveStream(ctx, commands.StartLiveStream{
		StreamID:        streamID,
		IngestProtocol:  m.protocolToDomain(protocol),
		IngestURL:       m.buildIngestURL(protocol, streamKey),
		BackupIngestURL: m.buildBackupIngestURL(protocol, streamKey),
		StreamKey:       streamKey,
	})
	if err != nil {
		return fmt.Errorf("failed to start stream: %w", err)
	}

	// Create HLS output directory
	hlsPath := filepath.Join(m.storagePath, streamID)
	if err := os.MkdirAll(hlsPath, 0755); err != nil {
		return fmt.Errorf("failed to create HLS directory: %w", err)
	}

	// Start FFmpeg transcoding process
	ffmpegProc, err := m.startFFmpegTranscoding(streamID, protocol, hlsPath)
	if err != nil {
		return fmt.Errorf("failed to start transcoding: %w", err)
	}

	// Create managed stream
	managedStream := &ManagedStream{
		StreamID:  streamID,
		StreamKey: streamKey,
		UserID:    userID,
		Protocol:  protocol,
		SessionID: fmt.Sprintf("session_%s_%d", streamID, time.Now().Unix()),
		StartTime: time.Now(),
		HLSPath:   hlsPath,
		FFmpegCmd: ffmpegProc.Cmd,
	}

	// Store active stream
	m.activeStreams.Store(streamID, managedStream)
	m.ffmpegProcs.Store(streamID, ffmpegProc)

	// Notify streaming server about new stream
	if m.streamingServer != nil {
		// The StreamingServer.StartStream method handles stream registration
		err := m.streamingServer.StartStream(streamID, streamKey, userID, protocol)
		if err != nil {
			m.logger.Error().Err(err).Msg("Failed to register stream with StreamingServer")
		}
	}

	m.logger.Info().
		Str("stream_id", streamID).
		Str("hls_path", hlsPath).
		Msg("Stream started successfully")

	return nil
}

// StopStream stops an active streaming session
func (m *ProductionStreamManager) StopStream(ctx context.Context, streamID string) error {
	m.logger.Info().Str("stream_id", streamID).Msg("Stopping stream")

	// Get the managed stream
	streamInterface, exists := m.activeStreams.Load(streamID)
	if !exists {
		return fmt.Errorf("stream %s is not active", streamID)
	}
	stream := streamInterface.(*ManagedStream)

	// Stop FFmpeg process
	if ffmpegInterface, exists := m.ffmpegProcs.Load(streamID); exists {
		ffmpegProc := ffmpegInterface.(*FFmpegProcess)
		if ffmpegProc.InputPipe != nil {
			ffmpegProc.InputPipe.Close()
		}
		if ffmpegProc.Cmd != nil && ffmpegProc.Cmd.Process != nil {
			ffmpegProc.Cmd.Process.Signal(os.Interrupt)
			time.Sleep(2 * time.Second)
			ffmpegProc.Cmd.Process.Kill()
		}
		m.ffmpegProcs.Delete(streamID)
	}

	// Stop the stream through application layer
	err := m.app.StopLiveStream(ctx, commands.StopLiveStream{
		StreamID: streamID,
		Reason:   "Stream ended by user",
	})
	if err != nil {
		m.logger.Error().Err(err).Str("stream_id", streamID).Msg("Failed to stop stream in application layer")
	}

	// Unregister from streaming server
	if m.streamingServer != nil {
		// The StreamingServer.StopStream method handles stream cleanup
		err := m.streamingServer.StopStream(streamID)
		if err != nil {
			m.logger.Error().Err(err).Msg("Failed to unregister stream from StreamingServer")
		}
	}

	// Archive HLS segments (move to permanent storage)
	go m.archiveStream(stream)

	// Remove from active streams
	m.activeStreams.Delete(streamID)

	m.logger.Info().
		Str("stream_id", streamID).
		Dur("duration", time.Since(stream.StartTime)).
		Msg("Stream stopped successfully")

	return nil
}

// WriteSegment writes stream data to the transcoding pipeline
func (m *ProductionStreamManager) WriteSegment(ctx context.Context, streamID string, data []byte, timestamp time.Duration) error {
	// Get FFmpeg process
	ffmpegInterface, exists := m.ffmpegProcs.Load(streamID)
	if !exists {
		return fmt.Errorf("no transcoding process for stream %s", streamID)
	}
	ffmpegProc := ffmpegInterface.(*FFmpegProcess)

	// Write data to FFmpeg stdin
	if ffmpegProc.InputPipe != nil {
		_, err := ffmpegProc.InputPipe.Write(data)
		if err != nil {
			return fmt.Errorf("failed to write to transcoding pipeline: %w", err)
		}
	}

	// Update stream activity
	if streamInterface, exists := m.activeStreams.Load(streamID); exists {
		stream := streamInterface.(*ManagedStream)
		stream.mu.Lock()
		stream.SegmentCount++
		stream.mu.Unlock()
	}

	return nil
}

// startFFmpegTranscoding starts FFmpeg process for transcoding
func (m *ProductionStreamManager) startFFmpegTranscoding(streamID, protocol, outputPath string) (*FFmpegProcess, error) {
	// Build FFmpeg command for HLS output with multiple qualities
	args := []string{
		"-i", "pipe:0", // Input from stdin
		"-c:v", "libx264", // Video codec
		"-preset", "veryfast", // Encoding preset
		"-tune", "zerolatency", // Low latency tuning
		"-c:a", "aac", // Audio codec
		"-ar", "44100", // Audio sample rate
		"-ac", "2", // Audio channels
		
		// 1080p output
		"-map", "0:v", "-map", "0:a",
		"-s:v:0", "1920x1080",
		"-b:v:0", "5000k",
		"-maxrate:v:0", "5500k",
		"-bufsize:v:0", "10000k",
		
		// 720p output
		"-map", "0:v", "-map", "0:a",
		"-s:v:1", "1280x720",
		"-b:v:1", "2800k",
		"-maxrate:v:1", "3000k",
		"-bufsize:v:1", "5600k",
		
		// 480p output
		"-map", "0:v", "-map", "0:a",
		"-s:v:2", "854x480",
		"-b:v:2", "1400k",
		"-maxrate:v:2", "1500k",
		"-bufsize:v:2", "2800k",
		
		// HLS output settings
		"-f", "hls",
		"-hls_time", "2", // 2 second segments
		"-hls_list_size", "10", // Keep 10 segments in playlist
		"-hls_flags", "delete_segments+append_list",
		"-hls_segment_filename", filepath.Join(outputPath, "%v/segment_%03d.ts"),
		"-master_pl_name", "master.m3u8",
		"-var_stream_map", "v:0,a:0 v:1,a:1 v:2,a:2",
		filepath.Join(outputPath, "%v/playlist.m3u8"),
	}

	// Handle protocol-specific input formats
	if protocol == "rtmp" {
		args = append([]string{"-f", "flv"}, args...)
	} else if protocol == "srt" {
		args = append([]string{"-f", "mpegts"}, args...)
	}

	cmd := exec.Command("ffmpeg", args...)
	
	// Create stdin pipe
	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	// Capture stderr for logging
	cmd.Stderr = &ffmpegLogger{
		streamID: streamID,
		logger:   m.logger,
	}

	// Start FFmpeg process
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start FFmpeg: %w", err)
	}

	m.logger.Info().
		Str("stream_id", streamID).
		Str("output_path", outputPath).
		Msg("FFmpeg transcoding started")

	return &FFmpegProcess{
		Cmd:        cmd,
		InputPipe:  stdinPipe,
		OutputPath: outputPath,
		StreamID:   streamID,
	}, nil
}

// archiveStream archives completed stream segments
func (m *ProductionStreamManager) archiveStream(stream *ManagedStream) {
	archivePath := filepath.Join(m.storagePath, "archive", stream.StreamID, stream.SessionID)
	if err := os.MkdirAll(archivePath, 0755); err != nil {
		m.logger.Error().Err(err).Msg("Failed to create archive directory")
		return
	}

	// Move HLS segments to archive
	if err := os.Rename(stream.HLSPath, archivePath); err != nil {
		m.logger.Error().Err(err).Msg("Failed to archive stream")
		return
	}

	m.logger.Info().
		Str("stream_id", stream.StreamID).
		Str("archive_path", archivePath).
		Msg("Stream archived successfully")
}

// Helper methods

func (m *ProductionStreamManager) protocolToDomain(protocol string) domain.StreamingProtocol {
	switch protocol {
	case "rtmp":
		return domain.ProtocolRTMP
	case "srt":
		return domain.ProtocolSRT
	case "webrtc":
		return domain.ProtocolWebRTC
	default:
		return domain.ProtocolRTMP
	}
}

func (m *ProductionStreamManager) buildIngestURL(protocol, streamKey string) string {
	switch protocol {
	case "rtmp":
		return fmt.Sprintf("rtmp://localhost:1935/live/%s", streamKey)
	case "srt":
		return fmt.Sprintf("srt://localhost:4578?streamid=%s", streamKey)
	case "webrtc":
		return fmt.Sprintf("wss://localhost:8042/publish?key=%s", streamKey)
	default:
		return ""
	}
}

func (m *ProductionStreamManager) buildBackupIngestURL(protocol, streamKey string) string {
	// In production, this would point to a backup ingest server
	return m.buildIngestURL(protocol, streamKey)
}

// ffmpegLogger captures FFmpeg stderr output
type ffmpegLogger struct {
	streamID string
	logger   zerolog.Logger
}

func (fl *ffmpegLogger) Write(p []byte) (n int, err error) {
	fl.logger.Debug().
		Str("stream_id", fl.streamID).
		Str("ffmpeg", string(p)).
		Msg("FFmpeg output")
	return len(p), nil
}

// GetActiveStreams returns all active streams
func (m *ProductionStreamManager) GetActiveStreams() map[string]StreamStatus {
	streams := make(map[string]StreamStatus)
	
	m.activeStreams.Range(func(key, value interface{}) bool {
		stream := value.(*ManagedStream)
		stream.mu.RLock()
		defer stream.mu.RUnlock()
		
		streams[stream.StreamID] = StreamStatus{
			StreamID:     stream.StreamID,
			UserID:       stream.UserID,
			Protocol:     stream.Protocol,
			StartTime:    stream.StartTime,
			Duration:     time.Since(stream.StartTime),
			SegmentCount: stream.SegmentCount,
			HLSPath:      stream.HLSPath,
			IsActive:     true,
		}
		return true
	})
	
	return streams
}

// StreamStatus represents the status of a stream
type StreamStatus struct {
	StreamID     string
	UserID       string
	Protocol     string
	StartTime    time.Time
	Duration     time.Duration
	SegmentCount int
	HLSPath      string
	IsActive     bool
}