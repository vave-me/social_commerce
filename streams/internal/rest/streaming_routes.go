package rest

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"middleman/internal/di"

	"middleman/streams/internal/constants"
	"middleman/streams/internal/hls"
)

// RegisterStreamingRoutes registers all streaming-related HTTP routes
// This includes HLS endpoints, health checks, and streaming management
func RegisterStreamingRoutes(container di.Container, mux *chi.Mux, logger zerolog.Logger) error {
	// Check if streaming is enabled
	streamingEnabled := os.Getenv("STREAMING_ENABLED") == "true"

	if !streamingEnabled {
		// Register a simple health check endpoint when streaming is disabled
		registerDisabledStreamingHealth(mux, logger)
		return nil
	}

	// Get HLS handler from container - it should have been registered in initializeStreaming
	handlerIface := container.Get(constants.HLSHandlerKey)
	if handlerIface == nil {
		logger.Warn().Msg("HLS handler not found in container, streaming might not be properly initialized")
		registerDisabledStreamingHealth(mux, logger)
		return nil
	}

	handler, ok := handlerIface.(*hls.Handler)
	if !ok || handler == nil {
		logger.Error().Msg("HLS handler type assertion failed")
		registerDisabledStreamingHealth(mux, logger)
		return nil
	}

	// Register HLS routes
	registerHLSRoutes(mux, handler, logger)

	// Register ingest management routes
	registerIngestRoutes(mux, handler, logger)

	// Register health check
	registerStreamingHealth(mux, handler, logger)

	logger.Info().Msg("Streaming routes registered successfully")
	return nil
}

// registerHLSRoutes registers all HLS streaming endpoints
func registerHLSRoutes(mux *chi.Mux, handler *hls.Handler, logger zerolog.Logger) {
	// VOD HLS routes under /api/streams/hls
	mux.Get("/api/streams/hls/{streamID}/master.m3u8", handler.ServeMasterPlaylist)
	mux.Get("/api/streams/hls/{streamID}/{quality}/playlist.m3u8", handler.ServeMediaPlaylist)
	mux.Get("/api/streams/hls/{streamID}/{quality}/{segment}", handler.ServeSegment)
	mux.Get("/api/streams/hls/{streamID}/thumbnail.jpg", handler.ServeThumbnail)

	// Live HLS routes under /api/streams/hls/live
	mux.Get("/api/streams/hls/live/{streamID}/index.m3u8", handler.ServeLiveMasterPlaylist)
	mux.Get("/api/streams/hls/live/{streamID}/{quality}/live.m3u8", handler.ServeLiveMediaPlaylist)

	logger.Debug().Msg("HLS routes registered")
}

// registerIngestRoutes registers stream ingest management endpoints
func registerIngestRoutes(mux *chi.Mux, handler *hls.Handler, logger zerolog.Logger) {
	mux.Post("/api/streams/ingest/auth", handler.AuthenticateIngest)
	mux.Post("/api/streams/ingest/start", handler.StartIngest)
	mux.Post("/api/streams/ingest/stop", handler.StopIngest)

	logger.Debug().Msg("Ingest routes registered")
}

// registerStreamingHealth registers the streaming health check endpoint
func registerStreamingHealth(mux *chi.Mux, handler *hls.Handler, logger zerolog.Logger) {
	mux.Get("/api/streams/health/streaming", handler.HealthCheck)
	logger.Debug().Msg("Streaming health check registered")
}

// registerDisabledStreamingHealth registers a health endpoint when streaming is disabled
func registerDisabledStreamingHealth(mux *chi.Mux, logger zerolog.Logger) {
	mux.Get("/api/streams/health/streaming", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"status":"disabled","message":"Streaming is not enabled","streaming":false}`))
	})

	// Also register placeholder routes that return proper errors
	mux.HandleFunc("/api/streams/hls/*", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte(`{"error":"Streaming service is not enabled"}`))
	})

	logger.Info().Msg("Streaming is disabled, registered placeholder health check")
}

// RegisterHLSProxy creates and registers an HLS proxy for backward compatibility
// This is used when you want to proxy HLS requests to a different streaming server
func RegisterHLSProxy(mux *chi.Mux, streamingPort int, logger zerolog.Logger) {
	proxy := NewHLSProxy(streamingPort, logger)
	proxy.RegisterProxyRoutes(mux)
}
