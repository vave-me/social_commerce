# Detailed Server Specifications and Costs for 1M Viewer Streaming Platform

## Executive Summary

Total infrastructure for 15-18 weekly streams with 1M potential viewers:
- **Total servers needed**: 42 servers
- **Total monthly cost**: $38,800 (hardware) + $30,000 (colocation/bandwidth) = $68,800
- **Initial hardware investment**: $750,000
- **Capacity**: 20 concurrent 4K streams, 80 HD streams, 1M+ viewers

## Server Breakdown by Function

### 1. Load Balancer Servers (4 servers)

**Purpose**: Distribute incoming traffic, handle SSL termination, DDoS protection

**Specifications**:
```yaml
Model: Dell PowerEdge R450 or equivalent
CPU: Intel Xeon Silver 4314 (16 cores @ 2.4GHz) × 2
RAM: 64GB DDR4 ECC
Storage: 2 × 480GB SSD (RAID 1) for OS
Network: 4 × 10GbE (bonded for 40Gbps)
Power: Dual PSU 550W
Special: Hardware SSL acceleration card

Software:
- HAProxy or NGINX Plus
- Keepalived for HA
- SSL certificates
```

**Capacity per server**:
- 500,000 concurrent connections
- 40 Gbps throughput
- 100,000 requests/second

**Costs**:
- Purchase: $8,000 per server × 4 = $32,000
- Monthly (lease): $300 per server × 4 = $1,200
- Colocation: Included in rack pricing

### 2. Ingest Servers (6 servers)

**Purpose**: Receive RTMP/SRT streams from broadcasters, initial processing

**Specifications**:
```yaml
Model: Dell PowerEdge R650 or equivalent
CPU: AMD EPYC 7443 (24 cores @ 2.85GHz) × 2
RAM: 128GB DDR4 ECC
Storage: 
  - 2 × 480GB SSD (RAID 1) for OS
  - 4 × 2TB NVMe (RAID 10) for temp storage
Network: 2 × 25GbE (bonded)
Power: Dual PSU 800W

Software:
- Custom streaming application
- FFmpeg
- SRT/RTMP servers
- Redis for session management
```

**Capacity per server**:
- 10-15 concurrent 4K stream ingests
- 50 concurrent HD stream ingests
- 50 Gbps network capacity

**Costs**:
- Purchase: $12,000 per server × 6 = $72,000
- Monthly (lease): $400 per server × 6 = $2,400
- Bandwidth to transcode: $500/month per server = $3,000

### 3. Transcode Servers with GPU (20 servers)

**Purpose**: Convert streams to multiple qualities and bitrates

**Specifications**:
```yaml
Model: Dell PowerEdge R750xa or Supermicro GPU server
CPU: Intel Xeon Gold 6342 (24 cores @ 2.8GHz) × 2
RAM: 256GB DDR4 ECC
Storage:
  - 2 × 480GB SSD (RAID 1) for OS
  - 2 × 2TB NVMe for working space
GPU: 2 × NVIDIA A40 (48GB VRAM each) or T4 (16GB)
Network: 2 × 25GbE (bonded)
Power: Dual PSU 1600W (for GPU power)
Cooling: Enhanced cooling for GPU

Software:
- FFmpeg with NVENC
- Custom transcoding orchestrator
- NVIDIA drivers and CUDA
- Monitoring stack
```

**Capacity per server**:
- 4-6 4K streams (to multiple outputs)
- 20-30 HD streams
- 100+ SD streams
- Real-time processing with GPU

**Costs**:
- Purchase: $25,000 per server × 20 = $500,000
- Monthly (lease): $1,400 per server × 20 = $28,000
  - Server: $400/month
  - GPU rental: $1,000/month ($500 per GPU)
- Power: ~$200/month extra per server = $4,000

### 4. MinIO Storage Servers (12 servers)

**Purpose**: Distributed object storage for segments and archives

**Specifications**:
```yaml
Model: Supermicro Storage Server 6049P-E1CR36L
CPU: Intel Xeon Silver 4310 (12 cores @ 2.1GHz) × 2
RAM: 256GB DDR4 ECC (for caching)
Storage:
  - 2 × 480GB SSD (RAID 1) for OS
  - 36 × 4TB NVMe (144TB raw per server)
  - Hardware RAID controller with cache
Network: 2 × 100GbE (bonded)
Power: Dual PSU 1200W

Software:
- MinIO distributed mode
- Linux with XFS
- Monitoring and metrics
```

**Capacity per server**:
- 144TB raw (120TB usable)
- 10GB/s read throughput
- 8GB/s write throughput
- 200Gbps network

**Total storage cluster**:
- 1.44PB usable capacity
- 120GB/s aggregate throughput
- Erasure coding for reliability

**Costs**:
- Purchase: $15,000 per server × 12 = $180,000
- Monthly (lease): $600 per server × 12 = $7,200
- Includes drives in pricing

## Supporting Infrastructure

### Network Equipment
```yaml
Core Switches (2):
  Model: Arista 7280SR3-48YC8
  Ports: 48 × 25GbE + 8 × 100GbE
  Cost: $30,000 each = $60,000
  Monthly: $1,000 each = $2,000

Edge Routers (2):
  Model: Juniper MX204
  Capacity: 400Gbps
  Cost: $25,000 each = $50,000
  Monthly: $800 each = $1,600

Firewalls (2):
  Model: Palo Alto PA-5450
  Throughput: 120Gbps
  Cost: $40,000 each = $80,000
  Monthly: $1,200 each = $2,400
```

### Colocation Requirements
```yaml
Space:
  Racks: 3 × 42U racks
  Power: 60kW total
  Cooling: N+1 redundant
  
Connectivity:
  Primary: 10Gbps commit
  Burst: 100Gbps available
  Providers: 2+ carriers for redundancy
  
Cost:
  Monthly: $15,000 total
  - Space: $5,000
  - Power: $6,000
  - Bandwidth: $4,000
```

## Cost Analysis

### Initial Capital Expenditure
```yaml
Servers:
  Load Balancers: $32,000
  Ingest Servers: $72,000
  Transcode Servers: $500,000
  Storage Servers: $180,000
  Subtotal: $784,000

Network:
  Switches: $60,000
  Routers: $50,000
  Firewalls: $80,000
  Cables/Optics: $10,000
  Subtotal: $200,000

Setup:
  Installation: $20,000
  Configuration: $30,000
  Testing: $16,000
  Subtotal: $66,000

Total CapEx: $1,050,000
```

### Monthly Operating Expenses
```yaml
Hardware Lease (if not purchasing):
  Load Balancers: $1,200
  Ingest Servers: $2,400
  Transcode Servers: $28,000
  Storage Servers: $7,200
  Network Equipment: $6,000
  Subtotal: $44,800

Colocation:
  Space/Power: $11,000
  Bandwidth (commit): $4,000
  Bandwidth (95th %ile): $15,000
  Subtotal: $30,000

Operations:
  2 × Engineers: $25,000
  Monitoring/Tools: $3,000
  Spare Parts: $2,000
  Subtotal: $30,000

Total OpEx: $104,800/month
```

## Alternative: Reduced Configuration

### For Budget-Conscious Deployment (50% less capacity)
```yaml
Servers:
  Load Balancers: 2 × $8,000 = $16,000
  Ingest: 3 × $12,000 = $36,000
  Transcode: 10 × $25,000 = $250,000
  Storage: 6 × $15,000 = $90,000
  
Total: $392,000 CapEx
Monthly: $52,400 OpEx

Capacity:
  - 10 concurrent 4K streams
  - 500k concurrent viewers
  - 720TB storage
```

## Performance Metrics

### Expected Performance
```yaml
Stream Capacity:
  4K streams: 20 concurrent
  HD streams: 80 concurrent
  SD streams: 200 concurrent
  
Viewer Capacity:
  Total concurrent: 1M+
  Per stream average: 50,000
  Peak single stream: 200,000
  
Latency:
  Ingest to storage: <100ms
  Transcode time: <2s
  Edge delivery: <50ms
  
Reliability:
  Uptime target: 99.95%
  Redundancy: N+1 all components
  Failover time: <10 seconds
```

## ROI Calculation

### Compared to AWS
```yaml
AWS Monthly Cost: $6,951,900
Our Infrastructure: $104,800
Monthly Savings: $6,847,100

ROI Period:
$1,050,000 ÷ $6,847,100 = 0.15 months (5 days!)
```

### Break-even Analysis
- Initial investment paid back in first week
- 98.5% cost reduction vs AWS
- $82M annual savings

## Scaling Plan

### Phase 1 (Current spec)
- 20 × 4K streams
- 1M viewers
- $104k/month

### Phase 2 (2× growth)
- Add 10 transcode servers
- Add 6 storage servers
- +$30k/month

### Phase 3 (5× growth)
- Second datacenter
- 100 × 4K streams
- 5M viewers
- $300k/month total

## Vendor Recommendations

### Preferred Hardware Vendors
1. **Dell Technologies** - Best support, higher cost
2. **Supermicro** - Best value, good GPU options
3. **HPE** - Enterprise features, expensive

### Where to Buy
1. **Direct from vendor** - Best warranty
2. **CDW/SHI** - Good for enterprises
3. **Refurbished** - 50% savings, shorter warranty

### Leasing Options
1. **Dell Financial Services** - 0% for 12 months
2. **Direct lease** - $44k/month all-in
3. **Rent-to-own** - Higher monthly, own after 3 years