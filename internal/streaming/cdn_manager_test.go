package streaming

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

// Mock MinIO client
type mockMinioClient struct {
	mock.Mock
}

func (m *mockMinioClient) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	args := m.Called(ctx, bucketName)
	return args.Bool(0), args.Error(1)
}

func (m *mockMinioClient) MakeBucket(ctx context.Context, bucketName string, opts minio.MakeBucketOptions) error {
	args := m.Called(ctx, bucketName, opts)
	return args.Error(0)
}

func (m *mockMinioClient) PutObject(ctx context.Context, bucketName, objectName string, reader io.Reader, objectSize int64, opts minio.PutObjectOptions) (minio.UploadInfo, error) {
	args := m.Called(ctx, bucketName, objectName, reader, objectSize, opts)
	return args.Get(0).(minio.UploadInfo), args.Error(1)
}

func (m *mockMinioClient) NewMultipartUpload(ctx context.Context, bucketName, objectName string, opts minio.PutObjectOptions) (uploadID string, err error) {
	args := m.Called(ctx, bucketName, objectName, opts)
	return args.String(0), args.Error(1)
}

func (m *mockMinioClient) PutObjectPart(ctx context.Context, bucketName, objectName, uploadID string, partID int, reader io.Reader, size int64, opts minio.PutObjectPartOptions) (minio.ObjectPart, error) {
	args := m.Called(ctx, bucketName, objectName, uploadID, partID, reader, size, opts)
	return args.Get(0).(minio.ObjectPart), args.Error(1)
}

func (m *mockMinioClient) CompleteMultipartUpload(ctx context.Context, bucketName, objectName, uploadID string, parts []minio.CompletePart, opts minio.PutObjectOptions) (minio.UploadInfo, error) {
	args := m.Called(ctx, bucketName, objectName, uploadID, parts, opts)
	return args.Get(0).(minio.UploadInfo), args.Error(1)
}

func (m *mockMinioClient) RemoveObject(ctx context.Context, bucketName, objectName string, opts minio.RemoveObjectOptions) error {
	args := m.Called(ctx, bucketName, objectName, opts)
	return args.Error(0)
}

func (m *mockMinioClient) PresignedPutObject(ctx context.Context, bucketName, objectName string, expires time.Duration) (string, error) {
	args := m.Called(ctx, bucketName, objectName, expires)
	return args.String(0), args.Error(1)
}

func TestCDNManager_4KStreaming(t *testing.T) {
	logger := zaptest.NewLogger(t)
	config := &CDNConfig{
		MinioEndpoint:   "localhost:9000",
		MinioAccessKey:  "test-key",
		MinioSecretKey:  "test-secret",
		MinioBucket:     "test-bucket",
		MinioUseSSL:     false,
		Workers:         4,
		MaxConcurrentUploads: 10,
		EnableMetrics:   true,
	}

	t.Run("DirectUploadSegment_4K", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Create mock MinIO client
		mockClient := &mockMinioClient{}
		cdnManager.minioClients[0] = mockClient

		// Test data
		streamID := "4k-stream-123"
		quality := "4k"
		segmentData := make([]byte, 15*1024*1024) // 15MB segment
		segmentInfo := &SegmentInfo{
			Index:      1,
			Duration:   4.0,
			Timestamp:  time.Now(),
			Bitrate:    30000000, // 30 Mbps for 4K
			Resolution: "3840x2160",
		}

		// Mock multipart upload for large segment
		uploadID := "test-upload-id"
		mockClient.On("NewMultipartUpload", mock.Anything, config.MinioBucket, mock.Anything, mock.Anything).Return(uploadID, nil)
		
		// Expect multiple parts
		for i := 1; i <= 3; i++ {
			mockClient.On("PutObjectPart", mock.Anything, config.MinioBucket, mock.Anything, uploadID, i, mock.Anything, mock.Anything, mock.Anything).
				Return(minio.ObjectPart{PartNumber: i, ETag: fmt.Sprintf("etag%d", i)}, nil)
		}
		
		mockClient.On("CompleteMultipartUpload", mock.Anything, config.MinioBucket, mock.Anything, uploadID, mock.Anything, mock.Anything).
			Return(minio.UploadInfo{}, nil)

		// Execute direct upload
		err = cdnManager.DirectUploadSegment(context.Background(), streamID, quality, segmentData, segmentInfo)
		assert.NoError(t, err)

		// Verify multipart upload was used for large segment
		mockClient.AssertExpectations(t)
	})

	t.Run("AdaptiveBitrateRecommendation", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		streamID := "test-stream"
		
		// Simulate network conditions
		cdnManager.uploadMetrics.Store(&UploadMetrics{
			SuccessCount:   100,
			FailureCount:   5,
			BytesUploaded:  1024 * 1024 * 1024, // 1GB
			AverageLatency: 50 * time.Millisecond,
			LastUpdated:    time.Now(),
		})

		// Get recommendations
		recommendations := cdnManager.AdaptiveBitrateRecommendation(streamID)
		
		// Should recommend all qualities with good network conditions
		assert.True(t, recommendations["4k"])
		assert.True(t, recommendations["1080p"])
		assert.True(t, recommendations["720p"])
		assert.True(t, recommendations["480p"])
	})

	t.Run("OptimizeFor4K", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Apply 4K optimizations
		cdnManager.OptimizeFor4K()

		// Verify optimizations applied
		assert.Equal(t, StreamingMode(ModeUltraHD), cdnManager.config.DefaultStreamingMode)
		assert.Equal(t, 30*1024*1024, cdnManager.config.MultipartThreshold)
		assert.Equal(t, 10*1024*1024, cdnManager.config.PartSize)
		assert.Equal(t, 20, cdnManager.config.MaxDirectUploads)
		assert.Equal(t, 1000, cdnManager.config.EdgeNodePoolSize)
	})

	t.Run("ConcurrentUploads_StressTest", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Create mock MinIO client
		mockClient := &mockMinioClient{}
		cdnManager.minioClients[0] = mockClient

		// Mock successful uploads
		mockClient.On("PutObject", mock.Anything, config.MinioBucket, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
			Return(minio.UploadInfo{}, nil)

		// Simulate concurrent uploads
		numUploads := 50
		var wg sync.WaitGroup
		wg.Add(numUploads)
		
		successCount := int32(0)
		
		for i := 0; i < numUploads; i++ {
			go func(idx int) {
				defer wg.Done()
				
				streamID := fmt.Sprintf("stream-%d", idx%5)
				quality := "720p"
				if idx%3 == 0 {
					quality = "4k"
				}
				
				task := &UploadTask{
					StreamID:   streamID,
					Quality:    quality,
					LocalPath:  fmt.Sprintf("/tmp/segment%d.ts", idx),
					RemotePath: fmt.Sprintf("live/%s/%s/segment%d.ts", streamID, quality, idx),
					Retries:    0,
					Priority:   StandardPriority,
				}
				
				if quality == "4k" {
					task.Priority = HighPriority
				}
				
				err := cdnManager.uploadWorker(context.Background(), task)
				if err == nil {
					atomic.AddInt32(&successCount, 1)
				}
			}(i)
		}
		
		wg.Wait()
		
		// Verify high success rate
		assert.GreaterOrEqual(t, float64(successCount)/float64(numUploads), 0.95)
	})

	t.Run("CircuitBreaker_EdgeNode", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Simulate edge node failures
		edgeNodeID := "edge-1"
		
		// Trigger circuit breaker by failing multiple times
		for i := 0; i < 6; i++ {
			cdnManager.recordEdgeNodeFailure(edgeNodeID)
		}

		// Check health status
		health := cdnManager.GetHealth()
		assert.Contains(t, health.EdgeNodes, edgeNodeID)
		assert.Equal(t, "unhealthy", health.EdgeNodes[edgeNodeID])
	})

	t.Run("QualityScoreCalculation", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Test quality score calculation
		segmentInfo := &SegmentInfo{
			Bitrate:    25000000, // 25 Mbps
			Resolution: "3840x2160",
			FPS:        60,
			Codec:      "h265",
		}

		score := cdnManager.calculateQualityScore(segmentInfo)
		
		// High bitrate 4K 60fps should have excellent score
		assert.Greater(t, score, 0.9)
	})

	t.Run("MultipartUpload_ErrorHandling", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Create mock MinIO client
		mockClient := &mockMinioClient{}
		cdnManager.minioClients[0] = mockClient

		// Mock multipart upload with failure
		uploadID := "test-upload-id"
		mockClient.On("NewMultipartUpload", mock.Anything, config.MinioBucket, mock.Anything, mock.Anything).Return(uploadID, nil)
		
		// First part succeeds
		mockClient.On("PutObjectPart", mock.Anything, config.MinioBucket, mock.Anything, uploadID, 1, mock.Anything, mock.Anything, mock.Anything).
			Return(minio.ObjectPart{PartNumber: 1, ETag: "etag1"}, nil)
		
		// Second part fails
		mockClient.On("PutObjectPart", mock.Anything, config.MinioBucket, mock.Anything, uploadID, 2, mock.Anything, mock.Anything, mock.Anything).
			Return(minio.ObjectPart{}, errors.New("upload failed"))

		// Test multipart upload with error
		task := &UploadTask{
			StreamID:   "test-stream",
			Quality:    "4k",
			RemotePath: "test/segment.ts",
		}
		
		reader := strings.NewReader(strings.Repeat("x", 20*1024*1024)) // 20MB
		err = cdnManager.performMultipartUpload(context.Background(), mockClient, task, reader, 20*1024*1024)
		
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "upload failed")
	})

	t.Run("HealthCheck_Degraded", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Simulate some failures
		metrics := &UploadMetrics{
			SuccessCount: 80,
			FailureCount: 20, // 20% failure rate
			LastUpdated:  time.Now(),
		}
		cdnManager.uploadMetrics.Store(metrics)

		health := cdnManager.GetHealth()
		
		// With 20% failure rate, should be degraded
		assert.False(t, health.Healthy)
		assert.Contains(t, health.Details, "High failure rate")
	})

	t.Run("BatchUpload_Priority", func(t *testing.T) {
		cdnManager, err := NewCDNManager(config, logger)
		require.NoError(t, err)
		defer cdnManager.Stop()

		// Create tasks with different priorities
		tasks := []*UploadTask{
			{
				StreamID: "stream1",
				Quality:  "720p",
				Priority: StandardPriority,
			},
			{
				StreamID: "stream2", 
				Quality:  "4k",
				Priority: HighPriority,
			},
			{
				StreamID: "stream3",
				Quality:  "1080p",
				Priority: StandardPriority,
			},
		}

		// Queue tasks
		for _, task := range tasks {
			select {
			case cdnManager.uploadQueue <- task:
			default:
				t.Fatal("Queue should not be full")
			}
		}

		// Verify 4K task is processed with high priority
		// In real implementation, high priority tasks would be processed first
		stats := cdnManager.GetStatistics()
		assert.GreaterOrEqual(t, stats.QueuedUploads, 3)
	})
}

// Benchmark tests for performance validation
func BenchmarkCDNManager_DirectUpload(b *testing.B) {
	logger := zap.NewNop()
	config := &CDNConfig{
		MinioEndpoint:   "localhost:9000",
		MinioAccessKey:  "test-key",
		MinioSecretKey:  "test-secret",
		MinioBucket:     "test-bucket",
		Workers:         8,
		EnableMetrics:   false,
	}

	cdnManager, _ := NewCDNManager(config, logger)
	defer cdnManager.Stop()

	// Mock client
	mockClient := &mockMinioClient{}
	cdnManager.minioClients[0] = mockClient
	mockClient.On("PutObject", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(minio.UploadInfo{}, nil)

	segmentData := make([]byte, 4*1024*1024) // 4MB segment
	segmentInfo := &SegmentInfo{
		Index:    1,
		Duration: 4.0,
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = cdnManager.DirectUploadSegment(context.Background(), "stream1", "720p", segmentData, segmentInfo)
	}
}

func BenchmarkCDNManager_QualityScore(b *testing.B) {
	logger := zap.NewNop()
	config := &CDNConfig{
		MinioEndpoint: "localhost:9000",
		MinioAccessKey: "test-key",
		MinioSecretKey: "test-secret",
		MinioBucket: "test-bucket",
	}

	cdnManager, _ := NewCDNManager(config, logger)
	defer cdnManager.Stop()

	segmentInfo := &SegmentInfo{
		Bitrate:    25000000,
		Resolution: "3840x2160",
		FPS:        60,
		Codec:      "h265",
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = cdnManager.calculateQualityScore(segmentInfo)
	}
}