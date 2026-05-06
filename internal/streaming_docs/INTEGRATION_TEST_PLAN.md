# MinIO + Cloudflare CDN Integration Test Plan

## Test Environment Setup

### Prerequisites
- MinIO cluster deployed (minimum 4 nodes)
- Cloudflare account with Stream Delivery enabled
- Test streaming server with CDN manager configured
- Test video sources (1080p and 4K)
- Load testing tools configured

## Test Scenarios

### 1. Basic Connectivity Tests

#### 1.1 MinIO Connection Test
```bash
# Test MinIO connectivity
mc alias set test-minio https://minio.example.com:9000 $MINIO_ACCESS_KEY $MINIO_SECRET_KEY

# Verify bucket exists
mc ls test-minio/streaming

# Test upload
echo "test" | mc pipe test-minio/streaming/test.txt

# Expected: Successful connection and upload
```

#### 1.2 Cloudflare CDN Test
```bash
# Test CDN endpoint
curl -I https://cdn.example.com/test.txt

# Verify headers
# Expected headers:
# - cf-cache-status: HIT (after second request)
# - x-served-by: cloudflare
```

### 2. Streaming Upload Tests

#### 2.1 Standard Quality Upload
```go
func TestStandardQualityUpload(t *testing.T) {
    // Upload 720p segment
    err := cdnManager.UploadSegment("test-stream-1", "720p", "/tmp/test_720p.ts", nil)
    assert.NoError(t, err)
    
    // Verify in MinIO
    exists := verifyMinIOObject("streaming/live/test-stream-1/720p/test_720p.ts")
    assert.True(t, exists)
    
    // Verify CDN access
    resp := httpGet("https://cdn.example.com/live/test-stream-1/720p/test_720p.ts")
    assert.Equal(t, 200, resp.StatusCode)
}
```

#### 2.2 4K Multipart Upload Test
```go
func Test4KMultipartUpload(t *testing.T) {
    // Create 20MB test segment
    largeSegment := generateTestSegment(20 * 1024 * 1024)
    
    // Upload with multipart
    start := time.Now()
    err := cdnManager.DirectUploadSegment(
        context.Background(),
        "test-stream-4k",
        "4k",
        largeSegment,
        &SegmentInfo{
            Index: 1,
            Duration: 4.0,
            Bitrate: 30000000,
            Resolution: "3840x2160",
        },
    )
    uploadDuration := time.Since(start)
    
    assert.NoError(t, err)
    assert.Less(t, uploadDuration, 5*time.Second, "Upload took too long")
    
    // Verify multipart was used
    assert.True(t, cdnManager.metrics.multipartUploadsUsed > 0)
}
```

### 3. CDN Performance Tests

#### 3.1 Cache Hit Ratio Test
```bash
#!/bin/bash
# Test cache effectiveness

SEGMENT_URL="https://cdn.example.com/live/test-stream/720p/segment001.ts"

# First request (MISS expected)
CACHE_STATUS_1=$(curl -sI "$SEGMENT_URL" | grep -i "cf-cache-status" | awk '{print $2}')
echo "First request: $CACHE_STATUS_1"

# Wait for propagation
sleep 2

# Second request (HIT expected)
CACHE_STATUS_2=$(curl -sI "$SEGMENT_URL" | grep -i "cf-cache-status" | awk '{print $2}')
echo "Second request: $CACHE_STATUS_2"

# Multiple requests from different regions
for i in {1..10}; do
    CACHE_STATUS=$(curl -sI "$SEGMENT_URL" | grep -i "cf-cache-status" | awk '{print $2}')
    echo "Request $i: $CACHE_STATUS"
done

# Expected: >90% cache hits after initial miss
```

#### 3.2 Latency Measurement
```go
func TestCDNLatency(t *testing.T) {
    latencies := make([]time.Duration, 100)
    
    for i := 0; i < 100; i++ {
        start := time.Now()
        resp, err := http.Get("https://cdn.example.com/live/test/720p/segment.ts")
        latency := time.Since(start)
        
        require.NoError(t, err)
        require.Equal(t, 200, resp.StatusCode)
        resp.Body.Close()
        
        latencies[i] = latency
    }
    
    // Calculate percentiles
    p50 := percentile(latencies, 50)
    p95 := percentile(latencies, 95)
    p99 := percentile(latencies, 99)
    
    t.Logf("Latency P50: %v, P95: %v, P99: %v", p50, p95, p99)
    
    // Assert SLOs
    assert.Less(t, p50, 50*time.Millisecond, "P50 latency too high")
    assert.Less(t, p95, 100*time.Millisecond, "P95 latency too high")
    assert.Less(t, p99, 200*time.Millisecond, "P99 latency too high")
}
```

### 4. Failure Scenario Tests

#### 4.1 MinIO Node Failure
```bash
# Simulate MinIO node failure
docker stop minio-node-2

# Test upload resilience
for i in {1..10}; do
    ./upload-test-segment.sh "failure-test-$i"
    echo "Upload $i: $?"
done

# Expected: All uploads succeed via remaining nodes
# Restore node
docker start minio-node-2
```

#### 4.2 CDN Purge Test
```go
func TestCDNPurge(t *testing.T) {
    // Upload segment
    segmentPath := "live/test/purge/segment.ts"
    err := uploadTestSegment(segmentPath)
    require.NoError(t, err)
    
    // Verify cached
    url := fmt.Sprintf("https://cdn.example.com/%s", segmentPath)
    resp1 := httpGet(url)
    assert.Equal(t, "HIT", resp1.Header.Get("CF-Cache-Status"))
    
    // Purge cache
    err = cdnManager.PurgeCache(context.Background(), []string{url})
    require.NoError(t, err)
    
    // Wait for purge propagation
    time.Sleep(5 * time.Second)
    
    // Verify purged
    resp2 := httpGet(url)
    assert.Equal(t, "MISS", resp2.Header.Get("CF-Cache-Status"))
}
```

### 5. Load Tests

#### 5.1 Concurrent Upload Stress Test
```go
func TestConcurrentUploads(t *testing.T) {
    var wg sync.WaitGroup
    errors := make(chan error, 100)
    
    // Upload 100 segments concurrently
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(idx int) {
            defer wg.Done()
            
            streamID := fmt.Sprintf("load-test-%d", idx%10)
            quality := "720p"
            if idx%3 == 0 {
                quality = "4k"
            }
            
            err := cdnManager.UploadSegment(
                streamID,
                quality,
                fmt.Sprintf("/tmp/segment_%d.ts", idx),
                nil,
            )
            if err != nil {
                errors <- err
            }
        }(i)
    }
    
    wg.Wait()
    close(errors)
    
    // Check error rate
    errorCount := len(errors)
    successRate := float64(100-errorCount) / 100.0
    
    t.Logf("Success rate: %.2f%%", successRate*100)
    assert.Greater(t, successRate, 0.98, "Success rate below 98%")
}
```

#### 5.2 4K Streaming Load Test
```bash
#!/bin/bash
# Run 4K load test

./load-test-4k \
    --concurrent-streams 20 \
    --viewers-per-stream 50 \
    --duration 10m \
    --quality-distribution "4k:30,1080p:50,720p:20" \
    --segment-rate 0.25 \
    --network-jitter \
    --packet-loss 0.001

# Expected metrics:
# - Upload success rate > 99.5%
# - P99 upload latency < 3s
# - Average bandwidth < 80% capacity
# - No circuit breakers triggered
```

### 6. End-to-End Tests

#### 6.1 Complete Streaming Workflow
```go
func TestCompleteStreamingWorkflow(t *testing.T) {
    streamID := "e2e-test-stream"
    
    // 1. Start stream
    stream := startTestStream(streamID)
    defer stream.Stop()
    
    // 2. Upload segments continuously
    go func() {
        for i := 0; i < 30; i++ {
            err := uploadSegment(streamID, "720p", i)
            assert.NoError(t, err)
            time.Sleep(4 * time.Second)
        }
    }()
    
    // 3. Simulate viewers
    viewers := startViewers(streamID, 10)
    defer viewers.Stop()
    
    // 4. Monitor metrics
    time.Sleep(2 * time.Minute)
    
    metrics := collectMetrics()
    
    // 5. Verify SLOs
    assert.Greater(t, metrics.UploadSuccessRate, 0.995)
    assert.Less(t, metrics.ViewerBufferingRate, 0.01)
    assert.Greater(t, metrics.CDNCacheHitRate, 0.95)
}
```

#### 6.2 Quality Switching Test
```javascript
// Player-side test for adaptive bitrate
async function testQualitySwitching() {
    const player = new StreamPlayer('test-player');
    
    // Start with 480p
    await player.load('https://cdn.example.com/live/test/manifest.m3u8');
    await player.play();
    
    // Simulate bandwidth changes
    const scenarios = [
        { bandwidth: 2000000, expectedQuality: '480p' },
        { bandwidth: 5000000, expectedQuality: '720p' },
        { bandwidth: 15000000, expectedQuality: '1080p' },
        { bandwidth: 30000000, expectedQuality: '4k' },
        { bandwidth: 3000000, expectedQuality: '720p' }, // Downgrade
    ];
    
    for (const scenario of scenarios) {
        player.simulateBandwidth(scenario.bandwidth);
        await sleep(10000); // Wait for adaptation
        
        const currentQuality = player.getCurrentQuality();
        console.assert(currentQuality === scenario.expectedQuality,
            `Expected ${scenario.expectedQuality}, got ${currentQuality}`);
    }
}
```

### 7. Security Tests

#### 7.1 Access Control Test
```bash
# Test unauthorized access
curl -I https://cdn.example.com/live/private-stream/720p/segment.ts

# Expected: 403 Forbidden

# Test with valid token
TOKEN=$(generate-stream-token "private-stream")
curl -I "https://cdn.example.com/live/private-stream/720p/segment.ts?token=$TOKEN"

# Expected: 200 OK
```

#### 7.2 Rate Limiting Test
```go
func TestRateLimiting(t *testing.T) {
    // Attempt rapid uploads from single source
    for i := 0; i < 200; i++ {
        err := cdnManager.UploadSegment("spam-test", "720p", fmt.Sprintf("spam_%d.ts", i), nil)
        
        if i < 100 {
            assert.NoError(t, err, "Should allow first 100 uploads")
        } else {
            assert.Error(t, err, "Should rate limit after 100 uploads")
            assert.Contains(t, err.Error(), "rate limit exceeded")
        }
    }
}
```

## Test Execution Plan

### Phase 1: Infrastructure Validation (Day 1)
- [ ] MinIO connectivity tests
- [ ] Cloudflare CDN configuration
- [ ] Basic upload/download tests
- [ ] Cache behavior validation

### Phase 2: Performance Testing (Day 2)
- [ ] Standard quality streaming tests
- [ ] 4K streaming tests with multipart
- [ ] Latency measurements
- [ ] Concurrent upload tests

### Phase 3: Reliability Testing (Day 3)
- [ ] Failure scenario tests
- [ ] Circuit breaker validation
- [ ] Automatic retry mechanisms
- [ ] Edge node failover

### Phase 4: Load Testing (Day 4-5)
- [ ] Gradual load increase
- [ ] Sustained load test (24 hours)
- [ ] Peak load simulation
- [ ] 4K streaming at scale

### Phase 5: Security & Monitoring (Day 6)
- [ ] Access control validation
- [ ] Rate limiting tests
- [ ] Metrics collection verification
- [ ] Alert triggering tests

## Success Criteria

### Functional Requirements
- ✓ All uploads succeed to MinIO
- ✓ Content accessible via Cloudflare CDN
- ✓ Multipart uploads work for large segments
- ✓ Cache purging functions correctly

### Performance Requirements
- ✓ 99.5% upload success rate under load
- ✓ P99 upload latency < 3 seconds
- ✓ P95 CDN latency < 100ms
- ✓ Support 100+ concurrent 4K streams

### Reliability Requirements
- ✓ Automatic failover on node failure
- ✓ Circuit breakers prevent cascade failures
- ✓ 99.9% availability during test period

### Security Requirements
- ✓ Access control enforced
- ✓ Rate limiting prevents abuse
- ✓ No unauthorized access to content

## Test Report Template

```markdown
# MinIO + Cloudflare Integration Test Report

**Test Period**: [Start Date] - [End Date]
**Environment**: [Production/Staging]
**Version**: [CDN Manager Version]

## Executive Summary
[Brief summary of test results]

## Test Results

### Functional Tests
| Test Case | Status | Notes |
|-----------|--------|-------|
| MinIO Connectivity | PASS/FAIL | |
| CDN Configuration | PASS/FAIL | |
| ... | | |

### Performance Metrics
| Metric | Target | Actual | Status |
|--------|--------|--------|--------|
| Upload Success Rate | 99.5% | X% | PASS/FAIL |
| P99 Upload Latency | <3s | Xs | PASS/FAIL |
| ... | | | |

### Issues Discovered
1. [Issue description, severity, resolution]
2. ...

### Recommendations
1. [Optimization or configuration changes needed]
2. ...

## Conclusion
[Overall assessment and production readiness]
```