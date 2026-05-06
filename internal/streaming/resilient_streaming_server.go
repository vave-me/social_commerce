package streaming

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
	
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

// ResilientStreamingServer wraps StreamingServer with recovery and retry capabilities
type ResilientStreamingServer struct {
	*StreamingServer
	resilientOps *ResilientStreamingOperations
	circuits     sync.Map // map[string]*CircuitBreaker for per-stream circuit breakers
}

// NewResilientStreamingServer creates a streaming server with built-in resilience
func NewResilientStreamingServer(config *StreamingConfig, cdnManager *CDNManager, logger *zap.Logger) *ResilientStreamingServer {
	baseServer := NewStreamingServer(config, cdnManager, logger)
	resilientOps := NewResilientStreamingOperations(logger)
	
	return &ResilientStreamingServer{
		StreamingServer: baseServer,
		resilientOps:    resilientOps,
	}
}

// Start starts the server with enhanced error recovery
func (r *ResilientStreamingServer) Start(ctx context.Context) error {
	r.logger.Info("Starting resilient streaming server",
		zap.Int("ingest_port", r.config.IngestPort),
		zap.Int("streaming_port", r.config.StreamingPort))

	// Start ingest servers with recovery
	if r.config.RTMPEnabled {
		go r.resilientOps.ProcessStreamWithRecovery("rtmp-server", func() error {
			r.startRTMPServer(ctx)
			return nil
		})
	}
	if r.config.SRTEnabled {
		go r.resilientOps.ProcessStreamWithRecovery("srt-server", func() error {
			r.startSRTServer(ctx)
			return nil
		})
	}
	if r.config.WebRTCEnabled {
		go r.resilientOps.ProcessStreamWithRecovery("webrtc-server", func() error {
			r.startWebRTCServer(ctx)
			return nil
		})
	}

	// Set up HTTP server with recovery middleware
	router := mux.NewRouter()
	r.setupHTTPRoutes(router)
	
	// Add recovery middleware as the first middleware
	router.Use(r.recoveryMiddleware)
	router.Use(r.corsMiddleware)
	router.Use(r.loggingMiddleware)
	router.Use(r.metricsMiddleware)
	
	r.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", r.config.StreamingPort),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start HTTP server with recovery
	go r.resilientOps.ProcessStreamWithRecovery("http-server", func() error {
		r.logger.Info("HTTP server starting", zap.String("addr", r.httpServer.Addr))
		if err := r.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("HTTP server error: %w", err)
		}
		return nil
	})

	// Start background tasks with recovery
	go r.resilientOps.MonitorStreamHealth(ctx, "segment-cleanup", func() error {
		r.cleanupOldSegments(ctx)
		return nil
	})
	
	go r.resilientOps.MonitorStreamHealth(ctx, "stream-monitor", func() error {
		r.monitorStreams(ctx)
		return nil
	})

	<-ctx.Done()
	return r.Stop()
}

// StartStream starts a stream with full error recovery
func (r *ResilientStreamingServer) StartStream(streamID, streamKey, userID, ingestProtocol string) error {
	// Create a circuit breaker for this stream
	cb := NewStreamCircuitBreaker(5, 30*time.Second)
	r.circuits.Store(streamID, cb)
	
	ctx := context.Background()
	
	return r.resilientOps.StartStreamWithRecovery(ctx, streamID, func() error {
		return r.StreamingServer.StartStream(streamID, streamKey, userID, ingestProtocol)
	})
}

// StopStream stops a stream with graceful error handling
func (r *ResilientStreamingServer) StopStream(streamID string) error {
	ctx := context.Background()
	
	// Remove circuit breaker
	defer r.circuits.Delete(streamID)
	
	return r.resilientOps.StopStreamGracefully(ctx, streamID, func() error {
		return r.StreamingServer.StopStream(streamID)
	})
}

// processStream handles stream processing with recovery
func (r *ResilientStreamingServer) processStream(streamID string) {
	ctx := context.Background()
	
	r.resilientOps.ProcessStreamWithRecovery(streamID, func() error {
		value, exists := r.activeStreams.Load(streamID)
		if !exists {
			return fmt.Errorf("stream %s not found", streamID)
		}
		
		stream := value.(*ActiveStream)
		
		// Update status
		stream.mu.Lock()
		stream.Status = StreamStatusLive
		stream.mu.Unlock()
		
		// Process each quality profile with recovery
		var wg sync.WaitGroup
		errChan := make(chan error, len(r.config.QualityProfiles))
		
		for _, profile := range r.config.QualityProfiles {
			wg.Add(1)
			go func(p QualityProfile) {
				defer wg.Done()
				
				err := r.resilientOps.TranscodeWithRetry(ctx, streamID, func() error {
					r.processQualityProfile(streamID, p)
					return nil
				})
				
				if err != nil {
					errChan <- fmt.Errorf("quality %s: %w", p.Name, err)
				}
			}(profile)
		}
		
		wg.Wait()
		close(errChan)
		
		// Check for errors
		var errs []error
		for err := range errChan {
			errs = append(errs, err)
		}
		
		if len(errs) > 0 {
			r.logger.Error("Some quality profiles failed",
				zap.String("stream_id", streamID),
				zap.Int("failed_count", len(errs)))
		}
		
		// Update status
		stream.mu.Lock()
		stream.Status = StreamStatusStopped
		stream.mu.Unlock()
		
		return nil
	})
}

// handleNewSegment handles segment with retry for CDN upload
func (r *ResilientStreamingServer) handleNewSegment(streamID, quality, segmentPath string) {
	// Call base implementation for local operations
	r.StreamingServer.handleNewSegment(streamID, quality, segmentPath)
	
	// Add resilient CDN upload if enabled
	if r.config.CDNUploadEnabled && r.cdnManager != nil {
		ctx := context.Background()
		
		go r.resilientOps.UploadSegmentWithRetry(ctx, streamID, segmentPath, func() error {
			return r.cdnManager.UploadSegment(streamID, quality, segmentPath, func(err error) {
				if err != nil {
					r.logger.Error("CDN upload callback error",
						zap.String("stream_id", streamID),
						zap.String("segment", segmentPath),
						zap.Error(err))
				}
			})
		})
	}
}

// recoveryMiddleware adds panic recovery to HTTP handlers
func (r *ResilientStreamingServer) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				r.logger.Error("HTTP handler panic",
					zap.String("path", req.URL.Path),
					zap.String("method", req.Method),
					zap.Any("panic", err))
				
				// Return 500 error
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		
		next.ServeHTTP(w, req)
	})
}

// handleStreamOperationWithCircuitBreaker executes stream operations with circuit breaker
func (r *ResilientStreamingServer) handleStreamOperationWithCircuitBreaker(streamID string, operation func() error) error {
	cbInterface, exists := r.circuits.Load(streamID)
	if !exists {
		// No circuit breaker, execute directly
		return operation()
	}
	
	cb := cbInterface.(*StreamCircuitBreaker)
	return cb.Execute(operation)
}

// HealthCheck performs a comprehensive health check
func (r *ResilientStreamingServer) HealthCheck() error {
	checks := []struct {
		name string
		fn   func() error
	}{
		{
			name: "storage",
			fn: func() error {
				// Check if storage is accessible
				return r.segmentStore.HealthCheck()
			},
		},
		{
			name: "transcoder",
			fn: func() error {
				// Check if transcoder is healthy
				return r.transcoder.HealthCheck()
			},
		},
		{
			name: "cdn",
			fn: func() error {
				if r.cdnManager != nil {
					return r.cdnManager.HealthCheck()
				}
				return nil
			},
		},
	}
	
	var errors []error
	for _, check := range checks {
		if err := r.resilientOps.StreamHealthCheck(check.name, check.fn); err != nil {
			errors = append(errors, fmt.Errorf("%s: %w", check.name, err))
		}
	}
	
	if len(errors) > 0 {
		return fmt.Errorf("health check failed: %v", errors)
	}
	
	return nil
}

// GracefulRestart performs a graceful restart of a stream
func (r *ResilientStreamingServer) GracefulRestart(streamID string) error {
	value, exists := r.activeStreams.Load(streamID)
	if !exists {
		return fmt.Errorf("stream %s not found", streamID)
	}
	
	stream := value.(*ActiveStream)
	
	r.logger.Info("Performing graceful restart",
		zap.String("stream_id", streamID))
	
	// Save current state
	streamKey := stream.StreamKey
	userID := stream.UserID
	protocol := stream.IngestProtocol
	
	// Stop the stream gracefully
	if err := r.StopStream(streamID); err != nil {
		return fmt.Errorf("failed to stop stream: %w", err)
	}
	
	// Wait a moment for cleanup
	time.Sleep(2 * time.Second)
	
	// Restart the stream
	if err := r.StartStream(streamID, streamKey, userID, protocol); err != nil {
		return fmt.Errorf("failed to restart stream: %w", err)
	}
	
	r.logger.Info("Stream restarted successfully",
		zap.String("stream_id", streamID))
	
	return nil
}