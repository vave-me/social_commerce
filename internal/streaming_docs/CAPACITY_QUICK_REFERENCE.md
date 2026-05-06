# 4K Streaming Capacity Quick Reference

## Capacity per Server Type

### Without Hardware Acceleration
| Server Specs | 4K Streams | 1080p Streams | 720p Streams |
|--------------|------------|---------------|--------------|
| 16 cores, 64GB RAM | 2 | 8 | 16 |
| 32 cores, 128GB RAM | 4 | 16 | 32 |
| 64 cores, 256GB RAM | 8 | 32 | 64 |

### With GPU Acceleration
| Server Specs | GPU | 4K Streams | 1080p Streams | 720p Streams |
|--------------|-----|------------|---------------|--------------|
| 16 cores, 64GB RAM | 1x T4 | 4 | 16 | 32 |
| 32 cores, 128GB RAM | 2x T4 | 8 | 32 | 64 |
| 32 cores, 128GB RAM | 2x A40 | 12 | 48 | 96 |
| 64 cores, 256GB RAM | 4x A40 | 24 | 96 | 192 |

## Infrastructure Requirements by Scale

### Small Scale (Up to 20 4K streams)
```
- Servers needed: 4-6
- Configuration:
  - 2x Ingest servers (32 cores each)
  - 2x Transcode servers (with GPUs)
  - 2x Storage servers (MinIO)
- Monthly cost: ~$15,000-20,000
```

### Medium Scale (20-50 4K streams)
```
- Servers needed: 8-12
- Configuration:
  - 3x Ingest servers
  - 5x Transcode servers (with GPUs)
  - 4x Storage servers (MinIO cluster)
- Monthly cost: ~$30,000-40,000
```

### Large Scale (100+ 4K streams)
```
- Servers needed: 20-30
- Configuration:
  - 4x Load balancers
  - 4x Ingest servers
  - 12-16x Transcode servers (with GPUs)
  - 8x Storage servers (MinIO cluster)
- Monthly cost: ~$60,000-80,000
```

## Quick Sizing Formula

```
Servers Needed = (Concurrent 4K Streams / 8) × 1.5

Where:
- 8 = streams per GPU-accelerated server
- 1.5 = overhead factor for redundancy
```

## Network Bandwidth Requirements

| Streams | Upload (Ingest) | CDN (Delivery) | Total Bandwidth |
|---------|-----------------|----------------|-----------------|
| 10 × 4K | 500 Mbps | 5 Gbps | 5.5 Gbps |
| 25 × 4K | 1.25 Gbps | 12.5 Gbps | 13.75 Gbps |
| 50 × 4K | 2.5 Gbps | 25 Gbps | 27.5 Gbps |
| 100 × 4K | 5 Gbps | 50 Gbps | 55 Gbps |

## Storage Requirements

| Streams | Storage/Hour | Storage/Day | Recommended Capacity |
|---------|--------------|-------------|---------------------|
| 10 × 4K | 225 GB | 5.4 TB | 50 TB |
| 25 × 4K | 562 GB | 13.5 TB | 150 TB |
| 50 × 4K | 1.1 TB | 27 TB | 300 TB |
| 100 × 4K | 2.25 TB | 54 TB | 600 TB |

## Cost Breakdown (Monthly)

### Infrastructure Costs
- **Servers**: $200-400 per server
- **GPUs**: $500-1000 per GPU (cloud)
- **Storage**: $0.02 per GB
- **Network**: $0.05-0.10 per GB transfer

### Example: 50 4K Streams
```
- 12 servers: $4,800
- 10 GPUs: $8,000
- 300TB storage: $6,000
- 50TB transfer: $5,000
- Cloudflare Enterprise: $5,000
Total: ~$28,800/month
```

## Key Limitations

1. **CPU Bottleneck**: Without GPUs, CPU transcoding limits to 2-4 4K streams per server
2. **Memory**: Each 4K stream needs 2-4GB RAM
3. **Network**: 10Gbps connection handles ~160 4K streams max
4. **Storage I/O**: NVMe required for 10+ concurrent streams

## Recommendations

✅ **DO**:
- Use GPU acceleration for 4K
- Plan for 50% overhead capacity
- Implement quality degradation
- Use distributed architecture

❌ **DON'T**:
- Assume linear scaling
- Neglect network capacity
- Skip redundancy planning
- Underestimate storage I/O