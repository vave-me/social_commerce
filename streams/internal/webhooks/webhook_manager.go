package webhooks

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog"
)

// EventType represents the type of webhook event
type EventType string

const (
	EventStreamCreated     EventType = "stream.created"
	EventStreamStarted     EventType = "stream.started"
	EventStreamStopped     EventType = "stream.stopped"
	EventStreamDeleted     EventType = "stream.deleted"
	EventLiveStreamStarted EventType = "live_stream.started"
	EventLiveStreamStopped EventType = "live_stream.stopped"
	EventRecordingReady    EventType = "recording.ready"
	EventRecordingFailed   EventType = "recording.failed"
	EventViewerJoined      EventType = "viewer.joined"
	EventViewerLeft        EventType = "viewer.left"
	EventIngestStarted     EventType = "ingest.started"
	EventIngestStopped     EventType = "ingest.stopped"
	EventTranscodingComplete EventType = "transcoding.complete"
	EventTranscodingFailed   EventType = "transcoding.failed"
)

// WebhookEvent represents a webhook event payload
type WebhookEvent struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	Metadata  map[string]string      `json:"metadata"`
}

// WebhookEndpoint represents a configured webhook endpoint
type WebhookEndpoint struct {
	ID        string      `json:"id"`
	URL       string      `json:"url"`
	Secret    string      `json:"secret"`
	Events    []EventType `json:"events"`
	Active    bool        `json:"active"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// WebhookManager manages webhook subscriptions and delivery
type WebhookManager struct {
	endpoints []WebhookEndpoint
	client    *http.Client
	logger    zerolog.Logger
	queue     chan *WebhookDelivery
	workers   int
}

// WebhookDelivery represents a webhook delivery job
type WebhookDelivery struct {
	Endpoint WebhookEndpoint
	Event    WebhookEvent
	Retries  int
}

// NewWebhookManager creates a new webhook manager
func NewWebhookManager(logger zerolog.Logger) *WebhookManager {
	return &WebhookManager{
		endpoints: make([]WebhookEndpoint, 0),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger:  logger,
		queue:   make(chan *WebhookDelivery, 1000),
		workers: 5,
	}
}

// Start starts the webhook delivery workers
func (wm *WebhookManager) Start(ctx context.Context) {
	for i := 0; i < wm.workers; i++ {
		go wm.deliveryWorker(ctx)
	}
}

// RegisterEndpoint registers a new webhook endpoint
func (wm *WebhookManager) RegisterEndpoint(endpoint WebhookEndpoint) error {
	// Validate endpoint
	if endpoint.URL == "" {
		return fmt.Errorf("webhook URL cannot be empty")
	}
	
	// Generate ID if not provided
	if endpoint.ID == "" {
		endpoint.ID = generateWebhookID()
	}
	
	// Set timestamps
	endpoint.CreatedAt = time.Now()
	endpoint.UpdatedAt = time.Now()
	
	wm.endpoints = append(wm.endpoints, endpoint)
	
	wm.logger.Info().
		Str("endpoint_id", endpoint.ID).
		Str("url", endpoint.URL).
		Int("events", len(endpoint.Events)).
		Msg("Webhook endpoint registered")
	
	return nil
}

// UnregisterEndpoint removes a webhook endpoint
func (wm *WebhookManager) UnregisterEndpoint(endpointID string) error {
	for i, endpoint := range wm.endpoints {
		if endpoint.ID == endpointID {
			wm.endpoints = append(wm.endpoints[:i], wm.endpoints[i+1:]...)
			wm.logger.Info().
				Str("endpoint_id", endpointID).
				Msg("Webhook endpoint unregistered")
			return nil
		}
	}
	return fmt.Errorf("endpoint not found: %s", endpointID)
}

// SendEvent sends a webhook event to all registered endpoints
func (wm *WebhookManager) SendEvent(event WebhookEvent) {
	// Set event ID and timestamp if not provided
	if event.ID == "" {
		event.ID = generateEventID()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	
	// Queue delivery for each matching endpoint
	for _, endpoint := range wm.endpoints {
		if !endpoint.Active {
			continue
		}
		
		// Check if endpoint is subscribed to this event type
		if !wm.isSubscribed(endpoint, event.Type) {
			continue
		}
		
		delivery := &WebhookDelivery{
			Endpoint: endpoint,
			Event:    event,
			Retries:  0,
		}
		
		select {
		case wm.queue <- delivery:
			// Queued successfully
		default:
			wm.logger.Warn().
				Str("endpoint_id", endpoint.ID).
				Str("event_type", string(event.Type)).
				Msg("Webhook delivery queue full, dropping event")
		}
	}
}

// deliveryWorker processes webhook deliveries from the queue
func (wm *WebhookManager) deliveryWorker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case delivery := <-wm.queue:
			wm.deliverWebhook(ctx, delivery)
		}
	}
}

// deliverWebhook delivers a webhook to an endpoint
func (wm *WebhookManager) deliverWebhook(ctx context.Context, delivery *WebhookDelivery) {
	// Marshal event payload
	payload, err := json.Marshal(delivery.Event)
	if err != nil {
		wm.logger.Error().
			Err(err).
			Str("endpoint_id", delivery.Endpoint.ID).
			Msg("Failed to marshal webhook payload")
		return
	}
	
	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", delivery.Endpoint.URL, bytes.NewBuffer(payload))
	if err != nil {
		wm.logger.Error().
			Err(err).
			Str("endpoint_id", delivery.Endpoint.ID).
			Msg("Failed to create webhook request")
		return
	}
	
	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", string(delivery.Event.Type))
	req.Header.Set("X-Webhook-ID", delivery.Event.ID)
	req.Header.Set("X-Webhook-Timestamp", delivery.Event.Timestamp.Format(time.RFC3339))
	
	// Add signature if secret is configured
	if delivery.Endpoint.Secret != "" {
		signature := wm.generateSignature(payload, delivery.Endpoint.Secret)
		req.Header.Set("X-Webhook-Signature", signature)
	}
	
	// Send request
	resp, err := wm.client.Do(req)
	if err != nil {
		wm.handleDeliveryError(delivery, err)
		return
	}
	defer resp.Body.Close()
	
	// Check response status
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		wm.logger.Debug().
			Str("endpoint_id", delivery.Endpoint.ID).
			Str("event_type", string(delivery.Event.Type)).
			Int("status_code", resp.StatusCode).
			Msg("Webhook delivered successfully")
	} else {
		wm.handleDeliveryError(delivery, fmt.Errorf("webhook returned status %d", resp.StatusCode))
	}
}

// handleDeliveryError handles webhook delivery errors with retry logic
func (wm *WebhookManager) handleDeliveryError(delivery *WebhookDelivery, err error) {
	delivery.Retries++
	
	if delivery.Retries <= 3 {
		// Exponential backoff: 1s, 2s, 4s
		backoff := time.Duration(1<<uint(delivery.Retries-1)) * time.Second
		
		wm.logger.Warn().
			Err(err).
			Str("endpoint_id", delivery.Endpoint.ID).
			Str("event_type", string(delivery.Event.Type)).
			Int("retry", delivery.Retries).
			Dur("backoff", backoff).
			Msg("Webhook delivery failed, retrying")
		
		// Re-queue with delay
		go func() {
			time.Sleep(backoff)
			select {
			case wm.queue <- delivery:
				// Re-queued successfully
			default:
				wm.logger.Error().
					Str("endpoint_id", delivery.Endpoint.ID).
					Msg("Failed to re-queue webhook delivery")
			}
		}()
	} else {
		wm.logger.Error().
			Err(err).
			Str("endpoint_id", delivery.Endpoint.ID).
			Str("event_type", string(delivery.Event.Type)).
			Int("retries", delivery.Retries).
			Msg("Webhook delivery failed after max retries")
	}
}

// isSubscribed checks if an endpoint is subscribed to an event type
func (wm *WebhookManager) isSubscribed(endpoint WebhookEndpoint, eventType EventType) bool {
	if len(endpoint.Events) == 0 {
		// No specific events means subscribed to all
		return true
	}
	
	for _, event := range endpoint.Events {
		if event == eventType {
			return true
		}
	}
	
	return false
}

// generateSignature generates an HMAC-SHA256 signature for the payload
func (wm *WebhookManager) generateSignature(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}

// Helper functions
func generateWebhookID() string {
	return fmt.Sprintf("webhook_%d", time.Now().UnixNano())
}

func generateEventID() string {
	return fmt.Sprintf("event_%d", time.Now().UnixNano())
}