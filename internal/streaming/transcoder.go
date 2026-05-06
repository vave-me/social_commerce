package streaming

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Transcoder handles video transcoding using FFmpeg
type Transcoder struct {
	config         *StreamingConfig
	logger         *zap.Logger
	activeStreams  sync.Map // streamID -> *StreamTranscoder
	ffmpegPath     string
	ffprobePath    string
}

// StreamTranscoder handles transcoding for a single stream
type StreamTranscoder struct {
	streamID   string
	processes  map[string]*exec.Cmd // quality -> process
	cancelFunc context.CancelFunc
	wg         sync.WaitGroup
	mu         sync.Mutex
}

// TranscodeOptions contains transcoding options
type TranscodeOptions struct {
	StreamID          string
	InputURL          string
	OutputDir         string
	Quality           QualityProfile
	SegmentDuration   int
	PlaylistSize      int
	LowLatency        bool
	OnSegmentComplete func(segmentPath string)
}

// NewTranscoder creates a new transcoder
func NewTranscoder(config *StreamingConfig, logger *zap.Logger) *Transcoder {
	ffmpegPath, _ := exec.LookPath("ffmpeg")
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg" // Assume it's in PATH
	}
	
	ffprobePath, _ := exec.LookPath("ffprobe")
	if ffprobePath == "" {
		ffprobePath = "ffprobe"
	}

	return &Transcoder{
		config:      config,
		logger:      logger,
		ffmpegPath:  ffmpegPath,
		ffprobePath: ffprobePath,
	}
}

// TranscodeStream starts transcoding a stream
func (t *Transcoder) TranscodeStream(opts TranscodeOptions) error {
	// Check if stream already exists
	if _, exists := t.activeStreams.Load(opts.StreamID); exists {
		return fmt.Errorf("stream %s already being transcoded", opts.StreamID)
	}

	ctx, cancel := context.WithCancel(context.Background())
	
	streamTranscoder := &StreamTranscoder{
		streamID:   opts.StreamID,
		processes:  make(map[string]*exec.Cmd),
		cancelFunc: cancel,
	}

	t.activeStreams.Store(opts.StreamID, streamTranscoder)

	// Start transcoding in background
	streamTranscoder.wg.Add(1)
	go func() {
		defer streamTranscoder.wg.Done()
		if err := t.transcodeQuality(ctx, opts); err != nil {
			t.logger.Error("Transcoding failed",
				zap.String("stream_id", opts.StreamID),
				zap.String("quality", opts.Quality.Name),
				zap.Error(err))
		}
	}()

	return nil
}

// StopStream stops transcoding a stream
func (t *Transcoder) StopStream(streamID string) error {
	value, exists := t.activeStreams.Load(streamID)
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}

	streamTranscoder := value.(*StreamTranscoder)
	
	// Cancel context to stop all processes
	streamTranscoder.cancelFunc()
	
	// Wait for all processes to finish
	done := make(chan struct{})
	go func() {
		streamTranscoder.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.logger.Info("Stream transcoding stopped", zap.String("stream_id", streamID))
	case <-time.After(10 * time.Second):
		// Force kill if not stopped
		streamTranscoder.mu.Lock()
		for quality, cmd := range streamTranscoder.processes {
			if cmd.Process != nil {
				cmd.Process.Kill()
				t.logger.Warn("Force killed transcoding process",
					zap.String("stream_id", streamID),
					zap.String("quality", quality))
			}
		}
		streamTranscoder.mu.Unlock()
	}

	t.activeStreams.Delete(streamID)
	return nil
}

// transcodeQuality transcodes a stream to a specific quality
func (t *Transcoder) transcodeQuality(ctx context.Context, opts TranscodeOptions) error {
	// Prepare output paths
	playlistPath := filepath.Join(opts.OutputDir, "playlist.m3u8")
	segmentPattern := filepath.Join(opts.OutputDir, "segment_%d.ts")

	// Build FFmpeg command
	args := t.buildFFmpegArgs(opts, playlistPath, segmentPattern)
	
	cmd := exec.CommandContext(ctx, t.ffmpegPath, args...)
	cmd.Dir = opts.OutputDir
	
	// Set up logging
	cmd.Stdout = &ffmpegLogger{logger: t.logger, streamID: opts.StreamID, level: "info"}
	cmd.Stderr = &ffmpegLogger{logger: t.logger, streamID: opts.StreamID, level: "error"}

	// Store process reference
	if value, exists := t.activeStreams.Load(opts.StreamID); exists {
		streamTranscoder := value.(*StreamTranscoder)
		streamTranscoder.mu.Lock()
		streamTranscoder.processes[opts.Quality.Name] = cmd
		streamTranscoder.mu.Unlock()
	}

	t.logger.Info("Starting FFmpeg transcoding",
		zap.String("stream_id", opts.StreamID),
		zap.String("quality", opts.Quality.Name),
		zap.Strings("args", args))

	// Start FFmpeg
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start FFmpeg: %w", err)
	}

	// Monitor segment generation if callback provided
	if opts.OnSegmentComplete != nil {
		go t.monitorSegments(ctx, opts)
	}

	// Wait for process to complete
	err := cmd.Wait()
	if err != nil && ctx.Err() == nil {
		// Only log as error if not cancelled
		return fmt.Errorf("FFmpeg process failed: %w", err)
	}

	return nil
}

// buildFFmpegArgs builds FFmpeg command arguments
func (t *Transcoder) buildFFmpegArgs(opts TranscodeOptions, playlistPath, segmentPattern string) []string {
	args := []string{
		"-hide_banner",
		"-loglevel", "warning",
	}

	// Input options
	if opts.LowLatency {
		args = append(args,
			"-fflags", "nobuffer",
			"-flags", "low_delay",
			"-strict", "experimental",
		)
	}

	// Input
	args = append(args, "-i", opts.InputURL)

	// Video encoding
	args = append(args,
		"-c:v", t.getVideoCodec(opts.Quality.Codec),
		"-preset", opts.Quality.Preset,
		"-profile:v", opts.Quality.Profile,
		"-level:v", opts.Quality.Level,
		"-b:v", fmt.Sprintf("%dk", opts.Quality.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", int(float64(opts.Quality.Bitrate)*1.5)),
		"-bufsize", fmt.Sprintf("%dk", opts.Quality.Bitrate*2),
		"-r", fmt.Sprintf("%d", opts.Quality.Framerate),
		"-g", fmt.Sprintf("%d", opts.Quality.Framerate*opts.SegmentDuration), // GOP size
		"-keyint_min", fmt.Sprintf("%d", opts.Quality.Framerate),
		"-sc_threshold", "0", // Disable scene change detection
	)

	// Resolution
	if opts.Quality.Width > 0 && opts.Quality.Height > 0 {
		args = append(args,
			"-s", fmt.Sprintf("%dx%d", opts.Quality.Width, opts.Quality.Height),
		)
	}

	// Audio encoding
	args = append(args,
		"-c:a", "aac",
		"-b:a", "128k",
		"-ac", "2",
		"-ar", "48000",
	)

	// HLS output options
	args = append(args,
		"-f", "hls",
		"-hls_time", fmt.Sprintf("%d", opts.SegmentDuration),
		"-hls_list_size", fmt.Sprintf("%d", opts.PlaylistSize),
		"-hls_flags", "delete_segments+append_list",
		"-hls_segment_type", "mpegts",
		"-hls_segment_filename", segmentPattern,
	)

	if opts.LowLatency {
		args = append(args,
			"-hls_flags", "delete_segments+append_list+program_date_time+independent_segments",
			"-hls_playlist_type", "event",
		)
	}

	// Output playlist
	args = append(args, playlistPath)

	return args
}

// getVideoCodec returns the FFmpeg codec name
func (t *Transcoder) getVideoCodec(codec string) string {
	switch codec {
	case "h264":
		return "libx264"
	case "h265", "hevc":
		return "libx265"
	case "av1":
		return "libaom-av1"
	case "vp9":
		return "libvpx-vp9"
	default:
		return "libx264"
	}
}

// monitorSegments monitors for new segments
func (t *Transcoder) monitorSegments(ctx context.Context, opts TranscodeOptions) {
	knownSegments := make(map[string]bool)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			files, err := os.ReadDir(opts.OutputDir)
			if err != nil {
				continue
			}

			for _, file := range files {
				if file.IsDir() || !strings.HasSuffix(file.Name(), ".ts") {
					continue
				}

				if !knownSegments[file.Name()] {
					knownSegments[file.Name()] = true
					segmentPath := filepath.Join(opts.OutputDir, file.Name())
					
					// Call callback
					opts.OnSegmentComplete(segmentPath)
				}
			}
		}
	}
}

// GetStreamInfo gets information about a video stream
func (t *Transcoder) GetStreamInfo(inputURL string) (*StreamInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	args := []string{
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		inputURL,
	}

	cmd := exec.CommandContext(ctx, t.ffprobePath, args...)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w", err)
	}

	// Parse JSON output
	// TODO: Properly parse the ffprobe JSON output
	_ = output // Mark as intentionally unused for now
	
	// For now, return a simple structure
	info := &StreamInfo{
		VideoCodec: "h264",
		AudioCodec: "aac",
		Width:      1920,
		Height:     1080,
		Framerate:  30,
		Bitrate:    5000,
	}

	return info, nil
}

// StreamInfo contains information about a stream
type StreamInfo struct {
	VideoCodec string
	AudioCodec string
	Width      int
	Height     int
	Framerate  float64
	Bitrate    int
	Duration   float64
}

// ffmpegLogger implements io.Writer for FFmpeg output
type ffmpegLogger struct {
	logger   *zap.Logger
	streamID string
	level    string
	buffer   string
}

func (f *ffmpegLogger) Write(p []byte) (n int, err error) {
	f.buffer += string(p)
	
	// Process complete lines
	for {
		idx := strings.Index(f.buffer, "\n")
		if idx == -1 {
			break
		}
		
		line := strings.TrimSpace(f.buffer[:idx])
		f.buffer = f.buffer[idx+1:]
		if line == "" {
			continue
		}
		
		// Log based on level
		if f.level == "error" {
			f.logger.Error("FFmpeg output",
				zap.String("stream_id", f.streamID),
				zap.String("line", line))
		} else {
			f.logger.Debug("FFmpeg output",
				zap.String("stream_id", f.streamID),
				zap.String("line", line))
		}
	}
	
	return len(p), nil
}

// TranscodeFile transcodes a file (for VOD)
func (t *Transcoder) TranscodeFile(inputPath, outputDir string, profiles []QualityProfile) error {
	var wg sync.WaitGroup
	errors := make(chan error, len(profiles))

	for _, profile := range profiles {
		wg.Add(1)
		go func(p QualityProfile) {
			defer wg.Done()
			
			outputPath := filepath.Join(outputDir, p.Name, "index.m3u8")
			if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
				errors <- fmt.Errorf("failed to create output directory: %w", err)
				return
			}

			args := t.buildVODFFmpegArgs(inputPath, outputPath, p)
			cmd := exec.Command(t.ffmpegPath, args...)
			
			if output, err := cmd.CombinedOutput(); err != nil {
				errors <- fmt.Errorf("transcode to %s failed: %w\nOutput: %s", p.Name, err, string(output))
			}
		}(profile)
	}

	wg.Wait()
	close(errors)

	// Collect errors
	var errs []string
	for err := range errors {
		errs = append(errs, err.Error())
	}

	if len(errs) > 0 {
		return fmt.Errorf("transcoding failed: %s", strings.Join(errs, "; "))
	}

	return nil
}

// buildVODFFmpegArgs builds FFmpeg arguments for VOD transcoding
func (t *Transcoder) buildVODFFmpegArgs(inputPath, outputPath string, profile QualityProfile) []string {
	segmentDir := filepath.Dir(outputPath)
	segmentPattern := filepath.Join(segmentDir, "segment_%d.ts")

	return []string{
		"-i", inputPath,
		"-c:v", t.getVideoCodec(profile.Codec),
		"-preset", profile.Preset,
		"-profile:v", profile.Profile,
		"-level:v", profile.Level,
		"-b:v", fmt.Sprintf("%dk", profile.Bitrate),
		"-maxrate", fmt.Sprintf("%dk", int(float64(profile.Bitrate)*1.5)),
		"-bufsize", fmt.Sprintf("%dk", profile.Bitrate*2),
		"-r", fmt.Sprintf("%d", profile.Framerate),
		"-g", fmt.Sprintf("%d", profile.Framerate*t.config.SegmentDuration),
		"-keyint_min", fmt.Sprintf("%d", profile.Framerate),
		"-sc_threshold", "0",
		"-s", fmt.Sprintf("%dx%d", profile.Width, profile.Height),
		"-c:a", "aac",
		"-b:a", "128k",
		"-ac", "2",
		"-ar", "48000",
		"-f", "hls",
		"-hls_time", fmt.Sprintf("%d", t.config.SegmentDuration),
		"-hls_list_size", "0", // Include all segments for VOD
		"-hls_segment_type", "mpegts",
		"-hls_segment_filename", segmentPattern,
		"-hls_playlist_type", "vod",
		outputPath,
	}
}

// HealthCheck verifies that the transcoder is healthy
func (t *Transcoder) HealthCheck() error {
	// Check if ffmpeg is available
	cmd := exec.Command("ffmpeg", "-version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg not available: %w", err)
	}
	
	// Check if storage path is accessible
	if _, err := os.Stat(t.config.StoragePath); err != nil {
		return fmt.Errorf("transcoder storage path not accessible: %w", err)
	}
	
	return nil
}