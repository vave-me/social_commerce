package streaming

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// RTMPTranscoder handles real-time RTMP to HLS transcoding
type RTMPTranscoder struct {
	config       *StreamingConfig
	logger       *zap.Logger
	streamID     string
	streamKey    string
	
	// FFmpeg process management
	ffmpegCmd    *exec.Cmd
	ffmpegStdin  io.WriteCloser
	inputPipe    *os.File
	pipePath     string
	
	// State management
	mu           sync.RWMutex
	isRunning    atomic.Bool
	startTime    time.Time
	lastSegment  time.Time
	
	// Data buffering
	videoBuffer  *bytes.Buffer
	audioBuffer  *bytes.Buffer
	bufferMu     sync.Mutex
	
	// Metrics
	bytesWritten int64
	segments     int64
	errors       int64
	
	// Callbacks
	onSegmentCreated func(streamID, segmentPath string)
	onError          func(streamID string, err error)
	
	// Context for cancellation
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewRTMPTranscoder creates a new RTMP to HLS transcoder
func NewRTMPTranscoder(config *StreamingConfig, logger *zap.Logger, streamID, streamKey string) *RTMPTranscoder {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &RTMPTranscoder{
		config:      config,
		logger:      logger,
		streamID:    streamID,
		streamKey:   streamKey,
		videoBuffer: bytes.NewBuffer(make([]byte, 0, 1024*1024)), // 1MB buffer
		audioBuffer: bytes.NewBuffer(make([]byte, 0, 256*1024)),  // 256KB buffer
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start initializes and starts the transcoding pipeline
func (t *RTMPTranscoder) Start() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if t.isRunning.Load() {
		return fmt.Errorf("transcoder already running for stream %s", t.streamID)
	}
	
	t.logger.Info("Starting RTMP transcoder",
		zap.String("stream_id", t.streamID),
		zap.String("stream_key", t.streamKey),
		zap.String("ffmpeg_path", t.config.FFmpegPath))
	
	// Create output directory structure
	if err := t.createOutputDirectories(); err != nil {
		return fmt.Errorf("failed to create output directories: %w", err)
	}
	
	// Create named pipe for FFmpeg input
	if err := t.createNamedPipe(); err != nil {
		return fmt.Errorf("failed to create named pipe: %w", err)
	}
	
	// Start FFmpeg process
	if err := t.startFFmpeg(); err != nil {
		t.cleanup()
		return fmt.Errorf("failed to start FFmpeg: %w", err)
	}
	
	// Start monitoring goroutines
	t.wg.Add(3)
	go t.monitorFFmpeg()
	go t.monitorSegments()
	go t.writeDataToPipe()
	
	t.isRunning.Store(true)
	t.startTime = time.Now()
	
	t.logger.Info("RTMP transcoder started successfully",
		zap.String("stream_id", t.streamID))
	
	return nil
}

// ProcessVideoData processes incoming video data from RTMP
func (t *RTMPTranscoder) ProcessVideoData(data []byte, timestamp uint32) error {
	if !t.isRunning.Load() {
		// Start transcoder on first data if not running
		if err := t.Start(); err != nil {
			return fmt.Errorf("failed to start transcoder: %w", err)
		}
	}
	
	// Buffer video data
	t.bufferMu.Lock()
	defer t.bufferMu.Unlock()
	
	// Write FLV video tag
	if err := t.writeFLVVideoTag(data, timestamp); err != nil {
		atomic.AddInt64(&t.errors, 1)
		return fmt.Errorf("failed to write video data: %w", err)
	}
	
	atomic.AddInt64(&t.bytesWritten, int64(len(data)))
	return nil
}

// ProcessAudioData processes incoming audio data from RTMP
func (t *RTMPTranscoder) ProcessAudioData(data []byte, timestamp uint32) error {
	if !t.isRunning.Load() {
		return nil // Wait for video to start transcoder
	}
	
	// Buffer audio data
	t.bufferMu.Lock()
	defer t.bufferMu.Unlock()
	
	// Write FLV audio tag
	if err := t.writeFLVAudioTag(data, timestamp); err != nil {
		atomic.AddInt64(&t.errors, 1)
		return fmt.Errorf("failed to write audio data: %w", err)
	}
	
	atomic.AddInt64(&t.bytesWritten, int64(len(data)))
	return nil
}

// writeFLVVideoTag writes a FLV video tag to the buffer
func (t *RTMPTranscoder) writeFLVVideoTag(data []byte, timestamp uint32) error {
	// FLV tag structure:
	// TagType (1 byte) + DataSize (3 bytes) + Timestamp (3 bytes) + TimestampExtended (1 byte) + StreamID (3 bytes) + Data + PreviousTagSize (4 bytes)
	
	tagSize := len(data) + 11 // 11 bytes for tag header
	tag := make([]byte, 0, tagSize+4)
	
	// Tag type (9 = video)
	tag = append(tag, 0x09)
	
	// Data size (3 bytes, big-endian)
	tag = append(tag, byte(len(data)>>16), byte(len(data)>>8), byte(len(data)))
	
	// Timestamp (3 bytes) + Extended (1 byte)
	tag = append(tag, byte(timestamp>>16), byte(timestamp>>8), byte(timestamp), byte(timestamp>>24))
	
	// Stream ID (always 0)
	tag = append(tag, 0, 0, 0)
	
	// Video data
	tag = append(tag, data...)
	
	// Previous tag size
	prevSize := uint32(tagSize)
	tag = append(tag, byte(prevSize>>24), byte(prevSize>>16), byte(prevSize>>8), byte(prevSize))
	
	_, err := t.videoBuffer.Write(tag)
	return err
}

// writeFLVAudioTag writes a FLV audio tag to the buffer
func (t *RTMPTranscoder) writeFLVAudioTag(data []byte, timestamp uint32) error {
	tagSize := len(data) + 11
	tag := make([]byte, 0, tagSize+4)
	
	// Tag type (8 = audio)
	tag = append(tag, 0x08)
	
	// Data size (3 bytes, big-endian)
	tag = append(tag, byte(len(data)>>16), byte(len(data)>>8), byte(len(data)))
	
	// Timestamp (3 bytes) + Extended (1 byte)
	tag = append(tag, byte(timestamp>>16), byte(timestamp>>8), byte(timestamp), byte(timestamp>>24))
	
	// Stream ID (always 0)
	tag = append(tag, 0, 0, 0)
	
	// Audio data
	tag = append(tag, data...)
	
	// Previous tag size
	prevSize := uint32(tagSize)
	tag = append(tag, byte(prevSize>>24), byte(prevSize>>16), byte(prevSize>>8), byte(prevSize))
	
	_, err := t.audioBuffer.Write(tag)
	return err
}

// createNamedPipe creates a named pipe for FFmpeg input
func (t *RTMPTranscoder) createNamedPipe() error {
	// Create pipe path
	pipeDir := filepath.Join(t.config.StoragePath, "pipes")
	if err := os.MkdirAll(pipeDir, 0755); err != nil {
		// If permission denied, try to use /tmp
		if os.IsPermission(err) {
			pipeDir = filepath.Join("/tmp", "streams", "pipes")
			if err := os.MkdirAll(pipeDir, 0755); err != nil {
				return fmt.Errorf("failed to create pipe directory: %w", err)
			}
		} else {
			return err
		}
	}
	
	t.pipePath = filepath.Join(pipeDir, fmt.Sprintf("%s.flv", t.streamID))
	
	// Remove existing pipe if it exists
	os.Remove(t.pipePath)
	
	// Create named pipe (FIFO)
	if err := syscall.Mkfifo(t.pipePath, 0666); err != nil {
		return fmt.Errorf("failed to create named pipe: %w", err)
	}
	
	t.logger.Debug("Created named pipe",
		zap.String("path", t.pipePath))
	
	return nil
}

// startFFmpeg starts the FFmpeg process
func (t *RTMPTranscoder) startFFmpeg() error {
	// Check if FFmpeg path is configured
	ffmpegPath := t.config.FFmpegPath
	if ffmpegPath == "" {
		ffmpegPath = "/usr/bin/ffmpeg" // Default fallback
	}
	
	// Prepare output paths
	outputDir := filepath.Join(t.config.StoragePath, t.streamID)
	
	// Build FFmpeg command for all quality profiles
	args := t.buildFFmpegArgs()
	
	t.ffmpegCmd = exec.CommandContext(t.ctx, ffmpegPath, args...)
	t.ffmpegCmd.Dir = outputDir
	
	// Capture FFmpeg output for debugging
	t.ffmpegCmd.Stdout = &ffmpegLogger{
		logger:   t.logger,
		streamID: t.streamID,
		level:    "info",
	}
	t.ffmpegCmd.Stderr = &ffmpegLogger{
		logger:   t.logger,
		streamID: t.streamID,
		level:    "error",
	}
	
	// Start FFmpeg process
	if err := t.ffmpegCmd.Start(); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %w", err)
	}
	
	// Open pipe for writing after FFmpeg starts
	// This will block until FFmpeg opens the pipe for reading
	go func() {
		pipe, err := os.OpenFile(t.pipePath, os.O_WRONLY, 0)
		if err != nil {
			t.logger.Error("Failed to open pipe for writing",
				zap.String("stream_id", t.streamID),
				zap.Error(err))
			return
		}
		t.inputPipe = pipe
	}()
	
	t.logger.Info("FFmpeg process started",
		zap.String("stream_id", t.streamID),
		zap.Int("pid", t.ffmpegCmd.Process.Pid))
	
	return nil
}

// buildFFmpegArgs builds enterprise-grade FFmpeg arguments for RTMP to HLS
func (t *RTMPTranscoder) buildFFmpegArgs() []string {
	outputDir := filepath.Join(t.config.StoragePath, t.streamID)
	
	args := []string{
		// Global options
		"-hide_banner",
		"-loglevel", "warning",
		"-stats",
		
		// Input options
		"-re", // Read input at native frame rate
		"-f", "flv",
		"-i", t.pipePath,
		
		// Video codec settings
		"-c:v", "libx264",
		"-preset", "veryfast", // Balance between speed and compression
		"-tune", "zerolatency", // Optimize for low latency
		"-profile:v", "high",
		"-level:v", "4.1",
		
		// Keyframe settings (critical for HLS)
		"-g", "60", // GOP size: 2 seconds at 30fps
		"-keyint_min", "60",
		"-sc_threshold", "0", // Disable scene change detection
		"-forced-idr", "1", // Force IDR frames
		
		// Audio codec settings
		"-c:a", "aac",
		"-ar", "48000",
		"-ac", "2",
		"-strict", "-2",
	}
	
	// Add multiple quality outputs using complex filter
	qualities := t.config.QualityProfiles
	if len(qualities) == 0 {
		// Default quality profiles if none configured
		qualities = []QualityProfile{
			{Name: "1080p", Width: 1920, Height: 1080, Bitrate: 5000, AudioBitrate: 192},
			{Name: "720p", Width: 1280, Height: 720, Bitrate: 2800, AudioBitrate: 128},
			{Name: "480p", Width: 854, Height: 480, Bitrate: 1400, AudioBitrate: 128},
			{Name: "360p", Width: 640, Height: 360, Bitrate: 800, AudioBitrate: 96},
		}
	}
	
	// Build complex filter for multiple outputs
	var filterComplex string
	var maps []string
	
	for i, q := range qualities {
		// Video scaling filter
		filterComplex += fmt.Sprintf("[0:v]scale=%d:%d,setsar=1[v%d];", q.Width, q.Height, i)
		
		// Map video stream
		maps = append(maps,
			fmt.Sprintf("-map"), fmt.Sprintf("[v%d]", i),
			fmt.Sprintf("-c:v:%d", i), "libx264",
			fmt.Sprintf("-b:v:%d", i), fmt.Sprintf("%dk", q.Bitrate),
			fmt.Sprintf("-maxrate:%d", i), fmt.Sprintf("%dk", int(float64(q.Bitrate)*1.5)),
			fmt.Sprintf("-bufsize:%d", i), fmt.Sprintf("%dk", q.Bitrate*2),
			fmt.Sprintf("-preset:%d", i), "veryfast",
			fmt.Sprintf("-g:%d", i), "60",
		)
		
		// Map audio stream
		maps = append(maps,
			fmt.Sprintf("-map"), "0:a",
			fmt.Sprintf("-c:a:%d", i), "aac",
			fmt.Sprintf("-b:a:%d", i), fmt.Sprintf("%dk", q.AudioBitrate),
		)
	}
	
	// Add filter complex
	if filterComplex != "" {
		args = append(args, "-filter_complex", filterComplex[:len(filterComplex)-1]) // Remove trailing semicolon
		args = append(args, maps...)
	}
	
	// HLS output settings
	args = append(args,
		"-f", "hls",
		"-hls_time", fmt.Sprintf("%d", t.config.SegmentDuration),
		"-hls_list_size", fmt.Sprintf("%d", t.config.PlaylistSize),
		"-hls_flags", "delete_segments+append_list+program_date_time+independent_segments",
		"-hls_allow_cache", "0",
		"-hls_segment_type", "mpegts",
		"-hls_segment_filename", filepath.Join(outputDir, "%v/segment_%03d.ts"),
		"-master_pl_name", "master.m3u8",
		"-var_stream_map",
	)
	
	// Build variant stream map
	var varMap string
	for i := range qualities {
		if i > 0 {
			varMap += " "
		}
		varMap += fmt.Sprintf("v:%d,a:%d", i, i)
	}
	args = append(args, varMap)
	
	// Output playlist pattern
	for _, q := range qualities {
		args = append(args, filepath.Join(outputDir, q.Name, "playlist.m3u8"))
	}
	
	return args
}

// writeDataToPipe writes buffered data to the named pipe
func (t *RTMPTranscoder) writeDataToPipe() {
	defer t.wg.Done()
	
	// Wait for pipe to be opened
	for t.inputPipe == nil && t.ctx.Err() == nil {
		time.Sleep(100 * time.Millisecond)
	}
	
	if t.inputPipe == nil {
		t.logger.Error("Failed to open pipe for writing",
			zap.String("stream_id", t.streamID))
		return
	}
	
	defer t.inputPipe.Close()
	
	// Write FLV header
	flvHeader := []byte{'F', 'L', 'V', 0x01, 0x05, 0x00, 0x00, 0x00, 0x09, 0x00, 0x00, 0x00, 0x00}
	if _, err := t.inputPipe.Write(flvHeader); err != nil {
		t.logger.Error("Failed to write FLV header",
			zap.String("stream_id", t.streamID),
			zap.Error(err))
		return
	}
	
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-ticker.C:
			t.bufferMu.Lock()
			
			// Write video data
			if t.videoBuffer.Len() > 0 {
				data := t.videoBuffer.Bytes()
				if _, err := t.inputPipe.Write(data); err != nil {
					t.logger.Error("Failed to write video to pipe",
						zap.String("stream_id", t.streamID),
						zap.Error(err))
					t.bufferMu.Unlock()
					return
				}
				t.videoBuffer.Reset()
			}
			
			// Write audio data
			if t.audioBuffer.Len() > 0 {
				data := t.audioBuffer.Bytes()
				if _, err := t.inputPipe.Write(data); err != nil {
					t.logger.Error("Failed to write audio to pipe",
						zap.String("stream_id", t.streamID),
						zap.Error(err))
					t.bufferMu.Unlock()
					return
				}
				t.audioBuffer.Reset()
			}
			
			t.bufferMu.Unlock()
		}
	}
}

// monitorFFmpeg monitors the FFmpeg process
func (t *RTMPTranscoder) monitorFFmpeg() {
	defer t.wg.Done()
	
	if t.ffmpegCmd == nil || t.ffmpegCmd.Process == nil {
		return
	}
	
	// Wait for FFmpeg to exit
	err := t.ffmpegCmd.Wait()
	
	if t.ctx.Err() != nil {
		// Context cancelled, normal shutdown
		t.logger.Info("FFmpeg process terminated",
			zap.String("stream_id", t.streamID))
	} else if err != nil {
		// Unexpected exit
		t.logger.Error("FFmpeg process failed",
			zap.String("stream_id", t.streamID),
			zap.Error(err))
		
		if t.onError != nil {
			t.onError(t.streamID, err)
		}
		
		// Attempt restart if not shutting down
		if t.isRunning.Load() {
			t.logger.Info("Attempting to restart FFmpeg",
				zap.String("stream_id", t.streamID))
			
			time.Sleep(2 * time.Second)
			if err := t.startFFmpeg(); err != nil {
				t.logger.Error("Failed to restart FFmpeg",
					zap.String("stream_id", t.streamID),
					zap.Error(err))
			}
		}
	}
}

// monitorSegments monitors for new HLS segments
func (t *RTMPTranscoder) monitorSegments() {
	defer t.wg.Done()
	
	outputDir := filepath.Join(t.config.StoragePath, t.streamID)
	knownSegments := make(map[string]bool)
	
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-ticker.C:
			// Check each quality directory
			for _, quality := range t.config.QualityProfiles {
				qualityDir := filepath.Join(outputDir, quality.Name)
				files, err := os.ReadDir(qualityDir)
				if err != nil {
					continue
				}
				
				for _, file := range files {
					if !file.IsDir() && filepath.Ext(file.Name()) == ".ts" {
						fullPath := filepath.Join(qualityDir, file.Name())
						if !knownSegments[fullPath] {
							knownSegments[fullPath] = true
							atomic.AddInt64(&t.segments, 1)
							t.lastSegment = time.Now()
							
							t.logger.Debug("New segment created",
								zap.String("stream_id", t.streamID),
								zap.String("segment", file.Name()),
								zap.String("quality", quality.Name))
							
							if t.onSegmentCreated != nil {
								t.onSegmentCreated(t.streamID, fullPath)
							}
						}
					}
				}
			}
		}
	}
}

// createOutputDirectories creates the output directory structure
func (t *RTMPTranscoder) createOutputDirectories() error {
	baseDir := filepath.Join(t.config.StoragePath, t.streamID)
	
	// Create base directory
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return err
	}
	
	// Create quality-specific directories
	qualities := t.config.QualityProfiles
	if len(qualities) == 0 {
		qualities = []QualityProfile{
			{Name: "1080p"}, {Name: "720p"}, {Name: "480p"}, {Name: "360p"},
		}
	}
	
	for _, q := range qualities {
		qualityDir := filepath.Join(baseDir, q.Name)
		if err := os.MkdirAll(qualityDir, 0755); err != nil {
			return err
		}
	}
	
	return nil
}

// Stop stops the transcoding pipeline
func (t *RTMPTranscoder) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if !t.isRunning.Load() {
		return nil
	}
	
	t.logger.Info("Stopping RTMP transcoder",
		zap.String("stream_id", t.streamID),
		zap.Duration("duration", time.Since(t.startTime)),
		zap.Int64("segments", atomic.LoadInt64(&t.segments)),
		zap.Int64("bytes", atomic.LoadInt64(&t.bytesWritten)))
	
	// Cancel context to stop all goroutines
	t.cancel()
	
	// Close pipe
	if t.inputPipe != nil {
		t.inputPipe.Close()
	}
	
	// Terminate FFmpeg process
	if t.ffmpegCmd != nil && t.ffmpegCmd.Process != nil {
		t.ffmpegCmd.Process.Signal(syscall.SIGTERM)
		
		// Wait for graceful shutdown
		done := make(chan struct{})
		go func() {
			t.wg.Wait()
			close(done)
		}()
		
		select {
		case <-done:
			// Graceful shutdown succeeded
		case <-time.After(5 * time.Second):
			// Force kill after timeout
			if t.ffmpegCmd.Process != nil {
				t.ffmpegCmd.Process.Kill()
			}
		}
	}
	
	// Cleanup
	t.cleanup()
	
	t.isRunning.Store(false)
	
	t.logger.Info("RTMP transcoder stopped",
		zap.String("stream_id", t.streamID))
	
	return nil
}

// cleanup removes temporary files
func (t *RTMPTranscoder) cleanup() {
	// Remove named pipe
	if t.pipePath != "" {
		os.Remove(t.pipePath)
	}
}

// GetStats returns transcoder statistics
func (t *RTMPTranscoder) GetStats() map[string]interface{} {
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	return map[string]interface{}{
		"stream_id":      t.streamID,
		"is_running":     t.isRunning.Load(),
		"start_time":     t.startTime,
		"duration":       time.Since(t.startTime).Seconds(),
		"bytes_written":  atomic.LoadInt64(&t.bytesWritten),
		"segments":       atomic.LoadInt64(&t.segments),
		"errors":         atomic.LoadInt64(&t.errors),
		"last_segment":   t.lastSegment,
	}
}

// SetCallbacks sets callback functions
func (t *RTMPTranscoder) SetCallbacks(onSegment func(string, string), onError func(string, error)) {
	t.onSegmentCreated = onSegment
	t.onError = onError
}