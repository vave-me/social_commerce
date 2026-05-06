package hls

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"middleman/internal/streaming"
)

// Handler manages HLS streaming endpoints
type Handler struct {
	streamingServer *streaming.StreamingServer
	cdnManager      *streaming.CDNManager
	proxyURL        *url.URL
	reverseProxy    *httputil.ReverseProxy
	logger          zerolog.Logger
	config          *HandlerConfig
}

// HandlerConfig contains HLS handler configuration
type HandlerConfig struct {
	// StreamingServerURL is the internal URL of the streaming server
	// This should be configured based on the deployment environment
	StreamingServerURL string
	
	// CDNEnabled indicates if CDN should be used for serving content
	CDNEnabled bool
	
	// DirectServeEnabled allows direct serving without proxy for performance
	DirectServeEnabled bool
}

// NewHandler creates a new HLS handler with production configuration
func NewHandler(server *streaming.StreamingServer, cdn *streaming.CDNManager, logger zerolog.Logger) (*Handler, error) {
	config := &HandlerConfig{
		StreamingServerURL: getStreamingServerURL(),
		CDNEnabled:         os.Getenv("STREAMING_CDN_ENABLED") == "true",
		DirectServeEnabled: os.Getenv("STREAMING_DIRECT_SERVE") == "true",
	}
	
	fmt.Printf("[STREAMS-HLS] Initializing HLS handler - Server URL: %s, CDN: %v, Direct: %v\n", 
		config.StreamingServerURL, config.CDNEnabled, config.DirectServeEnabled)
	
	// Parse the streaming server URL
	proxyURL, err := url.Parse(config.StreamingServerURL)
	if err != nil {
		return nil, fmt.Errorf("invalid streaming server URL %s: %w", config.StreamingServerURL, err)
	}
	
	// Create reverse proxy for streaming server
	reverseProxy := httputil.NewSingleHostReverseProxy(proxyURL)
	
	// Configure proxy error handling
	reverseProxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error().Err(err).
			Str("path", r.URL.Path).
			Str("method", r.Method).
			Msg("Proxy error")
		http.Error(w, "Streaming service unavailable", http.StatusServiceUnavailable)
	}
	
	// Configure proxy to preserve original host header if needed
	reverseProxy.Director = func(req *http.Request) {
		req.URL.Scheme = proxyURL.Scheme
		req.URL.Host = proxyURL.Host
		req.Host = proxyURL.Host
		
		// Preserve X-Forwarded headers for proper client IP tracking
		if clientIP, _, err := net.SplitHostPort(req.RemoteAddr); err == nil {
			req.Header.Set("X-Forwarded-For", clientIP)
		}
		req.Header.Set("X-Forwarded-Proto", req.URL.Scheme)
		req.Header.Set("X-Forwarded-Host", req.Host)
	}

	return &Handler{
		streamingServer: server,
		cdnManager:      cdn,
		proxyURL:        proxyURL,
		reverseProxy:    reverseProxy,
		logger:          logger,
		config:          config,
	}, nil
}

// getStreamingServerURL returns the configured streaming server URL
// In production, this should come from service discovery or configuration
func getStreamingServerURL() string {
	// Priority order:
	// 1. Environment variable for explicit configuration
	// 2. Service discovery (if available)
	// 3. Default based on deployment mode
	
	if url := os.Getenv("STREAMING_SERVER_URL"); url != "" {
		return url
	}
	
	// Check if running in Kubernetes
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		// Use Kubernetes service DNS
		namespace := os.Getenv("POD_NAMESPACE")
		if namespace == "" {
			namespace = "default"
		}
		return fmt.Sprintf("http://streaming-service.%s.svc.cluster.local:8040", namespace)
	}
	
	// Check if running in Docker Compose
	if os.Getenv("DOCKER_COMPOSE") == "true" {
		// Use docker compose service name
		return "http://streaming:8040"
	}
	
	// Default to localhost for development
	return "http://localhost:8040"
}

// ServeMasterPlaylist serves the HLS master playlist
func (h *Handler) ServeMasterPlaylist(w http.ResponseWriter, r *http.Request) {
	streamID := chi.URLParam(r, "streamID")
	fmt.Printf("[STREAMS-HLS] ServeMasterPlaylist hit - Stream ID: %s, Path: %s\n", streamID, r.URL.Path)
	h.logger.Debug().Str("stream_id", streamID).Msg("Serving master playlist")
	
	// Check if CDN is enabled and available
	if h.config.CDNEnabled && h.cdnManager != nil {
		// CDN manager doesn't have GetPlaylistURL, use GetSegmentURL instead
		cdnURL := h.cdnManager.GetSegmentURL(streamID, "master", "master.m3u8")
		if cdnURL != "" {
			http.Redirect(w, r, cdnURL, http.StatusFound)
			return
		}
	}
	
	// Check if direct serve is enabled (bypass proxy for performance)
	if h.config.DirectServeEnabled && h.streamingServer != nil {
		// StreamingServer doesn't have ServeHTTP method, use proxy instead
		// This would require implementing a direct serve method
		// For now, fall through to proxy
	}

	// Proxy the request to streaming server
	r.URL.Path = fmt.Sprintf("/hls/%s/master.m3u8", streamID)
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// ServeMediaPlaylist serves the HLS media playlist for a specific quality
func (h *Handler) ServeMediaPlaylist(w http.ResponseWriter, r *http.Request) {
	streamID := chi.URLParam(r, "streamID")
	quality := chi.URLParam(r, "quality")
	fmt.Printf("[STREAMS-HLS] ServeMediaPlaylist hit - Stream ID: %s, Quality: %s\n", streamID, quality)
	h.logger.Debug().
		Str("stream_id", streamID).
		Str("quality", quality).
		Msg("Serving media playlist")
	
	// Check CDN availability
	if h.config.CDNEnabled && h.cdnManager != nil {
		// Use GetSegmentURL with quality and playlist.m3u8
		cdnURL := h.cdnManager.GetSegmentURL(streamID, quality, "playlist.m3u8")
		if cdnURL != "" {
			http.Redirect(w, r, cdnURL, http.StatusFound)
			return
		}
	}

	r.URL.Path = fmt.Sprintf("/hls/%s/%s/playlist.m3u8", streamID, quality)
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// ServeSegment serves an HLS segment
func (h *Handler) ServeSegment(w http.ResponseWriter, r *http.Request) {
	streamID := chi.URLParam(r, "streamID")
	quality := chi.URLParam(r, "quality")
	segment := chi.URLParam(r, "segment")
	fmt.Printf("[STREAMS-HLS] ServeSegment hit - Stream: %s, Quality: %s, Segment: %s\n", streamID, quality, segment)
	h.logger.Debug().
		Str("stream_id", streamID).
		Str("quality", quality).
		Str("segment", segment).
		Msg("Serving segment")
	
	// Segments should preferably be served from CDN for performance
	if h.config.CDNEnabled && h.cdnManager != nil {
		// GetSegmentURL takes streamID, quality, and segment
		cdnURL := h.cdnManager.GetSegmentURL(streamID, quality, segment)
		if cdnURL != "" {
			// Use permanent redirect for segments as they don't change
			http.Redirect(w, r, cdnURL, http.StatusMovedPermanently)
			return
		}
	}

	// Set appropriate cache headers for segments
	w.Header().Set("Cache-Control", "public, max-age=3600")
	
	r.URL.Path = fmt.Sprintf("/hls/%s/%s/%s", streamID, quality, segment)
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// ServeLiveMasterPlaylist serves the live HLS master playlist
func (h *Handler) ServeLiveMasterPlaylist(w http.ResponseWriter, r *http.Request) {
	streamID := chi.URLParam(r, "streamID")
	fmt.Printf("[STREAMS-HLS] ServeLiveMasterPlaylist hit - Stream ID: %s\n", streamID)
	h.logger.Debug().Str("stream_id", streamID).Msg("Serving live master playlist")
	
	// Live playlists should not be cached
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	r.URL.Path = fmt.Sprintf("/hls/%s/master.m3u8", streamID)
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// ServeLiveMediaPlaylist serves the live HLS media playlist
func (h *Handler) ServeLiveMediaPlaylist(w http.ResponseWriter, r *http.Request) {
	streamID := chi.URLParam(r, "streamID")
	quality := chi.URLParam(r, "quality")
	h.logger.Debug().
		Str("stream_id", streamID).
		Str("quality", quality).
		Msg("Serving live media playlist")
	
	// Live playlists should not be cached
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	r.URL.Path = fmt.Sprintf("/hls/%s/%s/playlist.m3u8", streamID, quality)
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// ServeThumbnail serves the stream thumbnail
func (h *Handler) ServeThumbnail(w http.ResponseWriter, r *http.Request) {
	streamID := chi.URLParam(r, "streamID")
	h.logger.Debug().Str("stream_id", streamID).Msg("Serving thumbnail")

	// Try to get thumbnail from CDN first if available
	if h.config.CDNEnabled && h.cdnManager != nil {
		// Use GetSegmentURL for thumbnails
		thumbnailURL := h.cdnManager.GetSegmentURL(streamID, "thumbnails", "current.jpg")
		if thumbnailURL != "" {
			// Redirect to CDN URL
			http.Redirect(w, r, thumbnailURL, http.StatusFound)
			return
		}
	}

	// Set cache headers for thumbnails
	w.Header().Set("Cache-Control", "public, max-age=300") // Cache for 5 minutes

	// Serve from streaming server
	r.URL.Path = fmt.Sprintf("/hls/%s/thumbnail.jpg", streamID)
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// AuthenticateIngest authenticates stream ingest
func (h *Handler) AuthenticateIngest(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug().
		Str("remote_addr", r.RemoteAddr).
		Str("user_agent", r.UserAgent()).
		Msg("Authenticating ingest")

	// The streaming server handles its own authentication
	r.URL.Path = "/api/ingest/auth"
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// StartIngest starts stream ingest
func (h *Handler) StartIngest(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug().
		Str("remote_addr", r.RemoteAddr).
		Msg("Starting ingest")

	r.URL.Path = "/api/ingest/start"
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// StopIngest stops stream ingest
func (h *Handler) StopIngest(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug().
		Str("remote_addr", r.RemoteAddr).
		Msg("Stopping ingest")

	r.URL.Path = "/api/ingest/stop"
	r.URL.Host = h.proxyURL.Host
	r.URL.Scheme = h.proxyURL.Scheme
	h.reverseProxy.ServeHTTP(w, r)
}

// HealthCheck checks if the streaming backend is healthy
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Create a health check request
	healthReq, err := http.NewRequest("GET", h.proxyURL.String()+"/health", nil)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to create health check request")
		http.Error(w, "Health check failed", http.StatusServiceUnavailable)
		return
	}
	
	// Perform the health check with timeout
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(healthReq)
	if err != nil {
		h.logger.Error().Err(err).Msg("Streaming server health check failed")
		http.Error(w, "Streaming service unavailable", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		h.logger.Error().Int("status", resp.StatusCode).Msg("Streaming server unhealthy")
		http.Error(w, "Streaming service unhealthy", http.StatusServiceUnavailable)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}