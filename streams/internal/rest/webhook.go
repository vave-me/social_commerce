package rest

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"middleman/internal/di"
	"middleman/streams/internal/application"
	"middleman/streams/internal/application/commands"
	"middleman/streams/internal/constants"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

// StreamingWebhookEvent represents a webhook event from the streaming infrastructure
type StreamingWebhookEvent struct {
	Type      string          `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	StreamID  string          `json:"stream_id,omitempty"`
	UserID    string          `json:"user_id,omitempty"`
	Data      json.RawMessage `json:"data"`
}

// RegisterWebhookRoute sets up streaming webhook endpoints with proper transaction handling
// This handles callbacks from CDN providers, transcoding services, and streaming infrastructure
func RegisterWebhookRoute(container di.Container, mux *chi.Mux, app application.App) {
	fmt.Println("[STREAMS-WEBHOOK] Registering webhook endpoints")
	
	// CDN webhook endpoint
	mux.Post("/api/streams/webhook/cdn", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[STREAMS-WEBHOOK] CDN webhook hit - Method: %s, RemoteAddr: %s\n", r.Method, r.RemoteAddr)
		handleWebhook(container, w, r, app, handleCDNWebhook)
	})
	
	// Transcoding webhook endpoint
	mux.Post("/api/streams/webhook/transcode", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[STREAMS-WEBHOOK] Transcode webhook hit - Method: %s, RemoteAddr: %s\n", r.Method, r.RemoteAddr)
		handleWebhook(container, w, r, app, handleTranscodeWebhook)
	})
	
	// Stream status webhook endpoint (for RTMP/SRT/WebRTC events)
	mux.Post("/api/streams/webhook/status", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[STREAMS-WEBHOOK] Status webhook hit - Method: %s, RemoteAddr: %s\n", r.Method, r.RemoteAddr)
		handleWebhook(container, w, r, app, handleStreamStatusWebhook)
	})
	
	fmt.Println("[STREAMS-WEBHOOK] Webhook endpoints registered successfully")
}

// handleWebhook is a generic webhook handler with transaction management
func handleWebhook(
	container di.Container,
	w http.ResponseWriter,
	r *http.Request,
	app application.App,
	handler func(context.Context, application.App, *StreamingWebhookEvent) error,
) {
	// Scope the DI container – opens a DB transaction
	ctx := container.Scoped(r.Context())
	var err error
	
	// Defer transaction handling
	defer func(tx *sql.Tx) {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			log.Error().Interface("panic", p).Msg("panic in webhook; tx rolled back")
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
			log.Error().Err(err).Msg("webhook handler failed; tx rolled back")
		} else {
			if cerr := tx.Commit(); cerr != nil {
				log.Error().Err(cerr).Msg("commit failed in webhook handler")
			}
		}
	}(di.Get(ctx, constants.DatabaseTransactionKey).(*sql.Tx))
	
	// Replace request context with scoped context
	r = r.WithContext(ctx)
	
	// Read request body
	bodyBytes, errRead := io.ReadAll(r.Body)
	if errRead != nil {
		err = errRead
		log.Error().Err(err).Msg("failed to read webhook request body")
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	
	// Verify webhook signature if configured
	if secret := getWebhookSecret(r.URL.Path); secret != "" {
		signature := r.Header.Get("X-Webhook-Signature")
		if !verifyWebhookSignature(bodyBytes, signature, secret) {
			log.Error().Str("path", r.URL.Path).Msg("invalid webhook signature")
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
	}
	
	// Parse webhook event
	var event StreamingWebhookEvent
	if err = json.Unmarshal(bodyBytes, &event); err != nil {
		log.Error().Err(err).Msg("failed to parse webhook event")
		http.Error(w, "invalid event format", http.StatusBadRequest)
		return
	}
	
	// Log event receipt
	log.Info().
		Str("type", event.Type).
		Str("stream_id", event.StreamID).
		Str("user_id", event.UserID).
		Time("timestamp", event.Timestamp).
		Msg("Received streaming webhook event")
	
	// Process the event using the specific handler
	if err = handler(ctx, app, &event); err != nil {
		log.Error().Err(err).Str("type", event.Type).Msg("failed to process webhook event")
		// Return 200 to prevent retries for non-retriable errors
		// Return 500 for retriable errors
		if isRetriableError(err) {
			http.Error(w, "processing failed", http.StatusInternalServerError)
			return
		}
	}
	
	// Return success
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// handleCDNWebhook processes CDN-related webhook events
func handleCDNWebhook(ctx context.Context, app application.App, event *StreamingWebhookEvent) error {
	switch event.Type {
	case "cdn.upload.completed":
		// Handle CDN upload completion
		var data struct {
			SegmentPath string `json:"segment_path"`
			CDNUrl      string `json:"cdn_url"`
			Duration    int    `json:"duration"`
			Size        int64  `json:"size"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		log.Info().
			Str("stream_id", event.StreamID).
			Str("segment", data.SegmentPath).
			Str("cdn_url", data.CDNUrl).
			Msg("CDN upload completed")
		
		// Update stream metadata with CDN URLs
		// This would typically update a CDN mapping table
		
	case "cdn.cache.purged":
		// Handle CDN cache purge completion
		log.Info().Str("stream_id", event.StreamID).Msg("CDN cache purged")
		
	case "cdn.error":
		// Handle CDN errors
		var data struct {
			Error   string `json:"error"`
			Details string `json:"details"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		log.Error().
			Str("stream_id", event.StreamID).
			Str("error", data.Error).
			Str("details", data.Details).
			Msg("CDN error occurred")
	}
	
	return nil
}

// handleTranscodeWebhook processes transcoding-related webhook events
func handleTranscodeWebhook(ctx context.Context, app application.App, event *StreamingWebhookEvent) error {
	switch event.Type {
	case "transcode.started":
		// Update stream status to transcoding
		cmd := commands.UpdateStreamStatus{
			StreamID: event.StreamID,
			Status:   "transcoding",
		}
		return app.UpdateStreamStatus(ctx, cmd)
		
	case "transcode.progress":
		// Handle transcoding progress updates
		var data struct {
			Progress    float64 `json:"progress"`
			CurrentTime float64 `json:"current_time"`
			TotalTime   float64 `json:"total_time"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		log.Debug().
			Str("stream_id", event.StreamID).
			Float64("progress", data.Progress).
			Msg("Transcoding progress")
		
	case "transcode.completed":
		// Handle transcoding completion
		var data struct {
			Qualities []string `json:"qualities"`
			Duration  float64  `json:"duration"`
			Outputs   []struct {
				Quality  string `json:"quality"`
				Path     string `json:"path"`
				Bitrate  int    `json:"bitrate"`
				FileSize int64  `json:"file_size"`
			} `json:"outputs"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		// Update stream with transcoded versions
		cmd := commands.UpdateStreamTranscoding{
			StreamID:  event.StreamID,
			Qualities: data.Qualities,
			Duration:  data.Duration,
		}
		if err := app.UpdateStreamTranscoding(ctx, cmd); err != nil {
			return err
		}
		
		// Update status to ready
		statusCmd := commands.UpdateStreamStatus{
			StreamID: event.StreamID,
			Status:   "ready",
		}
		return app.UpdateStreamStatus(ctx, statusCmd)
		
	case "transcode.failed":
		// Handle transcoding failure
		var data struct {
			Error   string `json:"error"`
			Details string `json:"details"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		log.Error().
			Str("stream_id", event.StreamID).
			Str("error", data.Error).
			Msg("Transcoding failed")
		
		// Update stream status to failed
		cmd := commands.UpdateStreamStatus{
			StreamID: event.StreamID,
			Status:   "transcode_failed",
			Error:    data.Error,
		}
		return app.UpdateStreamStatus(ctx, cmd)
	}
	
	return nil
}

// handleStreamStatusWebhook processes stream status webhook events
func handleStreamStatusWebhook(ctx context.Context, app application.App, event *StreamingWebhookEvent) error {
	switch event.Type {
	case "stream.started":
		// Stream started (RTMP/SRT/WebRTC)
		cmd := commands.StartStream{
			StreamID:  event.StreamID,
			UserID:    event.UserID,
			StartedAt: event.Timestamp,
		}
		return app.StartStream(ctx, cmd)
		
	case "stream.stopped":
		// Stream stopped
		var data struct {
			Duration      int64 `json:"duration"`
			BytesReceived int64 `json:"bytes_received"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		cmd := commands.StopStream{
			StreamID:  event.StreamID,
			UserID:    event.UserID,
			StoppedAt: event.Timestamp,
			Duration:  data.Duration,
		}
		return app.StopStream(ctx, cmd)
		
	case "stream.viewer.joined":
		// Viewer joined live stream
		var data struct {
			ViewerID string `json:"viewer_id"`
			Protocol string `json:"protocol"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		cmd := commands.AddViewer{
			StreamID: event.StreamID,
			ViewerID: data.ViewerID,
		}
		return app.AddViewer(ctx, cmd)
		
	case "stream.viewer.left":
		// Viewer left live stream
		var data struct {
			ViewerID     string `json:"viewer_id"`
			WatchTime    int64  `json:"watch_time"`
			BytesServed  int64  `json:"bytes_served"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		cmd := commands.RemoveViewer{
			StreamID:  event.StreamID,
			SessionID: data.ViewerID, // Using ViewerID as SessionID
			Reason:    "disconnect",
		}
		return app.RemoveViewer(ctx, cmd)
		
	case "stream.error":
		// Stream error occurred
		var data struct {
			Error   string `json:"error"`
			Details string `json:"details"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return err
		}
		
		log.Error().
			Str("stream_id", event.StreamID).
			Str("error", data.Error).
			Msg("Stream error occurred")
		
		// Update stream status with error
		cmd := commands.UpdateStreamStatus{
			StreamID: event.StreamID,
			Status:   "error",
			Error:    data.Error,
		}
		return app.UpdateStreamStatus(ctx, cmd)
	}
	
	return nil
}

// getWebhookSecret returns the webhook secret for the given path
func getWebhookSecret(path string) string {
	// In production, these would come from environment variables or configuration
	secrets := map[string]string{
		"/api/streams/webhook/cdn":       os.Getenv("CDN_WEBHOOK_SECRET"),
		"/api/streams/webhook/transcode": os.Getenv("TRANSCODE_WEBHOOK_SECRET"),
		"/api/streams/webhook/status":    os.Getenv("STREAM_WEBHOOK_SECRET"),
	}
	return secrets[path]
}

// verifyWebhookSignature verifies the webhook signature
func verifyWebhookSignature(body []byte, signature, secret string) bool {
	if secret == "" {
		return true // No secret configured, skip verification
	}
	
	// Implement HMAC-SHA256 signature verification
	expectedSig := computeHMACSHA256(body, secret)
	return hmac.Equal([]byte(signature), []byte(expectedSig))
}

// computeHMACSHA256 computes HMAC-SHA256 signature
func computeHMACSHA256(data []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// isRetriableError determines if an error should trigger a webhook retry
func isRetriableError(err error) bool {
	// Implement logic to determine if error is retriable
	// For example, database connection errors might be retriable
	// while validation errors are not
	return false
}