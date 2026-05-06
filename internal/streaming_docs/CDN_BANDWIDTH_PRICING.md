# CDN Bandwidth Pricing Guide

## Major CDN Providers Pricing Comparison

### 1. Cloudflare
```
Standard Plans:
- Pro: $20/month (included bandwidth varies)
- Business: $200/month (included bandwidth varies)
- Enterprise: Custom pricing starting ~$5,000/month

Enterprise Bandwidth Pricing:
- First 10TB: Included
- 10-50TB: $0.05/GB ($50/TB)
- 50-500TB: $0.04/GB ($40/TB)
- 500TB-1PB: $0.03/GB ($30/TB)
- 1PB+: $0.02/GB ($20/TB)

Special Deals:
- Bandwidth Alliance: FREE egress from many cloud providers
- Peering agreements: Reduced costs in many regions
```

### 2. AWS CloudFront
```
North America/Europe:
- First 10TB: $0.085/GB ($85/TB)
- Next 40TB: $0.080/GB ($80/TB)
- Next 100TB: $0.060/GB ($60/TB)
- Next 350TB: $0.040/GB ($40/TB)
- Over 500TB: $0.030/GB ($30/TB)

Asia Pacific:
- First 10TB: $0.140/GB ($140/TB)
- Prices decrease with volume

Additional Costs:
- HTTPS requests: $0.01/10,000 requests
- Invalidation requests: $0.005 per path
```

### 3. Akamai
```
Premium CDN (most expensive):
- Entry level: $0.10-0.20/GB ($100-200/TB)
- High volume: $0.02-0.05/GB ($20-50/TB)
- Minimum commitment: Usually $5,000-10,000/month
- Custom pricing for large volumes
```

### 4. Fastly
```
Pay-as-you-go:
- North America/Europe: $0.12/GB ($120/TB)
- Asia: $0.19/GB ($190/TB)
- Australia: $0.20/GB ($200/TB)

Volume Discounts:
- Negotiable after 10TB/month
- Enterprise deals: $0.02-0.08/GB
```

### 5. Bunny CDN (Budget Option)
```
Tier 1 (NA/EU):
- Standard: $0.01/GB ($10/TB)
- Volume: $0.005/GB ($5/TB) after 100TB

Tier 2 (Asia/Oceania):
- Standard: $0.03/GB ($30/TB)
- Volume pricing available
```

### 6. Amazon S3 + CloudFront Combo
```
S3 Storage: $0.023/GB/month
S3 to CloudFront: FREE (same region)
CloudFront to Users: Standard CloudFront pricing
Total: ~$0.085/GB for first 10TB
```

## Real Cost Calculations for Streaming

### Scenario 1: Small Streaming Platform
```
Setup: 100 concurrent 720p streams
Viewers: 1,000 average per stream (100,000 total)
Quality: 720p at 4 Mbps

Daily bandwidth: 100,000 × 4 Mbps × 86,400s / 8 = 4.32 PB
Monthly bandwidth: 130 PB

Costs by provider:
- Bunny CDN: 130 × $10 = $1,300/month
- Cloudflare Enterprise: 130 × $40 = $5,200/month  
- AWS CloudFront: 130 × $60 = $7,800/month
- Akamai: 130 × $100 = $13,000/month
```

### Scenario 2: Medium Platform with 4K
```
Setup: 32 × 4K streams (your 4 servers)
Viewers: 5,000 per stream (160,000 total)
Quality mix: 20% 4K, 50% 1080p, 30% 720p

Average bitrate: 8.5 Mbps
Daily bandwidth: 11.7 PB
Monthly bandwidth: 351 PB

Costs by provider:
- Bunny CDN: 351 × $8 = $2,808/month
- Cloudflare Enterprise: 351 × $35 = $12,285/month
- AWS CloudFront: 351 × $50 = $17,550/month
- Fastly: 351 × $80 = $28,080/month
```

### Scenario 3: Large Scale Streaming
```
Setup: 1 million concurrent viewers
Quality mix: 10% 4K, 40% 1080p, 50% 720p
Average bitrate: 6 Mbps

Daily bandwidth: 65 PB
Monthly bandwidth: 1,950 PB (1.95 EB)

Costs by provider:
- Cloudflare (negotiated): 1,950 × $20 = $39,000/month
- AWS CloudFront: 1,950 × $30 = $58,500/month
- Custom CDN needed at this scale
```

## Cost Optimization Strategies

### 1. Multi-CDN Strategy
```yaml
primary_cdn: Cloudflare Enterprise
  regions: North America, Europe
  cost: $0.04/GB
  
secondary_cdn: Bunny CDN
  regions: Asia, South America
  cost: $0.01-0.03/GB
  
savings: "30-40% vs single CDN"
```

### 2. Bandwidth Alliance Partners
```
Free egress between:
- Cloudflare ↔ Backblaze
- Cloudflare ↔ DigitalOcean
- Cloudflare ↔ Scaleway
- Cloudflare ↔ Vultr

Strategy:
- Host on alliance partner
- Use Cloudflare CDN
- Save 100% on origin-to-CDN transfer
```

### 3. Smart Caching
```javascript
// Aggressive caching reduces origin bandwidth by 95%+
const cacheRules = {
  'video segments': {
    edge: '1 hour',
    browser: '5 minutes'
  },
  'manifests': {
    edge: '5 seconds',
    browser: '0 seconds'
  }
};

// Savings: 95% reduction in origin bandwidth costs
```

### 4. Regional Pricing Arbitrage
```
Serve from cheapest regions:
- US/EU viewers → Bunny CDN ($10/TB)
- Asia viewers → Cloudflare ($40/TB)
- Premium users → Akamai (best performance)

Savings: 40-60% vs single provider
```

## Quick Reference Calculator

### Bandwidth Needed per Viewer Quality
| Quality | Bitrate | GB/hour | TB/month (24/7) |
|---------|---------|---------|-----------------|
| 4K | 25 Mbps | 11.25 GB | 8.1 TB |
| 1080p | 8 Mbps | 3.6 GB | 2.6 TB |
| 720p | 4 Mbps | 1.8 GB | 1.3 TB |
| 480p | 2 Mbps | 0.9 GB | 0.65 TB |

### Monthly Cost per 1,000 Concurrent Viewers
| Quality | Bandwidth/month | Bunny CDN | Cloudflare | AWS |
|---------|----------------|-----------|------------|-----|
| 4K | 8,100 TB | $81,000 | $324,000 | $486,000 |
| 1080p | 2,600 TB | $26,000 | $104,000 | $156,000 |
| 720p | 1,300 TB | $13,000 | $52,000 | $78,000 |
| 480p | 650 TB | $6,500 | $26,000 | $39,000 |

## Recommended CDN Strategy

### For Different Scales:

#### Startup (< 10,000 viewers)
```
Choice: Bunny CDN
Cost: $10-30/TB
Monthly: $1,000-5,000
Pros: Cheapest option, good performance
Cons: Less features, smaller network
```

#### Growing Platform (10,000-100,000 viewers)
```
Choice: Cloudflare Enterprise + Bunny CDN
Cost: $30-50/TB average
Monthly: $10,000-50,000
Pros: Best price/performance, DDoS protection
Cons: Requires multi-CDN setup
```

#### Large Platform (100,000+ viewers)
```
Choice: Custom multi-CDN with direct peering
Providers: Cloudflare + AWS + Peering
Cost: $20-30/TB negotiated
Monthly: $50,000-200,000+
Pros: Best rates, redundancy, performance
Cons: Complex setup, requires expertise
```

## Hidden Costs to Consider

1. **Request Costs**
   - HLS/DASH generates many small requests
   - Can add 10-20% to bandwidth costs

2. **SSL/TLS**
   - Some CDNs charge extra for HTTPS
   - ~$500-1,000/month for custom certificates

3. **Origin Shield/Mid-Tier Caching**
   - Reduces origin load but costs extra
   - AWS: $0.005/GB additional

4. **Live Streaming Surcharge**
   - Some CDNs charge 20-50% premium for live
   - Negotiate this away in enterprise deals

5. **Commitment vs Pay-as-you-go**
   - 95th percentile billing can save 30-50%
   - But requires predictable traffic

## Final Recommendations

### Best Value for Streaming:
1. **Bunny CDN**: $10/TB - Best for budget-conscious
2. **Cloudflare Enterprise**: $30-50/TB - Best overall value
3. **AWS CloudFront**: $60-85/TB - Best integration with AWS

### For Your 4 Servers (32 4K streams):
```
Assuming 5,000 viewers per stream:
- Monthly bandwidth: ~350 TB
- Bunny CDN: $3,500/month
- Cloudflare: $14,000/month
- AWS: $21,000/month

ROI Analysis:
- Infrastructure cost: $20,000/month
- CDN cost: $3,500-21,000/month
- Total: $23,500-41,000/month
- Revenue needed: $0.15-0.25 per viewer/month
```