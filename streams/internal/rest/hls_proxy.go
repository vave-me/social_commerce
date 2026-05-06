package rest

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
)

// HLSProxy handles proxying HLS requests to the StreamingServer
type HLSProxy struct {
	proxy           *httputil.ReverseProxy
	streamingPort   int
	logger          zerolog.Logger
}

// NewHLSProxy creates a new HLS proxy handler
func NewHLSProxy(streamingPort int, logger zerolog.Logger) *HLSProxy {
	// Create reverse proxy to the StreamingServer
	targetURL, _ := url.Parse(fmt.Sprintf("http://localhost:%d", streamingPort))
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	
	// Customize the proxy director to rewrite paths
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		
		// Remove /api/streams prefix from the path
		// /api/streams/hls/... -> /hls/...
		if strings.HasPrefix(req.URL.Path, "/api/streams/hls") {
			req.URL.Path = strings.TrimPrefix(req.URL.Path, "/api/streams")
			req.URL.RawPath = strings.TrimPrefix(req.URL.RawPath, "/api/streams")
		}
		
		// Log the proxied request
		logger.Debug().
			Str("original_path", req.Header.Get("X-Original-Path")).
			Str("proxied_path", req.URL.Path).
			Str("method", req.Method).
			Msg("Proxying HLS request to StreamingServer")
	}
	
	// Add error handler
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error().
			Err(err).
			Str("path", r.URL.Path).
			Msg("HLS proxy error")
		
		// Return appropriate error response
		w.Header().Set("Content-Type", "text/plain")
		if strings.Contains(err.Error(), "connection refused") {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, "Streaming server is not available on port %d", streamingPort)
		} else {
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprintf(w, "Error proxying request: %v", err)
		}
	}
	
	// Modify response to add CORS headers
	proxy.ModifyResponse = func(resp *http.Response) error {
		// Add CORS headers for HLS playback
		resp.Header.Set("Access-Control-Allow-Origin", "*")
		resp.Header.Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		resp.Header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Range")
		resp.Header.Set("Access-Control-Expose-Headers", "Content-Length, Content-Range")
		
		// Ensure correct content types
		path := resp.Request.URL.Path
		if strings.HasSuffix(path, ".m3u8") {
			resp.Header.Set("Content-Type", "application/vnd.apple.mpegurl")
			// Disable caching for live playlists
			if strings.Contains(path, "/live/") {
				resp.Header.Set("Cache-Control", "no-cache, no-store, must-revalidate")
			} else {
				resp.Header.Set("Cache-Control", "max-age=1")
			}
		} else if strings.HasSuffix(path, ".ts") {
			resp.Header.Set("Content-Type", "video/mp2t")
			// Cache segments for longer
			resp.Header.Set("Cache-Control", "max-age=3600")
		}
		
		return nil
	}
	
	return &HLSProxy{
		proxy:         proxy,
		streamingPort: streamingPort,
		logger:        logger,
	}
}

// RegisterProxyRoutes registers HLS proxy routes
func (h *HLSProxy) RegisterProxyRoutes(mux *chi.Mux) {
	h.logger.Info().
		Int("streaming_port", h.streamingPort).
		Msg("[STREAMS-HLS-PROXY] Registering HLS proxy routes")
	
	// OPTIONS handler for CORS preflight
	mux.Options("/api/streams/hls/*", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Range")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Range")
		w.Header().Set("Access-Control-Max-Age", "3600")
		w.WriteHeader(http.StatusOK)
	})
	
	// Proxy all HLS GET requests to the StreamingServer
	mux.Get("/api/streams/hls/*", func(w http.ResponseWriter, r *http.Request) {
		// Store original path for logging
		r.Header.Set("X-Original-Path", r.URL.Path)
		
		// Check if this is a health check first
		if strings.HasSuffix(r.URL.Path, "/health") {
			h.handleHealthCheck(w, r)
			return
		}
		
		// Proxy the request to StreamingServer
		h.proxy.ServeHTTP(w, r)
	})
	
	// Also handle paths without /api/streams prefix for backward compatibility
	mux.Get("/hls/*", func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Original-Path", r.URL.Path)
		h.proxy.ServeHTTP(w, r)
	})
	
	h.logger.Info().Msg("[STREAMS-HLS-PROXY] HLS proxy routes registered successfully")
}

// handleHealthCheck checks if the StreamingServer is running
func (h *HLSProxy) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	// Try to reach the StreamingServer health endpoint
	healthURL := fmt.Sprintf("http://localhost:%d/health", h.streamingPort)
	resp, err := http.Get(healthURL)
	
	w.Header().Set("Content-Type", "application/json")
	
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, `{"status":"unhealthy","streaming":false,"error":"%v","port":%d}`, err, h.streamingPort)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusOK {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","streaming":true,"port":%d}`, h.streamingPort)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, `{"status":"unhealthy","streaming":false,"streaming_server_status":%d,"port":%d}`, resp.StatusCode, h.streamingPort)
	}
}