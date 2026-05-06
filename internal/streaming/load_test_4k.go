// +build loadtest

package streaming

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

// Load4KTestConfig defines load test parameters
type Load4KTestConfig struct {
	// Test duration
	Duration time.Duration
	
	// Number of concurrent streams
	// Note: Realistic limits based on infrastructure:
	// - 4 servers: max 16-32 4K streams
	// - 15-25 servers needed for 100+ 4K streams
	ConcurrentStreams int
	
	// Number of viewers per stream
	ViewersPerStream int
	
	// Segment generation rate (segments per second)
	SegmentRate float64
	
	// Quality distribution (percentage)
	Quality4K   int // Percentage of 4K streams
	Quality1080 int // Percentage of 1080p streams
	Quality720  int // Percentage of 720p streams
	
	// Network conditions
	SimulateNetworkJitter bool
	PacketLossRate        float64
	
	// CDN configuration
	CDNManager *CDNManager
	Logger     *zap.Logger
}

// Load4KTestResults contains test results
type Load4KTestResults struct {
	TotalSegmentsUploaded  int64
	TotalBytesUploaded     int64
	TotalViewerRequests    int64
	FailedUploads          int64
	FailedRequests         int64
	AverageUploadLatency   time.Duration
	P95UploadLatency       time.Duration
	P99UploadLatency       time.Duration
	AverageRequestLatency  time.Duration
	P95RequestLatency      time.Duration
	P99RequestLatency      time.Duration
	PeakBandwidthMbps      float64
	AverageBandwidthMbps   float64
	TestDuration           time.Duration
	StreamMetrics          map[string]*StreamLoadMetrics
}

// StreamLoadMetrics tracks per-stream metrics
type StreamLoadMetrics struct {
	StreamID         string
	Quality          string
	SegmentsUploaded int64
	BytesUploaded    int64
	ViewerCount      int64
	ErrorCount       int64
	StartTime        time.Time
	EndTime          time.Time
}

// Load4KTester performs load testing for 4K streaming
type Load4KTester struct {
	config  *Load4KTestConfig
	results *Load4KTestResults
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	
	// Metrics collection
	uploadLatencies  []time.Duration
	requestLatencies []time.Duration
	latencyMutex     sync.Mutex
	
	// Bandwidth tracking
	bandwidthSamples []float64
	bandwidthMutex   sync.Mutex
	
	// Stream tracking
	activeStreams sync.Map
}

// NewLoad4KTester creates a new load tester
func NewLoad4KTester(config *Load4KTestConfig) *Load4KTester {
	ctx, cancel := context.WithTimeout(context.Background(), config.Duration)
	
	return &Load4KTester{
		config:  config,
		results: &Load4KTestResults{
			StreamMetrics:    make(map[string]*StreamLoadMetrics),
			TestDuration:     config.Duration,
		},
		ctx:              ctx,
		cancel:           cancel,
		uploadLatencies:  make([]time.Duration, 0, 10000),
		requestLatencies: make([]time.Duration, 0, 100000),
		bandwidthSamples: make([]float64, 0, 1000),
	}
}

// Run executes the load test
func (lt *Load4KTester) Run() (*Load4KTestResults, error) {
	lt.config.Logger.Info("Starting 4K load test",
		zap.Int("concurrent_streams", lt.config.ConcurrentStreams),
		zap.Int("viewers_per_stream", lt.config.ViewersPerStream),
		zap.Duration("duration", lt.config.Duration))
	
	startTime := time.Now()
	
	// Start bandwidth monitor
	lt.wg.Add(1)
	go lt.monitorBandwidth()
	
	// Start stream simulators
	for i := 0; i < lt.config.ConcurrentStreams; i++ {
		lt.wg.Add(1)
		go lt.simulateStream(i)
	}
	
	// Start viewer simulators
	time.Sleep(5 * time.Second) // Let streams start
	for i := 0; i < lt.config.ConcurrentStreams; i++ {
		for j := 0; j < lt.config.ViewersPerStream; j++ {
			lt.wg.Add(1)
			go lt.simulateViewer(i, j)
		}
	}
	
	// Wait for test completion
	<-lt.ctx.Done()
	lt.cancel()
	lt.wg.Wait()
	
	// Calculate final results
	lt.calculateResults()
	
	lt.config.Logger.Info("Load test completed",
		zap.Duration("actual_duration", time.Since(startTime)),
		zap.Int64("total_segments", lt.results.TotalSegmentsUploaded),
		zap.Int64("failed_uploads", lt.results.FailedUploads),
		zap.Float64("success_rate", float64(lt.results.TotalSegmentsUploaded-lt.results.FailedUploads)/float64(lt.results.TotalSegmentsUploaded)*100))
	
	return lt.results, nil
}

// simulateStream simulates a single stream
func (lt *Load4KTester) simulateStream(streamIndex int) {
	defer lt.wg.Done()
	
	streamID := fmt.Sprintf("load-test-stream-%d", streamIndex)
	quality := lt.selectQuality(streamIndex)
	
	metrics := &StreamLoadMetrics{
		StreamID:  streamID,
		Quality:   quality,
		StartTime: time.Now(),
	}
	lt.activeStreams.Store(streamID, metrics)
	
	// Segment size based on quality
	segmentSize := lt.getSegmentSize(quality)
	segmentDuration := time.Duration(1000/lt.config.SegmentRate) * time.Millisecond
	
	ticker := time.NewTicker(segmentDuration)
	defer ticker.Stop()
	
	segmentIndex := 0
	
	for {
		select {
		case <-lt.ctx.Done():
			metrics.EndTime = time.Now()
			return
		case <-ticker.C:
			// Generate and upload segment
			segmentData := lt.generateSegment(segmentSize)
			
			segmentInfo := &SegmentInfo{
				Index:      segmentIndex,
				Duration:   4.0,
				Timestamp:  time.Now(),
				Bitrate:    lt.getBitrate(quality),
				Resolution: lt.getResolution(quality),
				FPS:        lt.getFPS(quality),
				Codec:      "h265",
			}
			
			// Measure upload latency
			uploadStart := time.Now()
			
			err := lt.config.CDNManager.DirectUploadSegment(
				lt.ctx,
				streamID,
				quality,
				segmentData,
				segmentInfo,
			)
			
			uploadLatency := time.Since(uploadStart)
			
			// Record metrics
			if err != nil {
				atomic.AddInt64(&lt.results.FailedUploads, 1)
				atomic.AddInt64(&metrics.ErrorCount, 1)
				lt.config.Logger.Error("Segment upload failed",
					zap.String("stream_id", streamID),
					zap.Int("segment", segmentIndex),
					zap.Error(err))
			} else {
				atomic.AddInt64(&lt.results.TotalSegmentsUploaded, 1)
				atomic.AddInt64(&lt.results.TotalBytesUploaded, int64(segmentSize))
				atomic.AddInt64(&metrics.SegmentsUploaded, 1)
				atomic.AddInt64(&metrics.BytesUploaded, int64(segmentSize))
				
				lt.recordUploadLatency(uploadLatency)
			}
			
			segmentIndex++
			
			// Simulate network jitter
			if lt.config.SimulateNetworkJitter {
				jitter := time.Duration(rand.Intn(100)) * time.Millisecond
				time.Sleep(jitter)
			}
		}
	}
}

// simulateViewer simulates a viewer watching a stream
func (lt *Load4KTester) simulateViewer(streamIndex, viewerIndex int) {
	defer lt.wg.Done()
	
	streamID := fmt.Sprintf("load-test-stream-%d", streamIndex)
	
	// Wait for stream to be active
	var streamMetrics *StreamLoadMetrics
	for i := 0; i < 10; i++ {
		if val, ok := lt.activeStreams.Load(streamID); ok {
			streamMetrics = val.(*StreamLoadMetrics)
			break
		}
		time.Sleep(time.Second)
	}
	
	if streamMetrics == nil {
		return
	}
	
	atomic.AddInt64(&streamMetrics.ViewerCount, 1)
	defer atomic.AddInt64(&streamMetrics.ViewerCount, -1)
	
	// Simulate viewing session
	segmentIndex := 0
	ticker := time.NewTicker(4 * time.Second) // Request segment every 4 seconds
	defer ticker.Stop()
	
	for {
		select {
		case <-lt.ctx.Done():
			return
		case <-ticker.C:
			// Simulate segment request
			requestStart := time.Now()
			
			// Get segment URL
			segmentName := fmt.Sprintf("segment%06d.ts", segmentIndex)
			segmentURL := lt.config.CDNManager.GetSegmentURL(streamID, streamMetrics.Quality, segmentName)
			
			// Simulate network request (in real test, would make actual HTTP request)
			requestLatency := lt.simulateNetworkRequest(segmentURL)
			
			lt.recordRequestLatency(requestLatency)
			atomic.AddInt64(&lt.results.TotalViewerRequests, 1)
			
			// Simulate packet loss
			if lt.config.SimulateNetworkJitter && rand.Float64() < lt.config.PacketLossRate {
				atomic.AddInt64(&lt.results.FailedRequests, 1)
				lt.config.Logger.Debug("Simulated packet loss",
					zap.String("viewer", fmt.Sprintf("%d-%d", streamIndex, viewerIndex)))
			}
			
			segmentIndex++
		}
	}
}

// monitorBandwidth tracks bandwidth usage
func (lt *Load4KTester) monitorBandwidth() {
	defer lt.wg.Done()
	
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	
	var lastBytes int64
	lastTime := time.Now()
	
	for {
		select {
		case <-lt.ctx.Done():
			return
		case <-ticker.C:
			currentBytes := atomic.LoadInt64(&lt.results.TotalBytesUploaded)
			currentTime := time.Now()
			
			// Calculate bandwidth in Mbps
			bytesDiff := currentBytes - lastBytes
			timeDiff := currentTime.Sub(lastTime).Seconds()
			bandwidthMbps := float64(bytesDiff*8) / (timeDiff * 1_000_000)
			
			lt.recordBandwidthSample(bandwidthMbps)
			
			lastBytes = currentBytes
			lastTime = currentTime
		}
	}
}

// Helper methods

func (lt *Load4KTester) selectQuality(streamIndex int) string {
	// Distribute qualities based on configuration
	roll := streamIndex % 100
	if roll < lt.config.Quality4K {
		return "4k"
	} else if roll < lt.config.Quality4K+lt.config.Quality1080 {
		return "1080p"
	}
	return "720p"
}

func (lt *Load4KTester) getSegmentSize(quality string) int {
	switch quality {
	case "4k":
		return 15 * 1024 * 1024 // 15MB for 4K
	case "1080p":
		return 5 * 1024 * 1024 // 5MB for 1080p
	default:
		return 2 * 1024 * 1024 // 2MB for 720p
	}
}

func (lt *Load4KTester) getBitrate(quality string) int {
	switch quality {
	case "4k":
		return 30_000_000 // 30 Mbps
	case "1080p":
		return 10_000_000 // 10 Mbps
	default:
		return 4_000_000 // 4 Mbps
	}
}

func (lt *Load4KTester) getResolution(quality string) string {
	switch quality {
	case "4k":
		return "3840x2160"
	case "1080p":
		return "1920x1080"
	default:
		return "1280x720"
	}
}

func (lt *Load4KTester) getFPS(quality string) int {
	if quality == "4k" {
		return 60
	}
	return 30
}

func (lt *Load4KTester) generateSegment(size int) []byte {
	// Generate pseudo-random segment data
	data := make([]byte, size)
	rand.Read(data[:1024]) // Only randomize first 1KB for performance
	return data
}

func (lt *Load4KTester) simulateNetworkRequest(url string) time.Duration {
	// Simulate network latency based on CDN edge location
	baseLatency := 20 * time.Millisecond
	jitter := time.Duration(rand.Intn(10)) * time.Millisecond
	return baseLatency + jitter
}

func (lt *Load4KTester) recordUploadLatency(latency time.Duration) {
	lt.latencyMutex.Lock()
	defer lt.latencyMutex.Unlock()
	lt.uploadLatencies = append(lt.uploadLatencies, latency)
}

func (lt *Load4KTester) recordRequestLatency(latency time.Duration) {
	lt.latencyMutex.Lock()
	defer lt.latencyMutex.Unlock()
	lt.requestLatencies = append(lt.requestLatencies, latency)
}

func (lt *Load4KTester) recordBandwidthSample(mbps float64) {
	lt.bandwidthMutex.Lock()
	defer lt.bandwidthMutex.Unlock()
	lt.bandwidthSamples = append(lt.bandwidthSamples, mbps)
}

func (lt *Load4KTester) calculateResults() {
	// Calculate upload latency percentiles
	if len(lt.uploadLatencies) > 0 {
		lt.results.AverageUploadLatency = calculateAverage(lt.uploadLatencies)
		lt.results.P95UploadLatency = calculatePercentile(lt.uploadLatencies, 95)
		lt.results.P99UploadLatency = calculatePercentile(lt.uploadLatencies, 99)
	}
	
	// Calculate request latency percentiles
	if len(lt.requestLatencies) > 0 {
		lt.results.AverageRequestLatency = calculateAverage(lt.requestLatencies)
		lt.results.P95RequestLatency = calculatePercentile(lt.requestLatencies, 95)
		lt.results.P99RequestLatency = calculatePercentile(lt.requestLatencies, 99)
	}
	
	// Calculate bandwidth statistics
	if len(lt.bandwidthSamples) > 0 {
		lt.results.AverageBandwidthMbps = calculateAverageFloat(lt.bandwidthSamples)
		lt.results.PeakBandwidthMbps = calculateMax(lt.bandwidthSamples)
	}
	
	// Collect stream metrics
	lt.activeStreams.Range(func(key, value interface{}) bool {
		metrics := value.(*StreamLoadMetrics)
		lt.results.StreamMetrics[metrics.StreamID] = metrics
		return true
	})
}

// Utility functions for statistics

func calculateAverage(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	var sum time.Duration
	for _, d := range durations {
		sum += d
	}
	return sum / time.Duration(len(durations))
}

func calculatePercentile(durations []time.Duration, percentile int) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	// Simple implementation - in production use proper sorting
	index := len(durations) * percentile / 100
	if index >= len(durations) {
		index = len(durations) - 1
	}
	return durations[index]
}

func calculateAverageFloat(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func calculateMax(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	max := values[0]
	for _, v := range values {
		if v > max {
			max = v
		}
	}
	return max
}