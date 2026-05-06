package streaming

import (
	"context"
	"fmt"
	"sync"
	"time"
	
	"go.uber.org/zap"
)

// ResilientStreamingOperations provides resilient operations for streaming
type ResilientStreamingOperations struct {
	logger         *zap.Logger
	retryConfig    RetryConfig
	circuitBreaker *StreamCircuitBreaker
	mu             sync.RWMutex
}

// RetryConfig defines retry behavior
type RetryConfig struct {
	MaxRetries     int
	InitialDelay   time.Duration
	MaxDelay       time.Duration
	BackoffFactor  float64
}

// StreamCircuitBreaker implements circuit breaker pattern for streaming
type StreamCircuitBreaker struct {
	maxFailures      int
	resetTimeout     time.Duration
	halfOpenRequests int
	state            string // "closed", "open", "half-open"
	failures         int
	lastFailureTime  time.Time
	mu               sync.RWMutex
}

// NewStreamCircuitBreaker creates a new stream circuit breaker
func NewStreamCircuitBreaker(maxFailures int, resetTimeout time.Duration) *StreamCircuitBreaker {
	return &StreamCircuitBreaker{
		maxFailures:      maxFailures,
		resetTimeout:     resetTimeout,
		halfOpenRequests: 2,
		state:           "closed",
	}
}

// NewResilientStreamingOperations creates a new resilient operations manager
func NewResilientStreamingOperations(logger *zap.Logger) *ResilientStreamingOperations {
	return &ResilientStreamingOperations{
		logger: logger,
		retryConfig: RetryConfig{
			MaxRetries:    3,
			InitialDelay:  1 * time.Second,
			MaxDelay:      30 * time.Second,
			BackoffFactor: 2.0,
		},
		circuitBreaker: &StreamCircuitBreaker{
			maxFailures:      5,
			resetTimeout:     60 * time.Second,
			halfOpenRequests: 2,
			state:           "closed",
		},
	}
}

// ProcessStreamWithRecovery processes a stream operation with recovery
func (r *ResilientStreamingOperations) ProcessStreamWithRecovery(name string, operation func() error) {
	defer func() {
		if rec := recover(); rec != nil {
			r.logger.Error("Stream operation panicked, recovering",
				zap.String("operation", name),
				zap.Any("panic", rec))
		}
	}()
	
	if err := r.executeWithRetry(operation); err != nil {
		r.logger.Error("Stream operation failed after retries",
			zap.String("operation", name),
			zap.Error(err))
	}
}

// MonitorStreamHealth monitors stream health with recovery
func (r *ResilientStreamingOperations) MonitorStreamHealth(ctx context.Context, name string, check func() error) error {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := check(); err != nil {
				r.logger.Warn("Stream health check failed",
					zap.String("check", name),
					zap.Error(err))
			}
		}
	}
}

// StartStreamWithRecovery starts a stream with recovery mechanism
func (r *ResilientStreamingOperations) StartStreamWithRecovery(ctx context.Context, streamID string, start func() error) error {
	return r.executeWithRetry(start)
}

// StopStreamGracefully stops a stream gracefully
func (r *ResilientStreamingOperations) StopStreamGracefully(ctx context.Context, streamID string, stop func() error) error {
	// Give the stream time to finish current operations
	gracefulCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	
	done := make(chan error, 1)
	go func() {
		done <- stop()
	}()
	
	select {
	case <-gracefulCtx.Done():
		r.logger.Warn("Graceful stop timeout, forcing stop", zap.String("streamID", streamID))
		return fmt.Errorf("graceful stop timeout")
	case err := <-done:
		return err
	}
}

// TranscodeWithRetry transcodes with retry logic
func (r *ResilientStreamingOperations) TranscodeWithRetry(ctx context.Context, streamID string, transcode func() error) error {
	return r.executeWithRetry(transcode)
}

// UploadSegmentWithRetry uploads a segment with retry logic
func (r *ResilientStreamingOperations) UploadSegmentWithRetry(ctx context.Context, streamID string, segmentPath string, upload func() error) error {
	return r.executeWithRetry(upload)
}

// StreamHealthCheck performs a health check
func (r *ResilientStreamingOperations) StreamHealthCheck(name string, check func() error) error {
	if !r.circuitBreaker.allow() {
		return fmt.Errorf("circuit breaker open for %s", name)
	}
	
	err := check()
	if err != nil {
		r.circuitBreaker.recordFailure()
	} else {
		r.circuitBreaker.recordSuccess()
	}
	
	return err
}

// executeWithRetry executes an operation with exponential backoff retry
func (r *ResilientStreamingOperations) executeWithRetry(operation func() error) error {
	delay := r.retryConfig.InitialDelay
	
	for attempt := 0; attempt <= r.retryConfig.MaxRetries; attempt++ {
		if err := operation(); err != nil {
			if attempt == r.retryConfig.MaxRetries {
				return fmt.Errorf("operation failed after %d retries: %w", r.retryConfig.MaxRetries, err)
			}
			
			r.logger.Warn("Operation failed, retrying",
				zap.Int("attempt", attempt+1),
				zap.Duration("delay", delay),
				zap.Error(err))
			
			time.Sleep(delay)
			
			// Exponential backoff
			delay = time.Duration(float64(delay) * r.retryConfig.BackoffFactor)
			if delay > r.retryConfig.MaxDelay {
				delay = r.retryConfig.MaxDelay
			}
			
			continue
		}
		
		return nil
	}
	
	return fmt.Errorf("unexpected retry loop exit")
}

// Circuit breaker methods
func (cb *StreamCircuitBreaker) allow() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	
	switch cb.state {
	case "open":
		if time.Since(cb.lastFailureTime) > cb.resetTimeout {
			cb.mu.RUnlock()
			cb.mu.Lock()
			cb.state = "half-open"
			cb.failures = 0
			cb.mu.Unlock()
			cb.mu.RLock()
			return true
		}
		return false
	case "half-open":
		return cb.failures < cb.halfOpenRequests
	default:
		return true
	}
}

func (cb *StreamCircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	if cb.state == "half-open" {
		cb.state = "closed"
	}
	cb.failures = 0
}

func (cb *StreamCircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.failures++
	cb.lastFailureTime = time.Now()
	
	if cb.failures >= cb.maxFailures {
		cb.state = "open"
	}
}

// Execute runs an operation through the circuit breaker
func (cb *StreamCircuitBreaker) Execute(operation func() error) error {
	if !cb.allow() {
		return fmt.Errorf("circuit breaker is open")
	}
	
	err := operation()
	if err != nil {
		cb.recordFailure()
		return err
	}
	
	cb.recordSuccess()
	return nil
}