package webhooks

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// WebhookClient handles webhook delivery with retries and circuit breaking
type WebhookClient struct {
	httpClient      *http.Client
	logger          *zap.Logger
	circuitBreakers sync.Map // url -> *CircuitBreaker
	config          *WebhookConfig
}

// WebhookConfig contains webhook client configuration
type WebhookConfig struct {
	Timeout               time.Duration
	MaxRetries            int
	RetryDelay            time.Duration
	MaxIdleConns          int
	MaxIdleConnsPerHost   int
	CircuitBreakerTimeout time.Duration
	CircuitBreakerLimit   int
}

// DefaultWebhookConfig returns default webhook configuration
func DefaultWebhookConfig() *WebhookConfig {
	return &WebhookConfig{
		Timeout:               30 * time.Second,
		MaxRetries:            3,
		RetryDelay:            time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		CircuitBreakerTimeout: 5 * time.Minute,
		CircuitBreakerLimit:   5,
	}
}

// WebhookPayload represents a webhook payload
type WebhookPayload struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	Metadata  map[string]string      `json:"metadata,omitempty"`
}

// WebhookDeliveryResult contains the result of a webhook delivery attempt
type WebhookDeliveryResult struct {
	StatusCode    int
	ResponseBody  string
	Headers       http.Header
	Error         error
	Duration      time.Duration
	Attempt       int
	NextRetryTime *time.Time
}

// CircuitBreaker implements circuit breaker pattern for webhook endpoints
type CircuitBreaker struct {
	mu           sync.Mutex
	failures     int
	lastFailTime time.Time
	state        string // "closed", "open", "half-open"
	timeout      time.Duration
	limit        int
}

// NewWebhookClient creates a new webhook client
func NewWebhookClient(config *WebhookConfig, logger *zap.Logger) *WebhookClient {
	if config == nil {
		config = DefaultWebhookConfig()
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:          config.MaxIdleConns,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			MaxIdleConnsPerHost:   config.MaxIdleConnsPerHost,
		},
	}

	return &WebhookClient{
		httpClient: httpClient,
		logger:     logger,
		config:     config,
	}
}

// DeliverWebhook delivers a webhook with retry logic
func (c *WebhookClient) DeliverWebhook(ctx context.Context, endpoint *WebhookEndpoint, payload *WebhookPayload) *WebhookDeliveryResult {
	// Validate URL
	if err := c.validateURL(endpoint.URL); err != nil {
		return &WebhookDeliveryResult{
			Error:    fmt.Errorf("invalid webhook URL: %w", err),
			Duration: 0,
			Attempt:  0,
		}
	}

	// Check circuit breaker
	if !c.isEndpointHealthy(endpoint.URL) {
		return &WebhookDeliveryResult{
			Error:    fmt.Errorf("circuit breaker open for endpoint"),
			Duration: 0,
			Attempt:  0,
		}
	}

	// Attempt delivery with retries
	var lastResult *WebhookDeliveryResult
	for attempt := 1; attempt <= c.config.MaxRetries; attempt++ {
		// Add retry delay after first attempt
		if attempt > 1 {
			retryDelay := c.calculateRetryDelay(attempt)
			select {
			case <-ctx.Done():
				return &WebhookDeliveryResult{
					Error:    ctx.Err(),
					Duration: 0,
					Attempt:  attempt,
				}
			case <-time.After(retryDelay):
			}
		}

		result := c.attemptDelivery(ctx, endpoint, payload, attempt)
		lastResult = result

		// Success or non-retryable error
		if result.Error == nil || !c.isRetryableError(result) {
			c.recordSuccess(endpoint.URL)
			return result
		}

		// Record failure
		c.recordFailure(endpoint.URL)

		// Calculate next retry time
		if attempt < c.config.MaxRetries {
			nextRetryTime := time.Now().Add(c.calculateRetryDelay(attempt + 1))
			result.NextRetryTime = &nextRetryTime
		}

		c.logger.Warn("Webhook delivery failed, will retry",
			zap.String("url", endpoint.URL),
			zap.Int("attempt", attempt),
			zap.Error(result.Error),
			zap.Int("status_code", result.StatusCode))
	}

	return lastResult
}

// attemptDelivery makes a single delivery attempt
func (c *WebhookClient) attemptDelivery(ctx context.Context, endpoint *WebhookEndpoint, payload *WebhookPayload, attempt int) *WebhookDeliveryResult {
	startTime := time.Now()
	result := &WebhookDeliveryResult{
		Attempt: attempt,
	}

	// Marshal payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		result.Error = fmt.Errorf("failed to marshal payload: %w", err)
		result.Duration = time.Since(startTime)
		return result
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.URL, bytes.NewReader(payloadBytes))
	if err != nil {
		result.Error = fmt.Errorf("failed to create request: %w", err)
		result.Duration = time.Since(startTime)
		return result
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "WebhookClient/1.0")
	req.Header.Set("X-Webhook-ID", payload.ID)
	req.Header.Set("X-Webhook-Event", payload.Type)
	req.Header.Set("X-Webhook-Timestamp", payload.Timestamp.Format(time.RFC3339))
	req.Header.Set("X-Webhook-Attempt", fmt.Sprintf("%d", attempt))

	// Add signature if secret is provided
	if endpoint.Secret != "" {
		signature := c.generateSignature(payloadBytes, endpoint.Secret)
		req.Header.Set("X-Webhook-Signature", signature)
	}

	// Add custom headers
	for key, value := range endpoint.Headers {
		req.Header.Set(key, value)
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	result.Duration = time.Since(startTime)

	if err != nil {
		result.Error = err
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.Headers = resp.Header

	// Read response body (limited)
	bodyReader := io.LimitReader(resp.Body, 1024*1024) // 1MB limit
	responseBody, err := io.ReadAll(bodyReader)
	if err != nil {
		c.logger.Warn("Failed to read webhook response body",
			zap.String("url", endpoint.URL),
			zap.Error(err))
	} else {
		result.ResponseBody = string(responseBody)
	}

	// Check status code
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return result
	}

	// Non-2xx status
	result.Error = fmt.Errorf("webhook returned status %d", resp.StatusCode)
	return result
}

// WebhookEndpoint represents a webhook endpoint configuration
type WebhookEndpoint struct {
	ID      string
	URL     string
	Secret  string
	Headers map[string]string
	Active  bool
}

// generateSignature generates HMAC-SHA256 signature
func (c *WebhookClient) generateSignature(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}

// validateURL validates webhook URL for security
func (c *WebhookClient) validateURL(webhookURL string) error {
	u, err := url.Parse(webhookURL)
	if err != nil {
		return err
	}

	// Enforce HTTPS in production
	if os.Getenv("ENVIRONMENT") == "production" && u.Scheme != "https" {
		return fmt.Errorf("HTTPS required for webhooks in production")
	}

	// Validate scheme
	if u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("invalid scheme: %s", u.Scheme)
	}

	// Parse and validate host
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("missing hostname")
	}

	// Check for IP address
	if ip := net.ParseIP(host); ip != nil {
		// Block private/local IP ranges
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			if os.Getenv("ENVIRONMENT") != "development" {
				return fmt.Errorf("webhook URL points to private/local IP address")
			}
		}
		
		// Block multicast and unspecified addresses
		if ip.IsMulticast() || ip.IsUnspecified() {
			return fmt.Errorf("webhook URL points to invalid IP address")
		}
	}

	// Block common metadata endpoints
	blockedHosts := []string{
		"metadata.google.internal",
		"169.254.169.254",
		"metadata.azure.internal",
	}
	
	for _, blocked := range blockedHosts {
		if strings.EqualFold(host, blocked) {
			return fmt.Errorf("webhook URL points to blocked hostname: %s", host)
		}
	}

	return nil
}

// Circuit breaker methods
func (c *WebhookClient) getCircuitBreaker(url string) *CircuitBreaker {
	if cb, ok := c.circuitBreakers.Load(url); ok {
		return cb.(*CircuitBreaker)
	}

	// Create new circuit breaker
	cb := &CircuitBreaker{
		state:   "closed",
		timeout: c.config.CircuitBreakerTimeout,
		limit:   c.config.CircuitBreakerLimit,
	}
	
	actual, _ := c.circuitBreakers.LoadOrStore(url, cb)
	return actual.(*CircuitBreaker)
}

func (c *WebhookClient) isEndpointHealthy(url string) bool {
	cb := c.getCircuitBreaker(url)
	
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case "open":
		// Check if timeout has passed
		if time.Since(cb.lastFailTime) > cb.timeout {
			cb.state = "half-open"
			cb.failures = 0
			return true
		}
		return false
	case "half-open":
		return true
	default: // closed
		return true
	}
}

func (c *WebhookClient) recordSuccess(url string) {
	cb := c.getCircuitBreaker(url)
	
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.failures = 0
	cb.state = "closed"
}

func (c *WebhookClient) recordFailure(url string) {
	cb := c.getCircuitBreaker(url)
	
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.failures++
	cb.lastFailTime = time.Now()
	
	if cb.failures >= cb.limit {
		cb.state = "open"
		c.logger.Warn("Circuit breaker opened for endpoint",
			zap.String("url", url),
			zap.Int("failures", cb.failures))
	}
}

// isRetryableError determines if an error is retryable
func (c *WebhookClient) isRetryableError(result *WebhookDeliveryResult) bool {
	if result.Error == nil {
		return false
	}

	// Network errors are retryable
	if _, ok := result.Error.(net.Error); ok {
		return true
	}

	// Check status codes
	if result.StatusCode >= 500 && result.StatusCode <= 599 {
		return true // Server errors
	}
	
	if result.StatusCode == 429 {
		return true // Rate limited
	}
	
	if result.StatusCode == 408 {
		return true // Request timeout
	}

	return false
}

// calculateRetryDelay calculates exponential backoff delay
func (c *WebhookClient) calculateRetryDelay(attempt int) time.Duration {
	delay := c.config.RetryDelay * time.Duration(1<<uint(attempt-1))
	
	// Cap at 5 minutes
	maxDelay := 5 * time.Minute
	if delay > maxDelay {
		delay = maxDelay
	}
	
	return delay
}

// TestWebhook sends a test webhook to verify configuration
func (c *WebhookClient) TestWebhook(ctx context.Context, endpoint *WebhookEndpoint) error {
	testPayload := &WebhookPayload{
		ID:        fmt.Sprintf("test_%d", time.Now().Unix()),
		Type:      "webhook.test",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"message": "This is a test webhook delivery",
			"endpoint_id": endpoint.ID,
		},
	}

	result := c.DeliverWebhook(ctx, endpoint, testPayload)
	if result.Error != nil {
		return fmt.Errorf("test webhook failed: %w", result.Error)
	}

	if result.StatusCode < 200 || result.StatusCode >= 300 {
		return fmt.Errorf("test webhook returned non-success status: %d", result.StatusCode)
	}

	return nil
}

// VerifySignature verifies a webhook signature
func VerifySignature(payload []byte, signature, secret string) bool {
	if !strings.HasPrefix(signature, "sha256=") {
		return false
	}

	expectedSig := signature[7:] // Remove "sha256=" prefix
	
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	calculatedSig := hex.EncodeToString(h.Sum(nil))
	
	return hmac.Equal([]byte(expectedSig), []byte(calculatedSig))
}