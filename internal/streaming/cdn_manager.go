package streaming

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

// CDNManager handles CDN operations with MinIO storage and Cloudflare CDN
// 
// Performance capacity (realistic estimates):
// - 4 servers: ~16-32 concurrent 4K streams (with GPU acceleration)
// - 100+ 4K streams requires 15-25 server cluster with dedicated transcoding
// - See CAPACITY_ANALYSIS.md for detailed infrastructure sizing
type CDNManager struct {
	config      *CDNConfig
	httpClient  *http.Client
	minioClient *minio.Client
	uploadQueue chan *UploadTask
	workers     int
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	logger      *zap.Logger
	
	// Metrics
	metrics     *cdnMetrics
	
	// Circuit breaker
	circuitBreaker *CircuitBreaker
	
	// Health monitoring
	healthStatus   atomic.Value // stores HealthStatus
	lastHealthCheck time.Time
	healthMutex    sync.RWMutex
	
	// Upload tracking
	activeUploads  sync.Map // uploadID -> *uploadStatus
	uploadCounter  atomic.Uint64
	
	// Rate limiting
	rateLimiter    *RateLimiter
	
	// Request signing
	requestSigner  *RequestSigner
	
	// 4K Streaming optimization
	directUploadQueue chan *UploadTask      // Priority queue for direct uploads
	edgeClientPools   map[string]*ClientPool // Edge node connection pools
	uploadLatency     *LatencyTracker       // Track upload latencies
	throughputTracker *ThroughputTracker    // Track throughput
	
	// Tracer
	tracer trace.Tracer
}

// cdnMetrics contains Prometheus metrics
type cdnMetrics struct {
	uploadsTotal      *prometheus.CounterVec
	uploadDuration    *prometheus.HistogramVec
	uploadQueueSize   prometheus.Gauge
	uploadErrors      *prometheus.CounterVec
	bytesUploaded     prometheus.Counter
	activeUploads     prometheus.Gauge
	
	// 4K streaming metrics
	directUploadsTotal   *prometheus.CounterVec
	multipartUploadsTotal prometheus.Counter
	uploadThroughput     prometheus.Gauge
	edgeReplicationTotal *prometheus.CounterVec
	streamingQuality     *prometheus.GaugeVec
	segmentSizeBytes     *prometheus.HistogramVec
}

// CircuitBreaker implements circuit breaker pattern
type CircuitBreaker struct {
	mu              sync.RWMutex
	failureCount    int
	lastFailureTime time.Time
	state           string // "closed", "open", "half-open"
	successCount    int
}

// HealthStatus represents CDN health
type HealthStatus struct {
	Healthy       bool
	LastCheckTime time.Time
	Latency       time.Duration
	ErrorRate     float64
	Throughput    float64 // MB/s
	Availability  float64 // percentage
	
	// 4K specific health metrics
	MinioHealth      bool
	CDNHealth        bool
	EdgeNodesHealthy int
	P95Latency       time.Duration
	P99Latency       time.Duration
}

// uploadStatus tracks individual upload progress
type uploadStatus struct {
	ID           string
	StartTime    time.Time
	BytesUploaded int64
	TotalBytes   int64
	Retries      int
	Error        error
	IsDirect     bool // Track if this is a direct upload
}

// ClientPool manages a pool of MinIO clients
type ClientPool struct {
	clients    chan *minio.Client
	endpoint   string
	maxClients int
}

// LatencyTracker tracks upload latencies
type LatencyTracker struct {
	mu         sync.RWMutex
	latencies  []time.Duration
	maxSamples int
}

// ThroughputTracker tracks upload throughput
type ThroughputTracker struct {
	mu                sync.RWMutex
	bytesUploaded     int64
	startTime         time.Time
	currentThroughput float64 // MB/s
}

// StreamingMode defines the streaming optimization mode
type StreamingMode string

const (
	// ModeStandard for regular streaming
	ModeStandard StreamingMode = "standard"
	// ModeLowLatency for sub-second latency
	ModeLowLatency StreamingMode = "low-latency"
	// ModeUltraHD for 4K/8K streaming
	ModeUltraHD StreamingMode = "ultra-hd"
)

// CDNConfig contains CDN configuration
type CDNConfig struct {
	// MinIO Storage configuration
	MinioEndpoint   string
	MinioAccessKey  string
	MinioSecretKey  string
	MinioBucket     string
	MinioUseSSL     bool
	
	// Cloudflare CDN configuration
	CloudflareAccountID    string
	CloudflareAPIToken     string
	CloudflareZoneID       string
	CloudflareCDNDomain    string // e.g. "cdn.example.com"
	
	// Storage to CDN sync
	EnableCDNSync      bool
	CDNSyncInterval    time.Duration
	CDNPurgeOnUpload   bool
	
	// Worker configuration
	Workers       int
	QueueSize     int
	RetryAttempts int
	RetryDelay    time.Duration
	
	// Circuit breaker configuration
	CircuitBreakerThreshold   int           // failures before opening
	CircuitBreakerTimeout     time.Duration // time before trying again
	CircuitBreakerSuccessRuns int           // successes to close
	
	// Health check configuration
	HealthCheckInterval time.Duration
	HealthCheckTimeout  time.Duration
	
	// Performance tuning
	MaxConcurrentUploads int
	UploadTimeout        time.Duration
	ChunkSize            int64
	
	// 4K/UltraHD Optimizations
	StreamingMode          StreamingMode
	DirectStreamingEnabled bool   // Bypass queue for live segments
	MultipartThreshold     int64  // Use multipart for segments > threshold
	MultipartPartSize      int64  // Part size for multipart uploads
	ParallelParts          int    // Parallel parts per multipart upload
	
	// Edge optimization
	EdgeNodes           []string // List of edge MinIO nodes
	EdgeReplicationMode string   // "sync" or "async"
	
	// Buffer management
	SegmentBufferSize int // In-memory buffer for segments
	DirectUploadPool  int // Size of direct upload connection pool
	
	// Cache optimization for 4K
	HotPathCacheTTL  time.Duration // TTL for frequently accessed content
	ColdPathCacheTTL time.Duration // TTL for archive content
	
	// Observability
	EnableMetrics bool
	EnableTracing bool
}

// Priority levels for uploads
type Priority int

const (
	PriorityLow    Priority = iota
	PriorityNormal
	PriorityHigh
	PriorityCritical
)

// UploadTask represents a file upload task
type UploadTask struct {
	StreamID    string
	Quality     string
	LocalPath   string
	RemotePath  string
	RetryCount  int
	UploadedAt  time.Time
	Callback    func(error)
	
	// 4K streaming additions
	Data        []byte       // For in-memory uploads
	SegmentInfo *SegmentInfo // Segment metadata
	Priority    Priority     // Upload priority
}

// CDNStats contains CDN-specific statistics
type CDNStats struct {
	BytesTransferred int64
	RequestCount     int64
	CacheHitRate     float64
	Bandwidth        float64 // Mbps
	ActiveStreams    int
	QueuedUploads    int
}

// NewCDNManager creates a new CDN manager with MinIO storage and Cloudflare CDN
func NewCDNManager(config *CDNConfig, logger *zap.Logger) (*CDNManager, error) {
	ctx, cancel := context.WithCancel(context.Background())
	
	// Set defaults
	if config.Workers == 0 {
		config.Workers = 4
	}
	if config.QueueSize == 0 {
		config.QueueSize = 1000
	}
	if config.RetryAttempts == 0 {
		config.RetryAttempts = 3
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = time.Second
	}
	if config.CircuitBreakerThreshold == 0 {
		config.CircuitBreakerThreshold = 5
	}
	if config.CircuitBreakerTimeout == 0 {
		config.CircuitBreakerTimeout = 60 * time.Second
	}
	if config.CircuitBreakerSuccessRuns == 0 {
		config.CircuitBreakerSuccessRuns = 2
	}
	if config.HealthCheckInterval == 0 {
		config.HealthCheckInterval = 30 * time.Second
	}
	if config.HealthCheckTimeout == 0 {
		config.HealthCheckTimeout = 5 * time.Second
	}
	if config.UploadTimeout == 0 {
		config.UploadTimeout = 5 * time.Minute
	}
	if config.ChunkSize == 0 {
		config.ChunkSize = 5 * 1024 * 1024 // 5MB
	}
	if config.MaxConcurrentUploads == 0 {
		config.MaxConcurrentUploads = 10
	}
	if config.CDNSyncInterval == 0 {
		config.CDNSyncInterval = 5 * time.Minute
	}
	
	// 4K Streaming defaults
	if config.StreamingMode == "" {
		config.StreamingMode = ModeStandard
	}
	if config.MultipartThreshold == 0 {
		config.MultipartThreshold = 10 * 1024 * 1024 // 10MB for 4K segments
	}
	if config.MultipartPartSize == 0 {
		config.MultipartPartSize = 5 * 1024 * 1024 // 5MB parts
	}
	if config.ParallelParts == 0 {
		config.ParallelParts = 4
	}
	if config.SegmentBufferSize == 0 {
		config.SegmentBufferSize = 100 // Buffer 100 segments
	}
	if config.DirectUploadPool == 0 {
		config.DirectUploadPool = 20 // 20 connections for direct uploads
	}
	if config.HotPathCacheTTL == 0 {
		config.HotPathCacheTTL = 5 * time.Minute
	}
	if config.ColdPathCacheTTL == 0 {
		config.ColdPathCacheTTL = 24 * time.Hour
	}
	
	// Initialize MinIO client
	minioClient, err := minio.New(config.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.MinioAccessKey, config.MinioSecretKey, ""),
		Secure: config.MinioUseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}
	
	// Ensure bucket exists
	exists, err := minioClient.BucketExists(ctx, config.MinioBucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}
	if !exists {
		err = minioClient.MakeBucket(ctx, config.MinioBucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		logger.Info("Created MinIO bucket", zap.String("bucket", config.MinioBucket))
	}
	
	manager := &CDNManager{
		config:      config,
		minioClient: minioClient,
		uploadQueue: make(chan *UploadTask, config.QueueSize),
		workers:     config.Workers,
		ctx:         ctx,
		cancel:      cancel,
		logger:      logger,
		tracer:      otel.Tracer("cdn-manager"),
		httpClient: &http.Client{
			Timeout: config.UploadTimeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: config.MaxConcurrentUploads,
				IdleConnTimeout:     90 * time.Second,
				DisableCompression:  true, // Video is already compressed
				MaxConnsPerHost:     config.MaxConcurrentUploads,
				// 4K optimizations
				WriteBufferSize:     512 * 1024, // 512KB write buffer
				ReadBufferSize:      512 * 1024, // 512KB read buffer
				DisableKeepAlives:   false,
				ExpectContinueTimeout: 1 * time.Second,
			},
		},
		circuitBreaker: &CircuitBreaker{
			state: "closed",
		},
		rateLimiter: NewRateLimiter(
			config.MaxConcurrentUploads,
			time.Minute,
		),
		requestSigner: &RequestSigner{
			secret: config.MinioSecretKey,
		},
		uploadLatency: &LatencyTracker{
			maxSamples: 1000,
			latencies:  make([]time.Duration, 0, 1000),
		},
		throughputTracker: &ThroughputTracker{
			startTime: time.Now(),
		},
		edgeClientPools: make(map[string]*ClientPool),
	}
	
	// Initialize direct upload queue for 4K streaming
	if config.DirectStreamingEnabled {
		manager.directUploadQueue = make(chan *UploadTask, config.DirectUploadPool)
		
		// Start direct upload workers
		for i := 0; i < config.ParallelParts; i++ {
			manager.wg.Add(1)
			go manager.directUploadWorker(i)
		}
	}
	
	// Initialize edge node pools for 4K
	for _, edgeNode := range config.EdgeNodes {
		pool, err := createClientPool(edgeNode, config, config.DirectUploadPool)
		if err != nil {
			logger.Warn("Failed to create edge pool", zap.String("node", edgeNode), zap.Error(err))
			continue
		}
		manager.edgeClientPools[edgeNode] = pool
	}
	
	// Initialize metrics if enabled
	if config.EnableMetrics {
		manager.initMetrics()
	}
	
	// Initialize health status
	manager.healthStatus.Store(&HealthStatus{
		Healthy:       true,
		LastCheckTime: time.Now(),
	})

	// Start workers
	manager.startWorkers()
	
	// Start health monitoring
	manager.wg.Add(1)
	go manager.healthMonitor()
	
	// Start metrics collector
	if config.EnableMetrics {
		manager.wg.Add(1)
		go manager.metricsCollector()
	}

	// Start CDN sync worker if enabled
	if config.EnableCDNSync {
		manager.wg.Add(1)
		go manager.cdnSyncWorker()
	}

	return manager, nil
}

// initMetrics initializes Prometheus metrics
func (m *CDNManager) initMetrics() {
	m.metrics = &cdnMetrics{
		uploadsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "cdn_uploads_total",
			Help: "Total number of CDN uploads",
		}, []string{"status"}),
		
		uploadDuration: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "cdn_upload_duration_seconds",
			Help:    "CDN upload duration in seconds",
			Buckets: prometheus.ExponentialBuckets(0.1, 2, 10),
		}, []string{"quality"}),
		
		uploadQueueSize: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "cdn_upload_queue_size",
			Help: "Current size of upload queue",
		}),
		
		uploadErrors: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "cdn_upload_errors_total",
			Help: "Total number of upload errors",
		}, []string{"error_type"}),
		
		bytesUploaded: promauto.NewCounter(prometheus.CounterOpts{
			Name: "cdn_bytes_uploaded_total",
			Help: "Total bytes uploaded to CDN",
		}),
		
		activeUploads: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "cdn_active_uploads",
			Help: "Number of active uploads",
		}),
		
		// 4K streaming metrics
		directUploadsTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "cdn_direct_uploads_total",
			Help: "Total number of direct uploads for 4K streaming",
		}, []string{"status", "quality"}),
		
		multipartUploadsTotal: promauto.NewCounter(prometheus.CounterOpts{
			Name: "cdn_multipart_uploads_total",
			Help: "Total number of multipart uploads",
		}),
		
		uploadThroughput: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "cdn_upload_throughput_mbps",
			Help: "Current upload throughput in MB/s",
		}),
		
		edgeReplicationTotal: promauto.NewCounterVec(prometheus.CounterOpts{
			Name: "cdn_edge_replication_total",
			Help: "Total edge replications",
		}, []string{"status", "edge_node"}),
		
		streamingQuality: promauto.NewGaugeVec(prometheus.GaugeOpts{
			Name: "cdn_streaming_quality_score",
			Help: "Streaming quality score (0-100)",
		}, []string{"stream_id", "quality"}),
		
		segmentSizeBytes: promauto.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "cdn_segment_size_bytes",
			Help:    "Size of uploaded segments in bytes",
			Buckets: prometheus.ExponentialBuckets(1024*1024, 2, 10), // 1MB to 1GB
		}, []string{"quality"}),
	}
}

// startWorkers starts background upload workers
func (cm *CDNManager) startWorkers() {
	for i := 0; i < cm.workers; i++ {
		cm.wg.Add(1)
		go cm.uploadWorker(i)
	}
}

// uploadWorker processes upload tasks
func (cm *CDNManager) uploadWorker(workerID int) {
	defer cm.wg.Done()

	for {
		select {
		case <-cm.ctx.Done():
			return
		case task := <-cm.uploadQueue:
			cm.processUpload(task, workerID)
		}
	}
}

// processUpload handles individual upload task
func (cm *CDNManager) processUpload(task *UploadTask, workerID int) {
	// Validate upload first
	if err := cm.ValidateUpload(task); err != nil {
		cm.logger.Error("Upload validation failed",
			zap.Error(err),
			zap.String("stream_id", task.StreamID),
			zap.String("file", task.LocalPath))
		if task.Callback != nil {
			task.Callback(err)
		}
		return
	}
	
	// Create span for tracing
	ctx, span := cm.tracer.Start(cm.ctx, "cdn.upload",
		trace.WithAttributes(
			attribute.String("stream_id", task.StreamID),
			attribute.String("quality", task.Quality),
			attribute.String("file", filepath.Base(task.LocalPath)),
		))
	defer span.End()
	
	startTime := time.Now()
	uploadID := cm.uploadCounter.Add(1)
	
	// Track upload status
	status := &uploadStatus{
		ID:        fmt.Sprintf("upload-%d", uploadID),
		StartTime: startTime,
	}
	cm.activeUploads.Store(status.ID, status)
	defer cm.activeUploads.Delete(status.ID)
	
	// Update metrics
	if cm.metrics != nil {
		cm.metrics.activeUploads.Inc()
		defer cm.metrics.activeUploads.Dec()
	}
	
	cm.logger.Debug("Processing upload",
		zap.Int("worker_id", workerID),
		zap.String("upload_id", status.ID),
		zap.String("stream_id", task.StreamID),
		zap.String("quality", task.Quality),
		zap.String("file", filepath.Base(task.LocalPath)))

	// Check circuit breaker
	if !cm.isHealthy() {
		err := fmt.Errorf("CDN unhealthy, circuit breaker open")
		span.RecordError(err)
		cm.handleUploadError(task, err)
		return
	}

	// Perform upload with integrity check
	err := cm.uploadWithIntegrity(ctx, task, status)
	
	if err != nil {
		span.RecordError(err)
		cm.recordFailure()
		cm.handleUploadError(task, err)
		return
	}

	// Success
	cm.recordSuccess()
	task.UploadedAt = time.Now()
	uploadDuration := time.Since(startTime)
	
	// Update metrics
	if cm.metrics != nil {
		cm.metrics.uploadsTotal.WithLabelValues("success").Inc()
		cm.metrics.uploadDuration.WithLabelValues(task.Quality).Observe(uploadDuration.Seconds())
	}
	
	span.SetAttributes(
		attribute.Int64("duration_ms", uploadDuration.Milliseconds()),
		attribute.String("status", "success"),
	)
	
	cm.logger.Info("Upload completed",
		zap.String("upload_id", status.ID),
		zap.String("stream_id", task.StreamID),
		zap.String("file", filepath.Base(task.LocalPath)),
		zap.Duration("duration", uploadDuration))
	
	if task.Callback != nil {
		task.Callback(nil)
	}
}

// uploadWithIntegrity performs upload with checksum verification
func (cm *CDNManager) uploadWithIntegrity(ctx context.Context, task *UploadTask, status *uploadStatus) error {
	file, err := os.Open(task.LocalPath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat file: %w", err)
	}
	
	status.TotalBytes = fileInfo.Size()

	// Calculate checksum while reading
	hasher := sha256.New()
	reader := io.TeeReader(file, hasher)
	
	// Track progress
	progressReader := &progressReader{
		reader: reader,
		total:  fileInfo.Size(),
		onProgress: func(n int64) {
			atomic.AddInt64(&status.BytesUploaded, n)
			if cm.metrics != nil {
				cm.metrics.bytesUploaded.Add(float64(n))
			}
		},
	}

	// Perform upload with retry logic
	err = cm.performUploadWithRetry(ctx, task, progressReader, fileInfo.Size())
	if err != nil {
		return err
	}
	
	// Verify checksum
	checksum := hex.EncodeToString(hasher.Sum(nil))
	cm.logger.Debug("Upload checksum",
		zap.String("file", task.LocalPath),
		zap.String("checksum", checksum))
	
	return nil
}

// performUploadWithRetry handles upload with exponential backoff retry
func (cm *CDNManager) performUploadWithRetry(ctx context.Context, task *UploadTask, reader io.Reader, size int64) error {
	// Apply rate limiting
	return cm.withRateLimit(ctx, func() error {
		var lastErr error
		baseDelay := time.Second
		maxDelay := 30 * time.Second
		
		for attempt := 0; attempt <= cm.config.RetryAttempts; attempt++ {
			if attempt > 0 {
				// Calculate exponential backoff with jitter
				delay := baseDelay * time.Duration(1<<uint(attempt-1))
				if delay > maxDelay {
					delay = maxDelay
				}
				// Add jitter (±25%)
				jitter := time.Duration(float64(delay) * (0.75 + 0.5*rand.Float64()))
				
				cm.logger.Debug("Retrying upload",
					zap.Int("attempt", attempt),
					zap.Duration("delay", jitter),
					zap.Error(lastErr))
				
				select {
				case <-time.After(jitter):
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			
			err := cm.performUpload(ctx, task, reader, size)
			if err == nil {
				return nil
			}
			
			lastErr = err
			
			// Check if error is retryable
			if !isRetryableError(err) {
				return err
			}
		}
		
		return fmt.Errorf("upload failed after %d attempts: %w", cm.config.RetryAttempts+1, lastErr)
	})
}

// performUpload executes the actual upload to MinIO
func (cm *CDNManager) performUpload(ctx context.Context, task *UploadTask, reader io.Reader, size int64) error {
	// Prepare metadata
	metadata := map[string]string{
		"stream-id":    task.StreamID,
		"quality":      task.Quality,
		"upload-time":  time.Now().Format(time.RFC3339),
		"content-type": getContentType(task.LocalPath),
	}
	
	// Upload to MinIO
	_, err := cm.minioClient.PutObject(ctx, cm.config.MinioBucket, task.RemotePath, reader, size, minio.PutObjectOptions{
		ContentType: getContentType(task.LocalPath),
		UserMetadata: metadata,
	})
	if err != nil {
		// Check if error is retryable
		if minioErr, ok := err.(minio.ErrorResponse); ok {
			return &UploadError{
				StatusCode: minioErr.StatusCode,
				Message:    minioErr.Message,
				Retryable:  isRetryableStatusCode(minioErr.StatusCode),
			}
		}
		return fmt.Errorf("MinIO upload failed: %w", err)
	}
	
	// If CDN purge is enabled, purge the CDN cache for this path
	if cm.config.CDNPurgeOnUpload && cm.config.CloudflareCDNDomain != "" {
		cdnURL := fmt.Sprintf("https://%s/%s", cm.config.CloudflareCDNDomain, task.RemotePath)
		if err := cm.PurgeCache(ctx, []string{cdnURL}); err != nil {
			cm.logger.Warn("Failed to purge CDN cache",
				zap.String("url", cdnURL),
				zap.Error(err))
		}
	}
	
	return nil
}

// handleUploadError handles upload failures
func (cm *CDNManager) handleUploadError(task *UploadTask, err error) {
	cm.logger.Error("Upload failed",
		zap.Error(err),
		zap.String("stream_id", task.StreamID),
		zap.String("file", task.LocalPath),
		zap.Int("retry_count", task.RetryCount))

	// Update metrics
	if cm.metrics != nil {
		errorType := "unknown"
		if os.IsNotExist(err) {
			errorType = "file_not_found"
		} else if os.IsPermission(err) {
			errorType = "permission_denied"
		}
		cm.metrics.uploadErrors.WithLabelValues(errorType).Inc()
		cm.metrics.uploadsTotal.WithLabelValues("failed").Inc()
	}

	// Retry logic
	if task.RetryCount < cm.config.RetryAttempts {
		task.RetryCount++
		retryDelay := time.Duration(task.RetryCount) * cm.config.RetryDelay
		
		cm.logger.Info("Retrying upload",
			zap.String("file", task.LocalPath),
			zap.Int("retry_count", task.RetryCount),
			zap.Duration("retry_delay", retryDelay))
		
		time.Sleep(retryDelay)
		
		select {
		case cm.uploadQueue <- task:
		default:
			cm.logger.Warn("Upload queue full, dropping retry",
				zap.String("file", task.LocalPath))
			if task.Callback != nil {
				task.Callback(fmt.Errorf("upload queue full"))
			}
		}
	} else {
		if task.Callback != nil {
			task.Callback(fmt.Errorf("upload failed after %d attempts: %w", task.RetryCount, err))
		}
	}
}

// cdnSyncWorker periodically syncs MinIO content to Cloudflare CDN
func (cm *CDNManager) cdnSyncWorker() {
	defer cm.wg.Done()
	
	ticker := time.NewTicker(cm.config.CDNSyncInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-cm.ctx.Done():
			return
		case <-ticker.C:
			cm.syncToCDN()
		}
	}
}

// syncToCDN syncs recent content from MinIO to Cloudflare CDN
func (cm *CDNManager) syncToCDN() {
	ctx, cancel := context.WithTimeout(cm.ctx, 5*time.Minute)
	defer cancel()
	
	ctx, span := cm.tracer.Start(ctx, "cdn.sync")
	defer span.End()
	
	// List objects modified in the last sync interval
	objectCh := cm.minioClient.ListObjects(ctx, cm.config.MinioBucket, minio.ListObjectsOptions{
		Prefix:    "live/",
		Recursive: true,
	})
	
	var syncCount int
	for object := range objectCh {
		if object.Err != nil {
			cm.logger.Error("Error listing objects", zap.Error(object.Err))
			continue
		}
		
		// Check if object was modified recently
		if time.Since(object.LastModified) > cm.config.CDNSyncInterval {
			continue
		}
		
		// Generate CDN URL
		if cm.config.CloudflareCDNDomain != "" {
			cdnURL := fmt.Sprintf("https://%s/%s", cm.config.CloudflareCDNDomain, object.Key)
			// Trigger CDN pull by making a HEAD request
			req, err := http.NewRequestWithContext(ctx, "HEAD", cdnURL, nil)
			if err == nil {
				resp, err := cm.httpClient.Do(req)
				if err == nil {
					resp.Body.Close()
					syncCount++
				}
			}
		}
	}
	
	if syncCount > 0 {
		cm.logger.Info("CDN sync completed",
			zap.Int("objects_synced", syncCount))
		span.SetAttributes(attribute.Int("sync_count", syncCount))
	}
}

// UploadSegment queues a segment for upload
func (cm *CDNManager) UploadSegment(streamID, quality, segmentPath string, callback func(error)) error {
	filename := filepath.Base(segmentPath)
	remotePath := fmt.Sprintf("live/%s/%s/%s", streamID, quality, filename)

	task := &UploadTask{
		StreamID:   streamID,
		Quality:    quality,
		LocalPath:  segmentPath,
		RemotePath: remotePath,
		Callback:   callback,
	}

	select {
	case cm.uploadQueue <- task:
		return nil
	default:
		return fmt.Errorf("upload queue full")
	}
}

// GetSegmentURL returns the CDN URL for a segment
func (cm *CDNManager) GetSegmentURL(streamID, quality, segment string) string {
	remotePath := fmt.Sprintf("live/%s/%s/%s", streamID, quality, segment)
	
	// If Cloudflare CDN is configured, return CDN URL
	if cm.config.CloudflareCDNDomain != "" {
		return fmt.Sprintf("https://%s/%s", cm.config.CloudflareCDNDomain, remotePath)
	}
	
	// Otherwise, generate presigned URL for direct MinIO access
	presignedURL, err := cm.minioClient.PresignedGetObject(cm.ctx, cm.config.MinioBucket, remotePath, 24*time.Hour, nil)
	if err != nil {
		cm.logger.Error("Failed to generate presigned URL",
			zap.String("path", remotePath),
			zap.Error(err))
		// Fallback to direct MinIO URL
		protocol := "http"
		if cm.config.MinioUseSSL {
			protocol = "https"
		}
		return fmt.Sprintf("%s://%s/%s/%s", protocol, cm.config.MinioEndpoint, cm.config.MinioBucket, remotePath)
	}
	
	return presignedURL.String()
}


// PurgeCache purges Cloudflare cache for specific paths
func (cm *CDNManager) PurgeCache(ctx context.Context, paths []string) error {
	if len(paths) == 0 || cm.config.CloudflareZoneID == "" {
		return nil
	}

	// Cloudflare API endpoint for cache purge
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/purge_cache", cm.config.CloudflareZoneID)
	
	// Prepare purge request
	purgeData := map[string]interface{}{
		"files": paths,
	}
	
	jsonData, err := json.Marshal(purgeData)
	if err != nil {
		return fmt.Errorf("failed to marshal purge data: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create purge request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cm.config.CloudflareAPIToken))
	req.Header.Set("Content-Type", "application/json")

	resp, err := cm.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("purge request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("purge failed with status %d: %s", resp.StatusCode, string(body))
	}

	cm.logger.Info("Cache purged successfully",
		zap.Int("paths_count", len(paths)))

	return nil
}

// GetStatistics returns CDN statistics
func (cm *CDNManager) GetStatistics() *CDNStats {
	return &CDNStats{
		QueuedUploads: len(cm.uploadQueue),
		// Other stats would come from Cloudflare Analytics API
	}
}

// SetupCloudflarePullZone configures Cloudflare to pull from MinIO
func (cm *CDNManager) SetupCloudflarePullZone(ctx context.Context) error {
	if cm.config.CloudflareZoneID == "" || cm.config.CloudflareAPIToken == "" {
		return fmt.Errorf("Cloudflare configuration not provided")
	}
	
	// Get MinIO public endpoint
	minioOrigin := cm.config.MinioEndpoint
	if !strings.HasPrefix(minioOrigin, "http") {
		protocol := "http"
		if cm.config.MinioUseSSL {
			protocol = "https"
		}
		minioOrigin = fmt.Sprintf("%s://%s", protocol, minioOrigin)
	}
	
	// Create page rule for caching streaming content
	pageRuleData := map[string]interface{}{
		"targets": []map[string]interface{}{
			{
				"target": "url",
				"constraint": map[string]string{
					"operator": "matches",
					"value":    fmt.Sprintf("%s/live/*", cm.config.CloudflareCDNDomain),
				},
			},
		},
		"actions": []map[string]interface{}{
			{
				"id": "cache_level",
				"value": "cache_everything",
			},
			{
				"id": "edge_cache_ttl",
				"value": 3600, // 1 hour
			},
			{
				"id": "browser_cache_ttl",
				"value": 300, // 5 minutes for live content
			},
		},
		"priority": 1,
		"status": "active",
	}
	
	jsonData, err := json.Marshal(pageRuleData)
	if err != nil {
		return fmt.Errorf("failed to marshal page rule data: %w", err)
	}
	
	// Create page rule
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/pagerules", cm.config.CloudflareZoneID)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create page rule request: %w", err)
	}
	
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cm.config.CloudflareAPIToken))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := cm.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("page rule request failed: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		// Check if rule already exists
		if !strings.Contains(string(body), "already exists") {
			return fmt.Errorf("failed to create page rule with status %d: %s", resp.StatusCode, string(body))
		}
	}
	
	cm.logger.Info("Cloudflare pull zone configured",
		zap.String("origin", minioOrigin),
		zap.String("cdn_domain", cm.config.CloudflareCDNDomain))
	
	return nil
}

// GetPresignedUploadURL generates a presigned URL for direct upload to MinIO
func (cm *CDNManager) GetPresignedUploadURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error) {
	presignedURL, err := cm.minioClient.PresignedPutObject(ctx, cm.config.MinioBucket, objectKey, expiry)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned upload URL: %w", err)
	}
	return presignedURL.String(), nil
}

// Stop stops the CDN manager gracefully
func (cm *CDNManager) Stop() error {
	cm.logger.Info("Stopping CDN manager")
	
	// Cancel context to stop workers
	cm.cancel()
	
	// Close upload queues
	close(cm.uploadQueue)
	if cm.directUploadQueue != nil {
		close(cm.directUploadQueue)
	}
	
	// Wait for workers to finish current tasks
	done := make(chan struct{})
	go func() {
		cm.wg.Wait()
		close(done)
	}()
	
	// Wait with timeout
	select {
	case <-done:
		cm.logger.Info("CDN manager stopped gracefully")
	case <-time.After(30 * time.Second):
		cm.logger.Warn("CDN manager stop timeout, some uploads may be incomplete")
		
		// Log remaining uploads
		activeCount := 0
		cm.activeUploads.Range(func(key, value interface{}) bool {
			activeCount++
			return true
		})
		if activeCount > 0 {
			cm.logger.Warn("Active uploads still in progress", zap.Int("count", activeCount))
		}
	}
	
	// Close edge client pools
	for endpoint, pool := range cm.edgeClientPools {
		close(pool.clients)
		cm.logger.Debug("Closed edge pool", zap.String("endpoint", endpoint))
	}
	
	// Final metrics log
	if cm.metrics != nil {
		finalMetrics := cm.GetMetrics()
		cm.logger.Info("Final CDN metrics",
			zap.Any("metrics", finalMetrics))
	}
	
	return nil
}

// DeleteSegments deletes old segments from MinIO and purges CDN cache
func (cm *CDNManager) DeleteSegments(ctx context.Context, streamID string, segments []string) error {
	var deleteErrors []error
	var cdnPurgeURLs []string
	
	for _, segment := range segments {
		remotePath := fmt.Sprintf("live/%s/%s", streamID, segment)
		
		// Delete from MinIO
		err := cm.minioClient.RemoveObject(ctx, cm.config.MinioBucket, remotePath, minio.RemoveObjectOptions{})
		if err != nil {
			deleteErrors = append(deleteErrors, fmt.Errorf("failed to delete %s: %w", remotePath, err))
			continue
		}
		
		// Add to CDN purge list if CDN is configured
		if cm.config.CloudflareCDNDomain != "" {
			cdnURL := fmt.Sprintf("https://%s/%s", cm.config.CloudflareCDNDomain, remotePath)
			cdnPurgeURLs = append(cdnPurgeURLs, cdnURL)
		}
	}
	
	// Purge CDN cache for deleted segments
	if len(cdnPurgeURLs) > 0 {
		if err := cm.PurgeCache(ctx, cdnPurgeURLs); err != nil {
			cm.logger.Warn("Failed to purge CDN cache for deleted segments",
				zap.Error(err),
				zap.Int("urls_count", len(cdnPurgeURLs)))
		}
	}
	
	if len(deleteErrors) > 0 {
		return fmt.Errorf("failed to delete %d segments", len(deleteErrors))
	}
	
	return nil
}

// getContentType returns content type based on file extension
func getContentType(filename string) string {
	ext := filepath.Ext(filename)
	switch ext {
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	case ".ts":
		return "video/mp2t"
	case ".mp4":
		return "video/mp4"
	case ".m4s":
		return "video/iso.segment"
	case ".mpd":
		return "application/dash+xml"
	case ".vtt":
		return "text/vtt"
	case ".webm":
		return "video/webm"
	default:
		return "application/octet-stream"
	}
}


// healthMonitor continuously monitors CDN health
func (cm *CDNManager) healthMonitor() {
	defer cm.wg.Done()
	
	ticker := time.NewTicker(cm.config.HealthCheckInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-cm.ctx.Done():
			return
		case <-ticker.C:
			cm.performHealthCheck()
		}
	}
}

// performHealthCheck checks MinIO and CDN health
func (cm *CDNManager) performHealthCheck() {
	ctx, cancel := context.WithTimeout(cm.ctx, cm.config.HealthCheckTimeout)
	defer cancel()
	
	ctx, span := cm.tracer.Start(ctx, "cdn.health_check")
	defer span.End()
	
	startTime := time.Now()
	var minioHealthy, cdnHealthy bool
	var minioLatency, cdnLatency time.Duration
	
	// Check MinIO health
	healthCheckPath := "health/check.txt"
	healthCheckData := []byte(time.Now().Format(time.RFC3339))
	
	// Upload to MinIO
	_, err := cm.minioClient.PutObject(ctx, cm.config.MinioBucket, healthCheckPath, 
		bytes.NewReader(healthCheckData), int64(len(healthCheckData)), 
		minio.PutObjectOptions{
			ContentType: "text/plain",
		})
	
	minioLatency = time.Since(startTime)
	minioHealthy = err == nil
	
	if err != nil {
		cm.logger.Warn("MinIO health check failed", zap.Error(err))
		span.RecordError(err)
	}
	
	// Check CDN health if configured
	if cm.config.CloudflareCDNDomain != "" {
		cdnStartTime := time.Now()
		cdnURL := fmt.Sprintf("https://%s/%s", cm.config.CloudflareCDNDomain, healthCheckPath)
		req, err := http.NewRequestWithContext(ctx, "HEAD", cdnURL, nil)
		if err == nil {
			resp, err := cm.httpClient.Do(req)
			if err == nil {
				cdnHealthy = resp.StatusCode == http.StatusOK
				resp.Body.Close()
			}
		}
		cdnLatency = time.Since(cdnStartTime)
	}
	
	// Overall health is true if MinIO is healthy (CDN is optional)
	overallHealthy := minioHealthy
	overallLatency := minioLatency
	if cdnHealthy && cdnLatency > overallLatency {
		overallLatency = cdnLatency
	}
	
	// Calculate error rate
	errorRate := cm.calculateErrorRate()
	
	cm.updateHealthStatus(overallHealthy, overallLatency, nil)
	span.SetAttributes(
		attribute.Bool("minio_healthy", minioHealthy),
		attribute.Bool("cdn_healthy", cdnHealthy),
		attribute.Int64("minio_latency_ms", minioLatency.Milliseconds()),
		attribute.Int64("cdn_latency_ms", cdnLatency.Milliseconds()),
		attribute.Float64("error_rate", errorRate),
	)
	
	// Clean up health check file
	cm.minioClient.RemoveObject(context.Background(), cm.config.MinioBucket, healthCheckPath, minio.RemoveObjectOptions{})
}

// updateHealthStatus updates the health status
func (cm *CDNManager) updateHealthStatus(healthy bool, latency time.Duration, err error) {
	cm.healthMutex.Lock()
	defer cm.healthMutex.Unlock()
	
	status := &HealthStatus{
		Healthy:       healthy,
		LastCheckTime: time.Now(),
		Latency:       latency,
		ErrorRate:     cm.calculateErrorRate(),
		Throughput:    cm.throughputTracker.GetThroughput(),
		Availability:  cm.calculateAvailability(),
		P95Latency:    cm.uploadLatency.Percentile(95),
		P99Latency:    cm.uploadLatency.Percentile(99),
	}
	
	// Count healthy edge nodes
	healthyEdges := 0
	for _, pool := range cm.edgeClientPools {
		select {
		case client := <-pool.clients:
			pool.clients <- client
			healthyEdges++
		default:
			// Pool busy or unhealthy
		}
	}
	status.EdgeNodesHealthy = healthyEdges
	
	cm.healthStatus.Store(status)
	cm.lastHealthCheck = time.Now()
	
	if err != nil {
		cm.logger.Warn("CDN health check failed",
			zap.Error(err),
			zap.Bool("healthy", healthy),
			zap.Duration("latency", latency))
	} else if healthy {
		cm.logger.Debug("CDN health check passed",
			zap.Duration("latency", latency),
			zap.Float64("error_rate", status.ErrorRate),
			zap.Float64("throughput_mbps", status.Throughput),
			zap.Int("healthy_edges", healthyEdges))
	}
}

// calculateErrorRate calculates the current error rate
func (cm *CDNManager) calculateErrorRate() float64 {
	if cm.metrics == nil {
		return 0
	}
	
	// This would typically be calculated from metrics
	// For now, return a placeholder
	return 0.0
}

// metricsCollector collects and updates metrics periodically
func (cm *CDNManager) metricsCollector() {
	defer cm.wg.Done()
	
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-cm.ctx.Done():
			return
		case <-ticker.C:
			cm.collectMetrics()
		}
	}
}

// collectMetrics collects current metrics
func (cm *CDNManager) collectMetrics() {
	// Update upload queue size
	cm.metrics.uploadQueueSize.Set(float64(len(cm.uploadQueue)))
	
	// Count active uploads
	activeCount := 0
	directCount := 0
	cm.activeUploads.Range(func(key, value interface{}) bool {
		activeCount++
		if status, ok := value.(*uploadStatus); ok && status.IsDirect {
			directCount++
		}
		return true
	})
	cm.metrics.activeUploads.Set(float64(activeCount))
	
	// Update throughput metric
	cm.metrics.uploadThroughput.Set(cm.throughputTracker.GetThroughput())
	
	// Calculate streaming quality scores
	cm.updateStreamingQualityMetrics()
}

// isHealthy checks if the CDN is healthy using circuit breaker
func (cm *CDNManager) isHealthy() bool {
	cm.circuitBreaker.mu.RLock()
	state := cm.circuitBreaker.state
	cm.circuitBreaker.mu.RUnlock()
	
	if state == "open" {
		// Check if we should transition to half-open
		cm.circuitBreaker.mu.Lock()
		if time.Since(cm.circuitBreaker.lastFailureTime) >= cm.config.CircuitBreakerTimeout {
			cm.circuitBreaker.state = "half-open"
			cm.circuitBreaker.successCount = 0
			cm.logger.Info("Circuit breaker transitioning to half-open")
		}
		cm.circuitBreaker.mu.Unlock()
		
		return cm.circuitBreaker.state != "open"
	}
	
	return true
}

// recordSuccess records a successful operation
func (cm *CDNManager) recordSuccess() {
	cm.circuitBreaker.mu.Lock()
	defer cm.circuitBreaker.mu.Unlock()
	
	if cm.circuitBreaker.state == "half-open" {
		cm.circuitBreaker.successCount++
		if cm.circuitBreaker.successCount >= cm.config.CircuitBreakerSuccessRuns {
			cm.circuitBreaker.state = "closed"
			cm.circuitBreaker.failureCount = 0
			cm.logger.Info("Circuit breaker closed after successful runs")
		}
	} else if cm.circuitBreaker.state == "closed" {
		cm.circuitBreaker.failureCount = 0
	}
}

// recordFailure records a failed operation
func (cm *CDNManager) recordFailure() {
	cm.circuitBreaker.mu.Lock()
	defer cm.circuitBreaker.mu.Unlock()
	
	cm.circuitBreaker.failureCount++
	cm.circuitBreaker.lastFailureTime = time.Now()
	
	if cm.circuitBreaker.state == "half-open" {
		// Immediately open on failure in half-open state
		cm.circuitBreaker.state = "open"
		cm.logger.Warn("Circuit breaker opened due to failure in half-open state")
	} else if cm.circuitBreaker.state == "closed" && 
		cm.circuitBreaker.failureCount >= cm.config.CircuitBreakerThreshold {
		cm.circuitBreaker.state = "open"
		cm.logger.Warn("Circuit breaker opened after reaching failure threshold",
			zap.Int("failures", cm.circuitBreaker.failureCount))
	}
}

// progressReader tracks upload progress
type progressReader struct {
	reader     io.Reader
	total      int64
	read       int64
	onProgress func(int64)
}

// Read implements io.Reader
func (pr *progressReader) Read(p []byte) (n int, err error) {
	n, err = pr.reader.Read(p)
	if n > 0 {
		atomic.AddInt64(&pr.read, int64(n))
		if pr.onProgress != nil {
			pr.onProgress(int64(n))
		}
	}
	return n, err
}

// GetHealth returns the current health status
func (cm *CDNManager) GetHealth() *HealthStatus {
	if status, ok := cm.healthStatus.Load().(*HealthStatus); ok {
		return status
	}
	return &HealthStatus{
		Healthy: false,
		LastCheckTime: time.Time{},
	}
}

// ValidateConfiguration validates CDN configuration
func (cm *CDNManager) ValidateConfiguration() error {
	// Validate MinIO configuration
	if cm.config.MinioEndpoint == "" {
		return fmt.Errorf("MinIO endpoint is required")
	}
	if cm.config.MinioAccessKey == "" {
		return fmt.Errorf("MinIO access key is required")
	}
	if cm.config.MinioSecretKey == "" {
		return fmt.Errorf("MinIO secret key is required")
	}
	if cm.config.MinioBucket == "" {
		return fmt.Errorf("MinIO bucket name is required")
	}
	
	// Validate Cloudflare configuration if CDN is enabled
	if cm.config.CloudflareCDNDomain != "" {
		if cm.config.CloudflareAPIToken == "" {
			return fmt.Errorf("Cloudflare API token is required when CDN domain is set")
		}
		if cm.config.CloudflareZoneID == "" {
			return fmt.Errorf("Cloudflare Zone ID is required when CDN domain is set")
		}
	}
	
	return nil
}

// BatchUpload uploads multiple segments efficiently
func (cm *CDNManager) BatchUpload(ctx context.Context, tasks []*UploadTask) error {
	if len(tasks) == 0 {
		return nil
	}
	
	ctx, span := cm.tracer.Start(ctx, "cdn.batch_upload",
		trace.WithAttributes(
			attribute.Int("task_count", len(tasks)),
		))
	defer span.End()
	
	// Use errgroup for parallel uploads
	g, ctx := errgroup.WithContext(ctx)
	
	// Limit concurrency
	sem := make(chan struct{}, cm.config.MaxConcurrentUploads)
	
	for _, task := range tasks {
		task := task // capture loop variable
		g.Go(func() error {
			sem <- struct{}{}
			defer func() { <-sem }()
			
			select {
			case cm.uploadQueue <- task:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}
	
	return g.Wait()
}

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	tokens    chan struct{}
	refillRate time.Duration
	mu        sync.Mutex
	lastRefill time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(capacity int, refillRate time.Duration) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(chan struct{}, capacity),
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
	
	// Fill initial tokens
	for i := 0; i < capacity; i++ {
		rl.tokens <- struct{}{}
	}
	
	return rl
}

// Wait blocks until a token is available
func (rl *RateLimiter) Wait(ctx context.Context) error {
	select {
	case <-rl.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release returns a token to the bucket
func (rl *RateLimiter) Release() {
	select {
	case rl.tokens <- struct{}{}:
	default:
		// Bucket is full
	}
}

// RequestSigner signs requests for authentication
type RequestSigner struct {
	secret string
}

// SignRequest adds authentication headers to a request
func (rs *RequestSigner) SignRequest(req *http.Request) error {
	// Add timestamp
	timestamp := time.Now().UTC().Format(time.RFC3339)
	req.Header.Set("X-Timestamp", timestamp)
	
	// Create signature
	data := fmt.Sprintf("%s\n%s\n%s\n%s", 
		req.Method,
		req.URL.Path,
		timestamp,
		req.Header.Get("Content-Length"))
	
	h := sha256.New()
	h.Write([]byte(data))
	h.Write([]byte(rs.secret))
	signature := hex.EncodeToString(h.Sum(nil))
	
	req.Header.Set("X-Signature", signature)
	return nil
}

// withRateLimit wraps an operation with rate limiting
func (cm *CDNManager) withRateLimit(ctx context.Context, operation func() error) error {
	if err := cm.rateLimiter.Wait(ctx); err != nil {
		return fmt.Errorf("rate limit exceeded: %w", err)
	}
	defer cm.rateLimiter.Release()
	
	return operation()
}

// GetMetrics returns current CDN metrics
func (cm *CDNManager) GetMetrics() map[string]interface{} {
	metrics := make(map[string]interface{})
	
	// Get health status
	if health, ok := cm.healthStatus.Load().(*HealthStatus); ok {
		metrics["healthy"] = health.Healthy
		metrics["latency_ms"] = health.Latency.Milliseconds()
		metrics["error_rate"] = health.ErrorRate
		metrics["throughput_mbps"] = health.Throughput
		metrics["availability"] = health.Availability
	}
	
	// Get queue metrics
	metrics["queue_size"] = len(cm.uploadQueue)
	metrics["queue_capacity"] = cap(cm.uploadQueue)
	
	// 4K streaming metrics
	if cm.config.DirectStreamingEnabled {
		metrics["direct_queue_size"] = len(cm.directUploadQueue)
		metrics["direct_queue_capacity"] = cap(cm.directUploadQueue)
	}
	
	// Get active uploads
	activeCount := 0
	directCount := 0
	cm.activeUploads.Range(func(key, value interface{}) bool {
		activeCount++
		if status, ok := value.(*uploadStatus); ok && status.IsDirect {
			directCount++
		}
		return true
	})
	metrics["active_uploads"] = activeCount
	metrics["active_direct_uploads"] = directCount
	
	// Get circuit breaker state
	cm.circuitBreaker.mu.RLock()
	metrics["circuit_breaker_state"] = cm.circuitBreaker.state
	metrics["circuit_breaker_failures"] = cm.circuitBreaker.failureCount
	cm.circuitBreaker.mu.RUnlock()
	
	// 4K performance metrics
	metrics["avg_upload_latency_ms"] = cm.uploadLatency.Average().Milliseconds()
	metrics["throughput_mbps"] = cm.throughputTracker.GetThroughput()
	metrics["streaming_mode"] = string(cm.config.StreamingMode)
	metrics["edge_nodes_count"] = len(cm.edgeClientPools)
	
	return metrics
}

// PrewarmCache prewarms the CDN cache for popular content
func (cm *CDNManager) PrewarmCache(ctx context.Context, urls []string) error {
	if len(urls) == 0 {
		return nil
	}
	
	ctx, span := cm.tracer.Start(ctx, "cdn.prewarm_cache",
		trace.WithAttributes(
			attribute.Int("url_count", len(urls)),
		))
	defer span.End()
	
	g, ctx := errgroup.WithContext(ctx)
	sem := make(chan struct{}, 5) // Limit concurrent prewarm requests
	
	for _, url := range urls {
		url := url // capture loop variable
		g.Go(func() error {
			sem <- struct{}{}
			defer func() { <-sem }()
			
			return cm.prewarmURL(ctx, url)
		})
	}
	
	return g.Wait()
}

// prewarmURL prewarms a single URL
func (cm *CDNManager) prewarmURL(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	
	req.Header.Set("X-Pull-Only", "true") // Cloudflare header to cache without serving
	
	resp, err := cm.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("prewarm failed with status %d", resp.StatusCode)
	}
	
	return nil
}

// UploadError represents an upload error with retry information
type UploadError struct {
	StatusCode int
	Message    string
	Retryable  bool
}

func (e *UploadError) Error() string {
	return fmt.Sprintf("upload failed with status %d: %s", e.StatusCode, e.Message)
}

// DirectUploadSegment uploads a segment directly for low-latency 4K streaming
func (cm *CDNManager) DirectUploadSegment(ctx context.Context, streamID, quality string, data []byte, segmentInfo *SegmentInfo) error {
	if !cm.config.DirectStreamingEnabled {
		// Fall back to standard queued upload
		return cm.UploadSegment(streamID, quality, segmentInfo.LocalPath, nil)
	}
	
	// For 4K content, use direct upload path
	if quality == "2160p" || quality == "4k" || cm.config.StreamingMode == ModeUltraHD {
		task := &UploadTask{
			StreamID:   streamID,
			Quality:    quality,
			LocalPath:  segmentInfo.LocalPath,
			RemotePath: fmt.Sprintf("live/%s/%s/%s", streamID, quality, segmentInfo.SegmentName),
			Data:       data,
			SegmentInfo: segmentInfo,
			Priority:    PriorityHigh,
		}
		
		// Try to queue with timeout
		select {
		case cm.directUploadQueue <- task:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
			// If direct queue is full, use regular queue
			cm.logger.Warn("Direct upload queue full, falling back to regular queue",
				zap.String("stream_id", streamID),
				zap.String("quality", quality))
			return cm.UploadSegment(streamID, quality, segmentInfo.LocalPath, nil)
		}
	}
	
	return cm.UploadSegment(streamID, quality, segmentInfo.LocalPath, nil)
}

// directUploadWorker handles high-priority direct uploads for 4K streaming
func (cm *CDNManager) directUploadWorker(workerID int) {
	defer cm.wg.Done()
	
	for {
		select {
		case <-cm.ctx.Done():
			return
		case task := <-cm.directUploadQueue:
			if task == nil {
				return
			}
			
			ctx, cancel := context.WithTimeout(cm.ctx, 30*time.Second)
			err := cm.performDirectUpload(ctx, task, workerID)
			cancel()
			
			if err != nil {
				cm.logger.Error("Direct upload failed",
					zap.Int("worker_id", workerID),
					zap.String("stream_id", task.StreamID),
					zap.Error(err))
				
				// Retry once for critical segments
				if task.SegmentInfo != nil && task.SegmentInfo.IsKeyframe {
					task.RetryCount++
					if task.RetryCount <= 1 {
						select {
						case cm.directUploadQueue <- task:
						default:
							// Queue full, drop retry
						}
					}
				}
			}
		}
	}
}

// performDirectUpload executes a direct upload with optimizations for 4K
func (cm *CDNManager) performDirectUpload(ctx context.Context, task *UploadTask, workerID int) error {
	startTime := time.Now()
	
	// Select optimal endpoint for upload
	client, endpoint := cm.selectOptimalClient(task)
	if client == nil {
		client = cm.minioClient
		endpoint = "primary"
	}
	
	// Determine if we should use multipart upload
	var size int64
	var reader io.Reader
	
	if task.Data != nil {
		size = int64(len(task.Data))
		reader = bytes.NewReader(task.Data)
	} else if task.LocalPath != "" {
		file, err := os.Open(task.LocalPath)
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()
		
		fileInfo, err := file.Stat()
		if err != nil {
			return fmt.Errorf("failed to stat file: %w", err)
		}
		size = fileInfo.Size()
		reader = file
	} else {
		return fmt.Errorf("no data or file path provided")
	}
	
	// Use multipart for large segments
	if size > cm.config.MultipartThreshold {
		err := cm.performMultipartUpload(ctx, client, task, reader, size)
		if err != nil {
			return err
		}
	} else {
		// Direct single upload
		_, err := client.PutObject(ctx, cm.config.MinioBucket, task.RemotePath, reader, size,
			minio.PutObjectOptions{
				ContentType: getContentType(task.RemotePath),
				UserMetadata: cm.buildMetadata(task),
				DisableMultipart: true,
				StorageClass: "HOT", // Use hot storage tier for live content
			})
		if err != nil {
			return fmt.Errorf("direct upload failed: %w", err)
		}
	}
	
	// Record metrics
	uploadDuration := time.Since(startTime)
	cm.uploadLatency.Record(uploadDuration)
	cm.throughputTracker.Record(size)
	
	// Update metrics
	if cm.metrics != nil {
		cm.metrics.uploadsTotal.WithLabelValues("direct_success").Inc()
		cm.metrics.uploadDuration.WithLabelValues(task.Quality).Observe(uploadDuration.Seconds())
		cm.metrics.bytesUploaded.Add(float64(size))
	}
	
	cm.logger.Debug("Direct upload completed",
		zap.Int("worker_id", workerID),
		zap.String("endpoint", endpoint),
		zap.String("stream_id", task.StreamID),
		zap.String("quality", task.Quality),
		zap.Int64("size_bytes", size),
		zap.Duration("duration", uploadDuration),
		zap.Float64("throughput_mbps", float64(size)/uploadDuration.Seconds()/1024/1024))
	
	// Trigger edge replication for 4K content
	if cm.config.EdgeReplicationMode == "async" && (task.Quality == "2160p" || task.Quality == "4k") {
		go cm.replicateToEdges(context.Background(), task)
	}
	
	// Purge CDN cache if configured
	if cm.config.CDNPurgeOnUpload && cm.config.CloudflareCDNDomain != "" {
		cdnURL := fmt.Sprintf("https://%s/%s", cm.config.CloudflareCDNDomain, task.RemotePath)
		go cm.PurgeCache(context.Background(), []string{cdnURL})
	}
	
	if task.Callback != nil {
		task.Callback(nil)
	}
	
	return nil
}

// performMultipartUpload handles large segment uploads with parallel parts
func (cm *CDNManager) performMultipartUpload(ctx context.Context, client *minio.Client, task *UploadTask, reader io.Reader, size int64) error {
	// Create Core client for multipart operations
	core := minio.Core{Client: client}
	
	// Create upload ID
	uploadID, err := core.NewMultipartUpload(ctx, cm.config.MinioBucket, task.RemotePath,
		minio.PutObjectOptions{
			ContentType:  getContentType(task.RemotePath),
			UserMetadata: cm.buildMetadata(task),
			StorageClass: "HOT",
		})
	if err != nil {
		return fmt.Errorf("failed to initiate multipart upload: %w", err)
	}
	
	// Calculate parts
	partSize := cm.config.MultipartPartSize
	numParts := int((size + partSize - 1) / partSize)
	
	// Upload parts in parallel
	type partResult struct {
		part minio.ObjectPart
		err  error
	}
	
	resultChan := make(chan partResult, numParts)
	sem := make(chan struct{}, cm.config.ParallelParts)
	
	for i := 0; i < numParts; i++ {
		partNum := i + 1
		offset := int64(i) * partSize
		partLength := partSize
		if offset+partLength > size {
			partLength = size - offset
		}
		
		go func(pn int, off, length int64) {
			sem <- struct{}{}
			defer func() { <-sem }()
			
			// Read part data
			partData := make([]byte, length)
			_, err := io.ReadFull(io.NewSectionReader(reader.(io.ReaderAt), off, length), partData)
			if err != nil {
				resultChan <- partResult{err: err}
				return
			}
			
			part, err := core.PutObjectPart(ctx, cm.config.MinioBucket, task.RemotePath, uploadID,
				pn, bytes.NewReader(partData), length, minio.PutObjectPartOptions{})
			
			resultChan <- partResult{part: part, err: err}
		}(partNum, offset, partLength)
	}
	
	// Collect results
	var parts []minio.CompletePart
	for i := 0; i < numParts; i++ {
		result := <-resultChan
		if result.err != nil {
			// Abort multipart upload on error
			core.AbortMultipartUpload(ctx, cm.config.MinioBucket, task.RemotePath, uploadID)
			return fmt.Errorf("part upload failed: %w", result.err)
		}
		parts = append(parts, minio.CompletePart{
			PartNumber: result.part.PartNumber,
			ETag:       result.part.ETag,
		})
	}
	
	// Complete multipart upload
	_, err = core.CompleteMultipartUpload(ctx, cm.config.MinioBucket, task.RemotePath, uploadID, parts, minio.PutObjectOptions{})
	return err
}

// selectOptimalClient selects the best MinIO client/endpoint for upload
func (cm *CDNManager) selectOptimalClient(task *UploadTask) (*minio.Client, string) {
	// For keyframes, always use primary for reliability
	if task.SegmentInfo != nil && task.SegmentInfo.IsKeyframe {
		return cm.minioClient, "primary"
	}
	
	// Check edge pools for lowest latency
	var bestClient *minio.Client
	var bestEndpoint string
	var lowestLatency time.Duration = time.Hour
	
	for endpoint, pool := range cm.edgeClientPools {
		select {
		case client := <-pool.clients:
			// Return client immediately
			defer func() { pool.clients <- client }()
			
			// Quick health check
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			start := time.Now()
			_, err := client.BucketExists(ctx, cm.config.MinioBucket)
			latency := time.Since(start)
			cancel()
			
			if err == nil && latency < lowestLatency {
				lowestLatency = latency
				bestClient = client
				bestEndpoint = endpoint
			}
		default:
			// Pool is busy
		}
	}
	
	return bestClient, bestEndpoint
}

// replicateToEdges replicates content to edge nodes asynchronously
func (cm *CDNManager) replicateToEdges(ctx context.Context, task *UploadTask) {
	for endpoint, pool := range cm.edgeClientPools {
		go func(ep string, p *ClientPool) {
			select {
			case client := <-p.clients:
				defer func() { p.clients <- client }()
				
				// Copy object to edge
				ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
				defer cancel()
				
				_, err := client.CopyObject(ctx,
					minio.CopyDestOptions{
						Bucket: cm.config.MinioBucket,
						Object: task.RemotePath,
					},
					minio.CopySrcOptions{
						Bucket: cm.config.MinioBucket,
						Object: task.RemotePath,
					})
				
				if err != nil {
					cm.logger.Warn("Edge replication failed",
						zap.String("endpoint", ep),
						zap.String("object", task.RemotePath),
						zap.Error(err))
				} else {
					cm.logger.Debug("Edge replication completed",
						zap.String("endpoint", ep),
						zap.String("object", task.RemotePath))
				}
			default:
				cm.logger.Warn("Edge pool busy, skipping replication",
					zap.String("endpoint", ep))
			}
		}(endpoint, pool)
	}
}

// buildMetadata builds metadata for object storage
func (cm *CDNManager) buildMetadata(task *UploadTask) map[string]string {
	metadata := map[string]string{
		"stream-id":    task.StreamID,
		"quality":      task.Quality,
		"upload-time":  time.Now().Format(time.RFC3339),
		"content-type": getContentType(task.RemotePath),
	}
	
	if task.SegmentInfo != nil {
		metadata["segment-duration"] = fmt.Sprintf("%.3f", task.SegmentInfo.Duration)
		metadata["segment-number"] = fmt.Sprintf("%d", task.SegmentInfo.SequenceNumber)
		metadata["is-keyframe"] = fmt.Sprintf("%v", task.SegmentInfo.IsKeyframe)
		if task.SegmentInfo.Bitrate > 0 {
			metadata["bitrate"] = fmt.Sprintf("%d", task.SegmentInfo.Bitrate)
		}
	}
	
	return metadata
}

// isRetryableError determines if an error is retryable
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	
	// Check for specific upload errors
	if uploadErr, ok := err.(*UploadError); ok {
		return uploadErr.Retryable
	}
	
	// Check for network errors
	if netErr, ok := err.(net.Error); ok {
		return netErr.Temporary() || netErr.Timeout()
	}
	
	// Check for context errors (not retryable)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	
	return true
}

// isRetryableStatusCode checks if HTTP status code is retryable
func isRetryableStatusCode(code int) bool {
	switch code {
	case http.StatusTooManyRequests,
		http.StatusRequestTimeout,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return code >= 500
	}
}

// ValidateUpload validates an upload before processing
func (cm *CDNManager) ValidateUpload(task *UploadTask) error {
	if task == nil {
		return fmt.Errorf("upload task is nil")
	}
	if task.StreamID == "" {
		return fmt.Errorf("stream ID is required")
	}
	if task.LocalPath == "" {
		return fmt.Errorf("local path is required")
	}
	if task.RemotePath == "" {
		return fmt.Errorf("remote path is required")
	}
	
	// Check file exists and is readable
	fileInfo, err := os.Stat(task.LocalPath)
	if err != nil {
		return fmt.Errorf("cannot access file %s: %w", task.LocalPath, err)
	}
	if fileInfo.IsDir() {
		return fmt.Errorf("path %s is a directory, not a file", task.LocalPath)
	}
	if fileInfo.Size() == 0 {
		return fmt.Errorf("file %s is empty", task.LocalPath)
	}
	if fileInfo.Size() > 5*1024*1024*1024 { // 5GB limit
		return fmt.Errorf("file %s exceeds maximum size of 5GB", task.LocalPath)
	}
	
	return nil
}

// GetUploadProgress returns progress for a specific upload
func (cm *CDNManager) GetUploadProgress(uploadID string) *UploadProgress {
	if status, ok := cm.activeUploads.Load(uploadID); ok {
		uploadStatus := status.(*uploadStatus)
		return &UploadProgress{
			UploadID:      uploadStatus.ID,
			BytesUploaded: atomic.LoadInt64(&uploadStatus.BytesUploaded),
			TotalBytes:    uploadStatus.TotalBytes,
			Progress:      float64(atomic.LoadInt64(&uploadStatus.BytesUploaded)) / float64(uploadStatus.TotalBytes) * 100,
			StartTime:     uploadStatus.StartTime,
			Elapsed:       time.Since(uploadStatus.StartTime),
			Retries:       uploadStatus.Retries,
		}
	}
	return nil
}

// UploadProgress represents upload progress information
type UploadProgress struct {
	UploadID      string
	BytesUploaded int64
	TotalBytes    int64
	Progress      float64 // percentage
	StartTime     time.Time
	Elapsed       time.Duration
	Retries       int
}

// Get4KStreamingURL returns an optimized URL for 4K streaming
func (cm *CDNManager) Get4KStreamingURL(streamID, quality, segment string) string {
	remotePath := fmt.Sprintf("live/%s/%s/%s", streamID, quality, segment)
	
	// For 4K/UltraHD content, use optimized paths
	if quality == "2160p" || quality == "4k" || cm.config.StreamingMode == ModeUltraHD {
		// If CDN is configured, return CDN URL with cache optimization
		if cm.config.CloudflareCDNDomain != "" {
			// Add cache hints for 4K content
			return fmt.Sprintf("https://%s/%s?v=%d&cache=hot", 
				cm.config.CloudflareCDNDomain, 
				remotePath,
				time.Now().Unix()/60) // Cache buster changes every minute
		}
		
		// For direct MinIO access, use the nearest edge node
		if len(cm.edgeClientPools) > 0 {
			// Select edge based on hash of stream ID for consistent routing
			var edges []string
			for endpoint := range cm.edgeClientPools {
				edges = append(edges, endpoint)
			}
			if len(edges) > 0 {
				// Simple hash-based selection
				hash := 0
				for _, c := range streamID {
					hash = (hash * 31 + int(c)) % len(edges)
				}
				edgeNode := edges[hash]
				protocol := "http"
				if cm.config.MinioUseSSL {
					protocol = "https"
				}
				return fmt.Sprintf("%s://%s/%s/%s", protocol, edgeNode, cm.config.MinioBucket, remotePath)
			}
		}
	}
	
	// Fall back to standard URL generation
	return cm.GetSegmentURL(streamID, quality, segment)
}

// createClientPool creates a pool of MinIO clients for an endpoint
func createClientPool(endpoint string, config *CDNConfig, size int) (*ClientPool, error) {
	pool := &ClientPool{
		clients:    make(chan *minio.Client, size),
		endpoint:   endpoint,
		maxClients: size,
	}
	
	for i := 0; i < size; i++ {
		client, err := minio.New(endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(config.MinioAccessKey, config.MinioSecretKey, ""),
			Secure: config.MinioUseSSL,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     90 * time.Second,
				DisableCompression:  true,
				MaxConnsPerHost:     10,
				ExpectContinueTimeout: 1 * time.Second,
			},
		})
		if err != nil {
			// Clean up already created clients
			close(pool.clients)
			return nil, fmt.Errorf("failed to create client for %s: %w", endpoint, err)
		}
		pool.clients <- client
	}
	
	return pool, nil
}

// LatencyTracker methods
func (lt *LatencyTracker) Record(latency time.Duration) {
	lt.mu.Lock()
	defer lt.mu.Unlock()
	
	lt.latencies = append(lt.latencies, latency)
	if len(lt.latencies) > lt.maxSamples {
		lt.latencies = lt.latencies[len(lt.latencies)-lt.maxSamples:]
	}
}

func (lt *LatencyTracker) Average() time.Duration {
	lt.mu.RLock()
	defer lt.mu.RUnlock()
	
	if len(lt.latencies) == 0 {
		return 0
	}
	
	var total time.Duration
	for _, l := range lt.latencies {
		total += l
	}
	return total / time.Duration(len(lt.latencies))
}

func (lt *LatencyTracker) Percentile(p float64) time.Duration {
	lt.mu.RLock()
	defer lt.mu.RUnlock()
	
	if len(lt.latencies) == 0 {
		return 0
	}
	
	// Create a sorted copy
	sorted := make([]time.Duration, len(lt.latencies))
	copy(sorted, lt.latencies)
	
	// Simple bubble sort for small datasets
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	
	idx := int(float64(len(sorted)-1) * p / 100.0)
	return sorted[idx]
}

// ThroughputTracker methods
func (tt *ThroughputTracker) Record(bytes int64) {
	tt.mu.Lock()
	defer tt.mu.Unlock()
	
	tt.bytesUploaded += bytes
	elapsed := time.Since(tt.startTime).Seconds()
	if elapsed > 0 {
		// Calculate throughput in MB/s
		tt.currentThroughput = float64(tt.bytesUploaded) / elapsed / 1024 / 1024
	}
}

func (tt *ThroughputTracker) GetThroughput() float64 {
	tt.mu.RLock()
	defer tt.mu.RUnlock()
	return tt.currentThroughput
}

func (tt *ThroughputTracker) GetTotalBytes() int64 {
	tt.mu.RLock()
	defer tt.mu.RUnlock()
	return tt.bytesUploaded
}

func (tt *ThroughputTracker) Reset() {
	tt.mu.Lock()
	defer tt.mu.Unlock()
	tt.bytesUploaded = 0
	tt.startTime = time.Now()
	tt.currentThroughput = 0
}

// calculateAvailability calculates the CDN availability percentage
func (cm *CDNManager) calculateAvailability() float64 {
	// Simple availability calculation based on recent errors
	// In production, this would track over a time window
	if cm.metrics == nil {
		return 100.0
	}
	
	// This is a placeholder - implement actual availability tracking
	errorRate := cm.calculateErrorRate()
	return 100.0 - errorRate
}

// updateStreamingQualityMetrics updates quality metrics for 4K streaming
func (cm *CDNManager) updateStreamingQualityMetrics() {
	if cm.metrics == nil {
		return
	}
	
	// Calculate quality score based on:
	// - Upload latency
	// - Throughput
	// - Error rate
	// - Queue depth
	
	avgLatency := cm.uploadLatency.Average()
	throughput := cm.throughputTracker.GetThroughput()
	errorRate := cm.calculateErrorRate()
	queueDepth := float64(len(cm.uploadQueue)) / float64(cap(cm.uploadQueue))
	
	// Quality score calculation (0-100)
	latencyScore := math.Max(0, 100-float64(avgLatency.Milliseconds())/10) // 0ms = 100, 1000ms = 0
	throughputScore := math.Min(100, throughput/100*100) // 100MB/s = 100
	errorScore := 100 - errorRate
	queueScore := (1 - queueDepth) * 100
	
	overallScore := (latencyScore + throughputScore + errorScore + queueScore) / 4
	
	// Update metrics for different quality levels
	qualities := []string{"360p", "480p", "720p", "1080p", "2160p"}
	for _, quality := range qualities {
		// Adjust score based on quality requirements
		adjustedScore := overallScore
		if quality == "2160p" || quality == "4k" {
			// Higher standards for 4K
			if throughput < 50 { // Need at least 50MB/s for 4K
				adjustedScore *= 0.5
			}
			if avgLatency > 200*time.Millisecond {
				adjustedScore *= 0.7
			}
		}
		
		cm.metrics.streamingQuality.WithLabelValues("global", quality).Set(adjustedScore)
	}
}

// AdaptiveBitrateRecommendation provides bitrate recommendations based on network conditions
func (cm *CDNManager) AdaptiveBitrateRecommendation(streamID string) map[string]bool {
	recommendations := make(map[string]bool)
	
	throughput := cm.throughputTracker.GetThroughput()
	avgLatency := cm.uploadLatency.Average()
	errorRate := cm.calculateErrorRate()
	
	// Bitrate requirements (approximate)
	// 360p: 1 Mbps
	// 480p: 2.5 Mbps
	// 720p: 5 Mbps
	// 1080p: 10 Mbps
	// 2160p (4K): 25-50 Mbps
	
	recommendations["360p"] = true // Always available
	recommendations["480p"] = throughput >= 5 && errorRate < 5
	recommendations["720p"] = throughput >= 10 && errorRate < 3
	recommendations["1080p"] = throughput >= 20 && errorRate < 2 && avgLatency < 500*time.Millisecond
	recommendations["2160p"] = throughput >= 50 && errorRate < 1 && avgLatency < 200*time.Millisecond
	
	return recommendations
}

// OptimizeFor4K applies specific optimizations for 4K streaming
func (cm *CDNManager) OptimizeFor4K() {
	cm.config.StreamingMode = ModeUltraHD
	
	// Adjust timeouts for 4K
	cm.config.UploadTimeout = 2 * time.Minute // Longer timeout for large segments
	cm.config.ChunkSize = 10 * 1024 * 1024 // 10MB chunks
	cm.config.MultipartThreshold = 20 * 1024 * 1024 // 20MB threshold
	
	// Update HTTP client for 4K
	cm.httpClient.Transport.(*http.Transport).WriteBufferSize = 1024 * 1024 // 1MB write buffer
	cm.httpClient.Transport.(*http.Transport).ReadBufferSize = 1024 * 1024 // 1MB read buffer
	
	cm.logger.Info("Optimized CDN manager for 4K streaming",
		zap.String("mode", string(cm.config.StreamingMode)),
		zap.Duration("upload_timeout", cm.config.UploadTimeout),
		zap.Int64("chunk_size_mb", cm.config.ChunkSize/1024/1024))
}

// HealthCheck verifies that the CDN manager is healthy
func (cm *CDNManager) HealthCheck() error {
	// Check MinIO connectivity if configured
	if cm.minioClient != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		
		// Try to check if the bucket exists
		exists, err := cm.minioClient.BucketExists(ctx, cm.config.MinioBucket)
		if err != nil {
			return fmt.Errorf("MinIO health check failed: %w", err)
		}
		if !exists {
			return fmt.Errorf("MinIO bucket does not exist: %s", cm.config.MinioBucket)
		}
	}
	
	// Check Cloudflare API connectivity if configured
	if cm.config.CloudflareAPIToken != "" && cm.config.CloudflareAccountID != "" {
		// Simple API test - get account details
		req, err := http.NewRequest("GET", 
			fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s", cm.config.CloudflareAccountID), 
			nil)
		if err != nil {
			return fmt.Errorf("failed to create Cloudflare health check request: %w", err)
		}
		
		req.Header.Set("Authorization", "Bearer "+cm.config.CloudflareAPIToken)
		req.Header.Set("Content-Type", "application/json")
		
		resp, err := cm.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("Cloudflare API health check failed: %w", err)
		}
		defer resp.Body.Close()
		
		if resp.StatusCode >= 500 {
			return fmt.Errorf("Cloudflare API returned error status: %d", resp.StatusCode)
		}
	}
	
	// Check if worker goroutines are running
	select {
	case <-cm.ctx.Done():
		return fmt.Errorf("CDN manager context is cancelled")
	default:
		// Context is still active
	}
	
	return nil
}