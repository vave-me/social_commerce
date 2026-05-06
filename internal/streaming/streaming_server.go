package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

// StreamingServer handles live stream ingestion and distribution
type StreamingServer struct {
	config            *StreamingConfig
	manifestGenerator *ManifestGenerator
	segmentStore      *SegmentStore
	cdnManager        *CDNManager
	transcoder        *Transcoder
	activeStreams     sync.Map // map[string]*ActiveStream
	httpServer        *http.Server
	logger            *zap.Logger
	metrics           *StreamingMetrics
}

// StreamingConfig contains server configuration
type StreamingConfig struct {
	// Server ports
	IngestPort    int
	StreamingPort int
	
	// Protocol support
	RTMPEnabled   bool
	SRTEnabled    bool
	WebRTCEnabled bool
	HLSEnabled    bool
	DASHEnabled   bool
	
	// Streaming settings
	SegmentDuration  int // seconds
	PlaylistSize     int // number of segments
	StoragePath      string
	CDNUploadEnabled bool
	LowLatencyMode   bool
	DVRWindowMinutes int
	
	// Transcoding settings
	FFmpegPath string // Path to FFmpeg binary
	
	// Quality profiles
	QualityProfiles []QualityProfile
	
	// Security
	RequireAuth     bool
	AllowedOrigins  []string
	StreamKeyLength int
}

// QualityProfile defines encoding settings for different qualities
type QualityProfile struct {
	Name         string
	Width        int
	Height       int
	Bitrate      int    // kbps for video
	AudioBitrate int    // kbps for audio
	Framerate    int    // fps
	Codec        string // h264, h265, av1
	Profile      string // baseline, main, high
	Level        string // 3.0, 3.1, 4.0, 4.1
	Preset       string // ultrafast, superfast, veryfast, faster, fast, medium, slow
	Resolution   string // "1920x1080", "1280x720", etc.
}

// ActiveStream represents a currently live stream
type ActiveStream struct {
	StreamID          string
	StreamKey         string
	UserID            string
	IngestProtocol    string
	StartTime         time.Time
	CurrentViewers    int64
	PeakViewers       int64
	SegmentsGenerated int64
	BytesIngested     int64
	LastSegmentTime   time.Time
	Status            StreamStatus
	mu                sync.RWMutex
	
	// Stream statistics
	Stats StreamingStats
}

// StreamingStats holds stream statistics
type StreamingStats struct {
	ManifestRequests int64
	SegmentRequests  int64
	ErrorCount       int64
	BufferingEvents  int64
	QualitySwitches  int64
	AverageBitrate   int64
	CurrentBitrate   int64
	DroppedFrames    int64
	TotalSegments    int64
	BitrateChanges   int64
	TotalBandwidth   int64
}

// StreamStatus represents the status of a stream
type StreamStatus string

const (
	StreamStatusStarting StreamStatus = "starting"
	StreamStatusLive     StreamStatus = "live"
	StreamStatusStopping StreamStatus = "stopping"
	StreamStatusStopped  StreamStatus = "stopped"
	StreamStatusError    StreamStatus = "error"
)

// StreamingMetrics tracks server metrics
type StreamingMetrics struct {
	TotalStreams      int64
	ActiveStreams     int64
	TotalViewers      int64
	BytesTransferred  int64
	SegmentsGenerated int64
	FailedStreams     int64
	TotalSegments     int64
	CurrentViewers    int64
	TotalBandwidth    int64
}

// NewStreamingServer creates a new streaming server
func NewStreamingServer(config *StreamingConfig, cdnManager *CDNManager, logger *zap.Logger) *StreamingServer {
	if config.SegmentDuration == 0 {
		config.SegmentDuration = 4
	}
	if config.PlaylistSize == 0 {
		config.PlaylistSize = 10
	}
	if config.DVRWindowMinutes == 0 {
		config.DVRWindowMinutes = 120
	}
	if config.StreamKeyLength == 0 {
		config.StreamKeyLength = 32
	}
	
	// Set default quality profiles if not provided
	if len(config.QualityProfiles) == 0 {
		config.QualityProfiles = getDefaultQualityProfiles()
	}

	return &StreamingServer{
		config:            config,
		manifestGenerator: NewManifestGenerator(config),
		segmentStore:      NewSegmentStore(config.StoragePath, logger),
		cdnManager:        cdnManager,
		transcoder:        NewTranscoder(config, logger),
		logger:            logger,
		metrics:           &StreamingMetrics{},
	}
}

// Start starts the streaming server
func (s *StreamingServer) Start(ctx context.Context) error {
	s.logger.Info("Starting streaming server",
		zap.Int("ingest_port", s.config.IngestPort),
		zap.Int("streaming_port", s.config.StreamingPort))

	// Start ingest servers
	if s.config.RTMPEnabled {
		go s.startRTMPServer(ctx)
	}
	if s.config.SRTEnabled {
		go s.startSRTServer(ctx)
	}
	if s.config.WebRTCEnabled {
		go s.startWebRTCServer(ctx)
	}

	// Start HTTP server for HLS/DASH delivery
	router := mux.NewRouter()
	s.setupHTTPRoutes(router)

	// Add middleware
	router.Use(s.corsMiddleware)
	router.Use(s.loggingMiddleware)
	router.Use(s.metricsMiddleware)

	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.StreamingPort),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start HTTP server
	go func() {
		s.logger.Info("HTTP server starting", zap.String("addr", s.httpServer.Addr))
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("HTTP server error", zap.Error(err))
		}
	}()

	// Start background tasks
	go s.cleanupOldSegments(ctx)
	go s.monitorStreams(ctx)

	<-ctx.Done()
	return s.Stop()
}

// Stop stops the streaming server gracefully
func (s *StreamingServer) Stop() error {
	s.logger.Info("Stopping streaming server")
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop all active streams
	s.activeStreams.Range(func(key, value interface{}) bool {
		streamID := key.(string)
		if err := s.StopStream(streamID); err != nil {
			s.logger.Error("Failed to stop stream", 
				zap.String("stream_id", streamID),
				zap.Error(err))
		}
		return true
	})

	// Shutdown HTTP server
	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			s.logger.Error("HTTP server shutdown error", zap.Error(err))
			return err
		}
	}

	s.logger.Info("Streaming server stopped")
	return nil
}

// StartStream begins processing a new live stream
func (s *StreamingServer) StartStream(streamID, streamKey, userID, ingestProtocol string) error {
	s.logger.Info("Starting stream",
		zap.String("stream_id", streamID),
		zap.String("user_id", userID),
		zap.String("protocol", ingestProtocol))

	// Check if stream already exists
	if _, exists := s.activeStreams.Load(streamID); exists {
		return fmt.Errorf("stream %s already active", streamID)
	}

	// Validate stream key
	if len(streamKey) < s.config.StreamKeyLength {
		return fmt.Errorf("invalid stream key")
	}

	// Create stream directory
	streamDir := filepath.Join(s.config.StoragePath, streamID)
	if err := os.MkdirAll(streamDir, 0755); err != nil {
		return fmt.Errorf("failed to create stream directory: %w", err)
	}

	activeStream := &ActiveStream{
		StreamID:       streamID,
		StreamKey:      streamKey,
		UserID:         userID,
		IngestProtocol: ingestProtocol,
		StartTime:      time.Now(),
		Status:         StreamStatusStarting,
	}

	s.activeStreams.Store(streamID, activeStream)
	atomic.AddInt64(&s.metrics.ActiveStreams, 1)
	atomic.AddInt64(&s.metrics.TotalStreams, 1)

	// Start transcoding pipeline
	go s.processStream(streamID)

	return nil
}

// StopStream stops processing a live stream
func (s *StreamingServer) StopStream(streamID string) error {
	s.logger.Info("Stopping stream", zap.String("stream_id", streamID))

	value, exists := s.activeStreams.Load(streamID)
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}

	stream := value.(*ActiveStream)
	stream.mu.Lock()
	stream.Status = StreamStatusStopping
	stream.mu.Unlock()

	// Stop transcoding
	s.transcoder.StopStream(streamID)

	// Remove from active streams
	s.activeStreams.Delete(streamID)
	atomic.AddInt64(&s.metrics.ActiveStreams, -1)

	// Generate final manifest
	s.generateFinalManifest(streamID)

	s.logger.Info("Stream stopped",
		zap.String("stream_id", streamID),
		zap.Duration("duration", time.Since(stream.StartTime)))

	return nil
}

// processStream handles the transcoding and segmentation pipeline
func (s *StreamingServer) processStream(streamID string) {
	defer func() {
		if r := recover(); r != nil {
			s.logger.Error("Stream processing panic",
				zap.String("stream_id", streamID),
				zap.Any("panic", r))
		}
	}()

	value, exists := s.activeStreams.Load(streamID)
	if !exists {
		return
	}
	
	stream := value.(*ActiveStream)
	
	// Update status
	stream.mu.Lock()
	stream.Status = StreamStatusLive
	stream.mu.Unlock()

	// Start transcoding for each quality profile
	var wg sync.WaitGroup
	for _, profile := range s.config.QualityProfiles {
		wg.Add(1)
		go func(p QualityProfile) {
			defer wg.Done()
			s.processQualityProfile(streamID, p)
		}(profile)
	}

	wg.Wait()
	
	// Update status
	stream.mu.Lock()
	stream.Status = StreamStatusStopped
	stream.mu.Unlock()
}

// processQualityProfile handles transcoding for a specific quality
func (s *StreamingServer) processQualityProfile(streamID string, profile QualityProfile) {
	outputDir := filepath.Join(s.config.StoragePath, streamID, profile.Name)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		s.logger.Error("Failed to create quality directory",
			zap.String("stream_id", streamID),
			zap.String("quality", profile.Name),
			zap.Error(err))
		return
	}

	// Configure transcoding options
	opts := TranscodeOptions{
		StreamID:        streamID,
		OutputDir:       outputDir,
		Quality:         profile,
		SegmentDuration: s.config.SegmentDuration,
		PlaylistSize:    s.config.PlaylistSize,
		LowLatency:      s.config.LowLatencyMode,
	}

	// Set up segment callback
	opts.OnSegmentComplete = func(segmentPath string) {
		s.handleNewSegment(streamID, profile.Name, segmentPath)
	}

	// Start transcoding
	if err := s.transcoder.TranscodeStream(opts); err != nil {
		s.logger.Error("Transcoding failed",
			zap.String("stream_id", streamID),
			zap.String("quality", profile.Name),
			zap.Error(err))
	}
}

// handleNewSegment handles a newly generated segment
func (s *StreamingServer) handleNewSegment(streamID, quality, segmentPath string) {
	// Update metrics
	atomic.AddInt64(&s.metrics.SegmentsGenerated, 1)
	
	// Update stream info
	if value, exists := s.activeStreams.Load(streamID); exists {
		stream := value.(*ActiveStream)
		stream.mu.Lock()
		stream.SegmentsGenerated++
		stream.LastSegmentTime = time.Now()
		stream.mu.Unlock()
	}

	// Upload to CDN if enabled
	if s.config.CDNUploadEnabled && s.cdnManager != nil {
		err := s.cdnManager.UploadSegment(streamID, quality, segmentPath, func(err error) {
			if err != nil {
				s.logger.Error("CDN upload failed",
					zap.String("stream_id", streamID),
					zap.String("segment", filepath.Base(segmentPath)),
					zap.Error(err))
			}
		})
		
		if err != nil {
			s.logger.Error("Failed to queue segment upload",
				zap.String("stream_id", streamID),
				zap.String("segment", filepath.Base(segmentPath)),
				zap.Error(err))
		}
	}
}

// setupHTTPRoutes configures HTTP endpoints
func (s *StreamingServer) setupHTTPRoutes(router *mux.Router) {
	// HLS endpoints
	if s.config.HLSEnabled {
		router.HandleFunc("/hls/{streamID}/master.m3u8", s.handleMasterPlaylist).Methods("GET")
		router.HandleFunc("/hls/{streamID}/{quality}/playlist.m3u8", s.handlePlaylist).Methods("GET")
		router.HandleFunc("/hls/{streamID}/{quality}/{segment}", s.handleSegment).Methods("GET")
	}

	// DASH endpoints
	if s.config.DASHEnabled {
		router.HandleFunc("/dash/{streamID}/manifest.mpd", s.handleDASHManifest).Methods("GET")
		router.HandleFunc("/dash/{streamID}/{quality}/{segment}", s.handleDASHSegment).Methods("GET")
	}

	// API endpoints
	router.HandleFunc("/api/streams/{streamID}/info", s.handleStreamInfo).Methods("GET")
	router.HandleFunc("/api/streams/{streamID}/stats", s.handleStreamStats).Methods("GET")
	
	// Health check
	router.HandleFunc("/health", s.handleHealth).Methods("GET")
	router.HandleFunc("/metrics", s.handleMetrics).Methods("GET")
}

// Middleware functions
func (s *StreamingServer) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		
		// Check if origin is allowed
		allowed := false
		if len(s.config.AllowedOrigins) == 0 {
			allowed = true // Allow all if not configured
		} else {
			for _, allowedOrigin := range s.config.AllowedOrigins {
				if allowedOrigin == "*" || allowedOrigin == origin {
					allowed = true
					break
				}
			}
		}
		
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "3600")
		}
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

func (s *StreamingServer) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Wrap response writer to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(wrapped, r)
		
		duration := time.Since(start)
		s.logger.Debug("HTTP request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", wrapped.statusCode),
			zap.Duration("duration", duration),
			zap.String("remote_addr", r.RemoteAddr))
	})
}

func (s *StreamingServer) metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)
		
		// Track bytes transferred
		if wrapped.bytesWritten > 0 {
			atomic.AddInt64(&s.metrics.BytesTransferred, wrapped.bytesWritten)
		}
	})
}

// HTTP handlers
func (s *StreamingServer) handleMasterPlaylist(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["streamID"]

	value, exists := s.activeStreams.Load(streamID)
	if !exists {
		http.Error(w, "Stream not found", http.StatusNotFound)
		return
	}

	stream := value.(*ActiveStream)
	if stream.Status != StreamStatusLive {
		http.Error(w, "Stream not live", http.StatusServiceUnavailable)
		return
	}

	// Generate master playlist
	masterPlaylist := s.manifestGenerator.GenerateMasterPlaylist(streamID, s.config.QualityProfiles)

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Write([]byte(masterPlaylist))
}

func (s *StreamingServer) handlePlaylist(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["streamID"]
	quality := vars["quality"]

	playlistPath := filepath.Join(s.config.StoragePath, streamID, quality, "playlist.m3u8")

	if _, err := os.Stat(playlistPath); os.IsNotExist(err) {
		http.Error(w, "Playlist not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	http.ServeFile(w, r, playlistPath)
}

func (s *StreamingServer) handleSegment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["streamID"]
	quality := vars["quality"]
	segment := vars["segment"]

	// Validate segment name
	if !strings.HasSuffix(segment, ".ts") && !strings.HasSuffix(segment, ".m4s") {
		http.Error(w, "Invalid segment", http.StatusBadRequest)
		return
	}

	segmentPath := filepath.Join(s.config.StoragePath, streamID, quality, segment)

	// Check if segment exists locally
	if _, err := os.Stat(segmentPath); os.IsNotExist(err) {
		// Try to redirect to CDN
		if s.cdnManager != nil && s.config.CDNUploadEnabled {
			cdnURL := s.cdnManager.GetSegmentURL(streamID, quality, segment)
			http.Redirect(w, r, cdnURL, http.StatusFound)
			return
		}
		http.Error(w, "Segment not found", http.StatusNotFound)
		return
	}

	// Update viewer count
	s.updateViewerCount(streamID, r.RemoteAddr)

	w.Header().Set("Content-Type", "video/mp2t")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeFile(w, r, segmentPath)
}

func (s *StreamingServer) handleStreamInfo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["streamID"]

	value, exists := s.activeStreams.Load(streamID)
	if !exists {
		http.Error(w, "Stream not found", http.StatusNotFound)
		return
	}

	stream := value.(*ActiveStream)
	stream.mu.RLock()
	info := map[string]interface{}{
		"streamId":          stream.StreamID,
		"userId":            stream.UserID,
		"status":            string(stream.Status),
		"startTime":         stream.StartTime,
		"currentViewers":    stream.CurrentViewers,
		"peakViewers":       stream.PeakViewers,
		"segmentsGenerated": stream.SegmentsGenerated,
		"lastSegmentTime":   stream.LastSegmentTime,
		"duration":          time.Since(stream.StartTime).Seconds(),
	}
	stream.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func (s *StreamingServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status": "healthy",
		"uptime": time.Since(startTime).Seconds(),
		"activeStreams": atomic.LoadInt64(&s.metrics.ActiveStreams),
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// Helper functions
func (s *StreamingServer) updateViewerCount(streamID, remoteAddr string) {
	// Simple viewer tracking - in production, use more sophisticated tracking
	if value, exists := s.activeStreams.Load(streamID); exists {
		stream := value.(*ActiveStream)
		stream.mu.Lock()
		stream.CurrentViewers++
		if stream.CurrentViewers > stream.PeakViewers {
			stream.PeakViewers = stream.CurrentViewers
		}
		stream.mu.Unlock()
		
		atomic.AddInt64(&s.metrics.TotalViewers, 1)
	}
}

func (s *StreamingServer) cleanupOldSegments(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.segmentStore.CleanupOldSegments(s.config.DVRWindowMinutes)
		}
	}
}

func (s *StreamingServer) monitorStreams(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.activeStreams.Range(func(key, value interface{}) bool {
				stream := value.(*ActiveStream)
				stream.mu.RLock()
				lastSegment := stream.LastSegmentTime
				stream.mu.RUnlock()
				
				// Check if stream is stale (no new segments for 30 seconds)
				if time.Since(lastSegment) > 30*time.Second && stream.Status == StreamStatusLive {
					s.logger.Warn("Stream appears stale",
						zap.String("stream_id", stream.StreamID),
						zap.Duration("since_last_segment", time.Since(lastSegment)))
				}
				
				return true
			})
		}
	}
}

func (s *StreamingServer) generateFinalManifest(streamID string) {
	// Generate final VOD manifest after stream ends
	// This would create a complete manifest for the entire stream
}

// Response writer wrapper
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int64
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(data []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(data)
	rw.bytesWritten += int64(n)
	return n, err
}

// getDefaultQualityProfiles returns standard quality profiles
func getDefaultQualityProfiles() []QualityProfile {
	return []QualityProfile{
		{
			Name:       "1080p",
			Width:      1920,
			Height:     1080,
			Bitrate:    8000,
			Framerate:  60,
			Codec:      "h264",
			Profile:    "high",
			Level:      "4.2",
			Preset:     "fast",
			Resolution: "1920x1080",
		},
		{
			Name:       "720p",
			Width:      1280,
			Height:     720,
			Bitrate:    4000,
			Framerate:  60,
			Codec:      "h264",
			Profile:    "main",
			Level:      "4.0",
			Preset:     "fast",
			Resolution: "1280x720",
		},
		{
			Name:       "480p",
			Width:      854,
			Height:     480,
			Bitrate:    2000,
			Framerate:  30,
			Codec:      "h264",
			Profile:    "main",
			Level:      "3.1",
			Preset:     "fast",
			Resolution: "854x480",
		},
		{
			Name:       "360p",
			Width:      640,
			Height:     360,
			Bitrate:    1000,
			Framerate:  30,
			Codec:      "h264",
			Profile:    "baseline",
			Level:      "3.0",
			Preset:     "veryfast",
			Resolution: "640x360",
		},
	}
}

var (
	startTime = time.Now()
)

// startRTMPServer starts the RTMP ingest server
func (s *StreamingServer) startRTMPServer(ctx context.Context) {
	s.logger.Info("Starting RTMP server", zap.Int("port", s.config.IngestPort))
	
	// Create and start the production RTMP server
	rtmpServer := NewRTMPServer(s.config, s.logger, s)
	
	// Start the server
	if err := rtmpServer.Start(ctx); err != nil {
		s.logger.Error("Failed to start RTMP server", zap.Error(err))
		return
	}
	
	// Wait for context cancellation
	<-ctx.Done()
	
	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	if err := rtmpServer.Shutdown(shutdownCtx); err != nil {
		s.logger.Error("RTMP server shutdown error", zap.Error(err))
	}
	
	s.logger.Info("RTMP server stopped")
}

// startSRTServer starts the SRT ingest server
func (s *StreamingServer) startSRTServer(ctx context.Context) {
	s.logger.Info("Starting SRT server", zap.Int("port", s.config.IngestPort+1))
	
	// TODO: Implement SRT server using a library like github.com/haivision/srtgo
	// For now, just log and wait for context cancellation
	<-ctx.Done()
	s.logger.Info("SRT server stopped")
}

// startWebRTCServer starts the WebRTC ingest server
func (s *StreamingServer) startWebRTCServer(ctx context.Context) {
	s.logger.Info("Starting WebRTC server", zap.Int("port", s.config.IngestPort+2))
	
	// TODO: Implement WebRTC server using a library like github.com/pion/webrtc
	// For now, just log and wait for context cancellation
	<-ctx.Done()
	s.logger.Info("WebRTC server stopped")
}

// handleDASHManifest serves DASH MPD manifests
func (s *StreamingServer) handleDASHManifest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["streamId"]
	
	s.logger.Debug("Serving DASH manifest", zap.String("stream_id", streamID))
	
	activeStream, ok := s.activeStreams.Load(streamID)
	if !ok {
		http.Error(w, "Stream not found", http.StatusNotFound)
		return
	}
	
	stream := activeStream.(*ActiveStream)
	
	// Generate DASH manifest
	// Get quality profiles from configuration
	qualityProfiles := s.config.QualityProfiles
	if qualityProfiles == nil {
		// Use default profiles
		qualityProfiles = []QualityProfile{
			{Name: "1080p", Resolution: "1920x1080", Bitrate: 5000, Framerate: 30, Width: 1920, Height: 1080},
			{Name: "720p", Resolution: "1280x720", Bitrate: 2500, Framerate: 30, Width: 1280, Height: 720},
			{Name: "480p", Resolution: "854x480", Bitrate: 1000, Framerate: 30, Width: 854, Height: 480},
		}
	}
	
	manifest := s.manifestGenerator.GenerateDASHManifest(
		streamID,
		qualityProfiles,
		true, // isLive
	)
	
	w.Header().Set("Content-Type", "application/dash+xml")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	
	if _, err := w.Write([]byte(manifest)); err != nil {
		s.logger.Error("Failed to write DASH manifest",
			zap.String("stream_id", streamID),
			zap.Error(err))
	}
	
	// Update metrics
	atomic.AddInt64(&stream.Stats.ManifestRequests, 1)
}

// handleDASHSegment serves DASH segments
func (s *StreamingServer) handleDASHSegment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["streamId"]
	quality := vars["quality"]
	segment := vars["segment"]
	
	s.logger.Debug("Serving DASH segment",
		zap.String("stream_id", streamID),
		zap.String("quality", quality),
		zap.String("segment", segment))
	
	// Serve segment similar to HLS segments
	segmentPath := filepath.Join(s.config.StoragePath, streamID, quality, segment)
	
	// Check if file exists
	if _, err := os.Stat(segmentPath); os.IsNotExist(err) {
		http.Error(w, "Segment not found", http.StatusNotFound)
		return
	}
	
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	
	http.ServeFile(w, r, segmentPath)
}

// handleStreamStats returns stream statistics
func (s *StreamingServer) handleStreamStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	streamID := vars["streamId"]
	
	activeStream, ok := s.activeStreams.Load(streamID)
	if !ok {
		http.Error(w, "Stream not found", http.StatusNotFound)
		return
	}
	
	stream := activeStream.(*ActiveStream)
	
	stats := map[string]interface{}{
		"streamId":          streamID,
		"status":            string(stream.Status),
		"startTime":         stream.StartTime,
		"duration":          time.Since(stream.StartTime).Seconds(),
		"currentViewers":    atomic.LoadInt64(&stream.CurrentViewers),
		"peakViewers":       atomic.LoadInt64(&stream.PeakViewers),
		"totalSegments":     atomic.LoadInt64(&stream.Stats.TotalSegments),
		"manifestRequests":  atomic.LoadInt64(&stream.Stats.ManifestRequests),
		"segmentRequests":   atomic.LoadInt64(&stream.Stats.SegmentRequests),
		"droppedFrames":     atomic.LoadInt64(&stream.Stats.DroppedFrames),
		"bitrateChanges":    atomic.LoadInt64(&stream.Stats.BitrateChanges),
		"bufferingEvents":   atomic.LoadInt64(&stream.Stats.BufferingEvents),
		"totalBandwidth":    atomic.LoadInt64(&stream.Stats.TotalBandwidth),
		"errorCount":        atomic.LoadInt64(&stream.Stats.ErrorCount),
	}
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		s.logger.Error("Failed to encode stream stats",
			zap.String("stream_id", streamID),
			zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// handleMetrics returns server metrics in Prometheus format
func (s *StreamingServer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	// Return metrics in Prometheus text format
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	
	// Active streams
	fmt.Fprintf(w, "# HELP streaming_active_streams Number of active streams\n")
	fmt.Fprintf(w, "# TYPE streaming_active_streams gauge\n")
	fmt.Fprintf(w, "streaming_active_streams %d\n", atomic.LoadInt64(&s.metrics.ActiveStreams))
	
	// Total streams
	fmt.Fprintf(w, "# HELP streaming_total_streams Total number of streams started\n")
	fmt.Fprintf(w, "# TYPE streaming_total_streams counter\n")
	fmt.Fprintf(w, "streaming_total_streams %d\n", atomic.LoadInt64(&s.metrics.TotalStreams))
	
	// Failed streams
	fmt.Fprintf(w, "# HELP streaming_failed_streams Total number of failed streams\n")
	fmt.Fprintf(w, "# TYPE streaming_failed_streams counter\n")
	fmt.Fprintf(w, "streaming_failed_streams %d\n", atomic.LoadInt64(&s.metrics.FailedStreams))
	
	// Total segments
	fmt.Fprintf(w, "# HELP streaming_total_segments Total number of segments created\n")
	fmt.Fprintf(w, "# TYPE streaming_total_segments counter\n")
	fmt.Fprintf(w, "streaming_total_segments %d\n", atomic.LoadInt64(&s.metrics.TotalSegments))
	
	// Total viewers
	fmt.Fprintf(w, "# HELP streaming_total_viewers Total number of viewers\n")
	fmt.Fprintf(w, "# TYPE streaming_total_viewers counter\n")
	fmt.Fprintf(w, "streaming_total_viewers %d\n", atomic.LoadInt64(&s.metrics.TotalViewers))
	
	// Current viewers
	fmt.Fprintf(w, "# HELP streaming_current_viewers Current number of viewers\n")
	fmt.Fprintf(w, "# TYPE streaming_current_viewers gauge\n")
	fmt.Fprintf(w, "streaming_current_viewers %d\n", atomic.LoadInt64(&s.metrics.CurrentViewers))
	
	// Total bandwidth
	fmt.Fprintf(w, "# HELP streaming_total_bandwidth_bytes Total bandwidth consumed in bytes\n")
	fmt.Fprintf(w, "# TYPE streaming_total_bandwidth_bytes counter\n")
	fmt.Fprintf(w, "streaming_total_bandwidth_bytes %d\n", atomic.LoadInt64(&s.metrics.TotalBandwidth))
}