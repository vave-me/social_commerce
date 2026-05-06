# MinIO + Cloudflare CDN Deployment Guide

This guide explains how to deploy the streaming infrastructure using MinIO for storage and Cloudflare as the CDN provider.

## Architecture Overview

```
┌─────────────┐     ┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│   Stream    │────▶│  Streaming  │────▶│    MinIO     │────▶│ Cloudflare  │
│   Source    │     │   Server    │     │   Storage    │     │     CDN     │
└─────────────┘     └─────────────┘     └──────────────┘     └─────────────┘
                           │                     │                     │
                           ▼                     ▼                     ▼
                    ┌─────────────┐     ┌──────────────┐     ┌─────────────┐
                    │ Transcoding │     │   Segments   │     │   Viewers   │
                    │   FFmpeg    │     │   Storage    │     │   Access    │
                    └─────────────┘     └──────────────┘     └─────────────┘
```

## Prerequisites

1. **MinIO Server**
   - Self-hosted MinIO instance running
   - Access credentials (Access Key & Secret Key)
   - Bucket created for streaming content

2. **Cloudflare Account**
   - Zone configured for your domain
   - API Token with Zone:Edit permissions
   - Custom subdomain for CDN (e.g., cdn.example.com)

## Configuration

### Environment Variables

```bash
# MinIO Storage Configuration
MINIO_ENDPOINT=minio.example.com:9000
MINIO_ACCESS_KEY_ID=your-minio-access-key
MINIO_SECRET_ACCESS_KEY=REDACTED
MINIO_BUCKET=streaming
MINIO_USE_SSL=true

# Cloudflare CDN Configuration (Optional)
CLOUDFLARE_ACCOUNT_ID=your-account-id
CLOUDFLARE_API_TOKEN=REDACTED
CLOUDFLARE_ZONE_ID=your-zone-id
CLOUDFLARE_CDN_DOMAIN=cdn.example.com

# CDN Sync Configuration
ENABLE_CDN_SYNC=true
CDN_UPLOAD_WORKERS=4

# Streaming Configuration
STREAMING_INGEST_PORT=1935
STREAMING_HTTP_PORT=8080
STREAMING_STORAGE_PATH=/var/lib/streaming
```

## MinIO Setup

### 1. Create Bucket

```bash
# Using MinIO client (mc)
mc alias set myminio https://minio.example.com:9000 $MINIO_ACCESS_KEY_ID $MINIO_SECRET_ACCESS_KEY
mc mb myminio/streaming
```

### 2. Set Bucket Policy for Public Read (if using direct access)

```bash
mc anonymous set download myminio/streaming/live/*
```

### 3. Configure CORS (if needed)

```json
{
  "Rules": [{
    "AllowedOrigins": ["*"],
    "AllowedMethods": ["GET", "HEAD"],
    "AllowedHeaders": ["*"],
    "ExposeHeaders": ["ETag"],
    "MaxAgeSeconds": 3000
  }]
}
```

## Cloudflare Setup

### 1. Create CNAME Record

Point your CDN subdomain to MinIO:
```
Type: CNAME
Name: cdn
Target: minio.example.com
Proxy: Enabled (Orange Cloud)
```

### 2. Configure Page Rules

Create a page rule for streaming content:
```
URL Pattern: cdn.example.com/live/*
Settings:
- Cache Level: Cache Everything
- Edge Cache TTL: 1 hour
- Browser Cache TTL: 5 minutes
```

### 3. Configure Cache Key

For HLS/DASH streaming, configure cache key to include query strings:
```
Cache Key: ${scheme}://${hostname}${uri}${query_string}
```

## Deployment Steps

### 1. Start MinIO (if using Docker)

```yaml
minio:
  image: minio/minio:latest
  container_name: minio
  environment:
    MINIO_ROOT_USER: ${MINIO_ROOT_USER}
    MINIO_ROOT_PASSWORD: REDACTED
  command:
    - "server"
    - "/data"
    - "--console-address"
    - ":9001"
  ports:
    - "9000:9000"
    - "9001:9001"
  volumes:
    - "minio-data:/data"
```

### 2. Start Streaming Service

```bash
# Build and run the streams service
make build-streams
./streams
```

### 3. Verify Setup

```bash
# Test MinIO connectivity
curl -I https://minio.example.com:9000/minio/health/live

# Test CDN endpoint (after content is uploaded)
curl -I https://cdn.example.com/live/test-stream/720p/index.m3u8
```

## Usage

### Publishing a Stream

1. Get stream credentials from the streams service
2. Configure your encoder (OBS, FFmpeg, etc.):
   ```
   RTMP URL: rtmp://your-server:1935/live
   Stream Key: your-stream-key
   ```

3. Start streaming

### Accessing Streams

Viewers access streams through the CDN URL:
```
HLS: https://cdn.example.com/live/{stream-id}/{quality}/index.m3u8
DASH: https://cdn.example.com/live/{stream-id}/manifest.mpd
```

## Monitoring

### MinIO Metrics

Access MinIO console at: https://minio.example.com:9001

### Cloudflare Analytics

Monitor CDN performance in Cloudflare dashboard:
- Cache hit ratio
- Bandwidth usage
- Request count
- Origin response time

### Application Metrics

The CDN manager exposes Prometheus metrics:
```
# Upload metrics
cdn_uploads_total{status="success|failed"}
cdn_upload_duration_seconds{quality="720p"}
cdn_bytes_uploaded_total

# Health metrics
cdn_health_status{component="minio|cdn"}
cdn_circuit_breaker_state
```

## Troubleshooting

### MinIO Connection Issues

1. Check network connectivity:
   ```bash
   telnet minio.example.com 9000
   ```

2. Verify credentials:
   ```bash
   mc config host add test https://minio.example.com:9000 $MINIO_ACCESS_KEY_ID $MINIO_SECRET_ACCESS_KEY
   mc ls test/
   ```

### CDN Cache Issues

1. Purge specific files:
   ```bash
   curl -X POST "https://api.cloudflare.com/client/v4/zones/{zone-id}/purge_cache" \
     -H "Authorization: Bearer {api-token}" \
     -H "Content-Type: application/json" \
     --data '{"files":["https://cdn.example.com/live/stream-id/720p/index.m3u8"]}'
   ```

2. Check cache headers:
   ```bash
   curl -I https://cdn.example.com/live/stream-id/720p/segment.ts
   ```

### Performance Tuning

1. **MinIO Performance**
   - Use SSD storage for MinIO data
   - Configure multiple MinIO nodes for high availability
   - Tune Linux kernel parameters for network performance

2. **CDN Optimization**
   - Enable Argo Smart Routing for better performance
   - Configure custom cache keys for streaming segments
   - Use Cloudflare Workers for advanced routing logic

## Security Considerations

1. **Access Control**
   - Use presigned URLs for private content
   - Implement token-based authentication for streams
   - Configure IP whitelisting if needed

2. **Encryption**
   - Enable TLS for MinIO connections
   - Use Cloudflare SSL/TLS encryption modes
   - Consider HLS encryption for premium content

3. **Rate Limiting**
   - Configure Cloudflare rate limiting rules
   - Implement application-level rate limiting
   - Monitor for abuse patterns

## Cost Optimization

1. **Storage Costs**
   - Implement automatic segment cleanup
   - Use lifecycle policies in MinIO
   - Archive old streams to cold storage

2. **CDN Costs**
   - Monitor bandwidth usage
   - Optimize cache TTLs
   - Use Cloudflare's bandwidth alliance if applicable

## Maintenance

### Regular Tasks

1. **Daily**
   - Monitor disk usage on MinIO
   - Check error rates in logs
   - Verify stream health

2. **Weekly**
   - Review CDN analytics
   - Clean up old segments
   - Update security patches

3. **Monthly**
   - Analyze cost trends
   - Review and optimize cache rules
   - Performance benchmarking