'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function FeaturesPageContent() {
  const t = useTranslations('FeaturesPage');
  const [activeFeature, setActiveFeature] = useState('messaging');

  const features = {
    messaging: {
      title: 'Real-Time Messaging Infrastructure',
      subtitle: 'Enterprise-grade messaging API powering billions of conversations',
      icon: '💬',
      stats: {
        latency: '<100ms global delivery',
        scale: '1M+ concurrent connections',
        reliability: '99.99% message delivery',
        throughput: '100K messages/second'
      },
      capabilities: [
        {
          name: 'WebSocket Architecture',
          description: 'Persistent bi-directional connections with automatic reconnection and message queuing',
          technical: 'Built on scalable WebSocket infrastructure with Redis pub/sub for horizontal scaling'
        },
        {
          name: 'Multi-Channel Support',
          description: '1-to-1 chat, group conversations, broadcast channels, and thread discussions',
          technical: 'Flexible channel architecture supporting unlimited participants with role-based permissions'
        },
        {
          name: 'Rich Media Messaging',
          description: 'Images, videos, files, voice notes, location sharing, and custom message types',
          technical: 'CDN-optimized media delivery with automatic compression and format conversion'
        },
        {
          name: 'Presence & Typing Indicators',
          description: 'Real-time online status, typing indicators, read receipts, and delivery confirmations',
          technical: 'Efficient presence system with intelligent batching to minimize network overhead'
        },
        {
          name: 'Message History & Search',
          description: 'Persistent message storage with full-text search and conversation history',
          technical: 'Elasticsearch-powered search with pagination and infinite scroll support'
        },
        {
          name: 'End-to-End Encryption',
          description: 'Optional E2E encryption for sensitive conversations with key management',
          technical: 'Signal Protocol implementation with secure key exchange and forward secrecy'
        }
      ],
      implementation: {
        title: 'Implementation Architecture',
        components: [
          'Message Queue Service: RabbitMQ/Kafka for reliable message delivery',
          'WebSocket Gateway: Handles millions of concurrent connections',
          'Presence Service: Redis-based real-time presence tracking',
          'Media Service: S3-compatible storage with CDN distribution',
          'Search Service: Elasticsearch cluster for message indexing',
          'Notification Service: Push notifications for mobile and web'
        ]
      },
      useCases: [
        'Customer support chat with agent routing and canned responses',
        'Marketplace negotiations between buyers and sellers',
        'Community discussions with moderation tools',
        'Live event chat with rate limiting and spam protection',
        'Private messaging with encryption for sensitive data'
      ]
    },
    streaming: {
      title: 'Live Streaming Platform',
      subtitle: 'Broadcast-quality streaming infrastructure for millions of concurrent viewers',
      icon: '📺',
      stats: {
        latency: '<2 second glass-to-glass',
        quality: '4K/60fps support',
        scale: '1M+ concurrent viewers',
        uptime: '99.99% streaming SLA'
      },
      capabilities: [
        {
          name: 'Ultra-Low Latency Streaming',
          description: 'Sub-2-second latency with WebRTC for real-time interaction',
          technical: 'WebRTC SFU architecture with TURN/STUN servers for NAT traversal'
        },
        {
          name: 'Adaptive Bitrate Streaming',
          description: 'Automatic quality adjustment based on viewer bandwidth',
          technical: 'HLS/DASH with multiple bitrate ladders and intelligent ABR algorithms'
        },
        {
          name: 'Multi-Platform Broadcasting',
          description: 'Stream to multiple platforms simultaneously with transcoding',
          technical: 'RTMP ingest with real-time transcoding to HLS, DASH, and WebRTC'
        },
        {
          name: 'Interactive Features',
          description: 'Live polls, Q&A, virtual gifts, super chat, and audience participation',
          technical: 'WebSocket-based interaction layer synchronized with video timestamps'
        },
        {
          name: 'Recording & VOD',
          description: 'Automatic recording with instant replay and video-on-demand',
          technical: 'Cloud DVR with segmented recording and instant VOD publishing'
        },
        {
          name: 'Live Commerce Integration',
          description: 'Product showcases, instant checkout, and shoppable streams',
          technical: 'Synchronized product overlays with real-time inventory updates'
        }
      ],
      implementation: {
        title: 'Streaming Architecture',
        components: [
          'Ingest Servers: RTMP/SRT/WebRTC input with redundancy',
          'Transcoding Farm: GPU-accelerated real-time transcoding',
          'CDN Distribution: Global edge network with 200+ PoPs',
          'Stream Analytics: Real-time viewer metrics and QoS monitoring',
          'Recording Storage: S3-compatible with automatic archival',
          'Playback Service: Adaptive streaming with DRM support'
        ]
      },
      useCases: [
        'Product launches with live demonstrations and Q&A',
        'Virtual events with thousands of participants',
        'Educational webinars with screen sharing and annotations',
        'Gaming streams with ultra-low latency interaction',
        'Live auctions with real-time bidding integration'
      ]
    },
    social: {
      title: 'Social Feed Engine',
      subtitle: 'AI-powered social feeds that drive engagement and viral growth',
      icon: '📱',
      stats: {
        engagement: '5x higher than static content',
        viral: '8x viral coefficient',
        retention: '85% daily active users',
        content: '100M+ posts processed daily'
      },
      capabilities: [
        {
          name: 'Algorithmic Feed Ranking',
          description: 'ML-powered feed personalization with real-time optimization',
          technical: 'TensorFlow-based ranking models with multi-armed bandit exploration'
        },
        {
          name: 'Content Types',
          description: 'Posts, stories, reels, carousels, polls, and custom content formats',
          technical: 'Flexible content schema with polymorphic relationships and metadata'
        },
        {
          name: 'Social Graph',
          description: 'Follow/unfollow, mutual connections, recommendations, and discovery',
          technical: 'Graph database (Neo4j) for efficient relationship queries and recommendations'
        },
        {
          name: 'Engagement Mechanics',
          description: 'Likes, comments, shares, saves, reactions, and custom interactions',
          technical: 'Event-driven architecture with real-time aggregation and caching'
        },
        {
          name: 'Viral Amplification',
          description: 'Trending detection, hashtags, mentions, and viral loops',
          technical: 'Stream processing with Apache Flink for real-time trend detection'
        },
        {
          name: 'Content Moderation',
          description: 'AI-powered moderation with human review workflows',
          technical: 'Computer vision and NLP models for automated content filtering'
        }
      ],
      implementation: {
        title: 'Social Feed Architecture',
        components: [
          'Feed Service: Personalized feed generation with caching',
          'Ranking Service: ML models for content scoring and ordering',
          'Graph Database: Neo4j for social relationships',
          'Activity Stream: Event sourcing for user activities',
          'Media Pipeline: Image/video processing and optimization',
          'Moderation Queue: AI + human hybrid moderation system'
        ]
      },
      useCases: [
        'Instagram-style photo sharing with filters and effects',
        'TikTok-style vertical video feeds with swipe navigation',
        'Twitter-style microblogging with real-time updates',
        'LinkedIn-style professional networking',
        'Pinterest-style visual discovery and collections'
      ]
    }
  };

  const integrationCode = {
    messaging: `// Initialize Messaging API
import { MessagingClient } from '@ecosystem/messaging-sdk';

const messaging = new MessagingClient({
  apiKey: process.env.ECOSYSTEM_API_KEY,
  websocketUrl: 'wss://api.ecosystem.io/messaging',
  options: {
    reconnectInterval: 5000,
    messageQueue: true,
    encryption: 'e2e' // Enable end-to-end encryption
  }
});

// Send a message
await messaging.sendMessage({
  channelId: 'channel_123',
  content: {
    text: 'Hello, world!',
    attachments: [
      { type: 'image', url: 'https://...' }
    ]
  },
  metadata: {
    priority: 'high',
    mentions: ['@user123']
  }
});

// Listen for new messages
messaging.on('message', (message) => {
  console.log('New message:', message);
  // Update UI with new message
});

// Track presence
messaging.presence.subscribe('channel_123', (presence) => {
  console.log('Users online:', presence.online);
});`,
    streaming: `// Initialize Streaming API
import { StreamingClient } from '@ecosystem/streaming-sdk';

const streaming = new StreamingClient({
  apiKey: process.env.ECOSYSTEM_API_KEY,
  rtmpUrl: 'rtmp://live.ecosystem.io/stream',
  webhooks: {
    onStreamStart: 'https://your-api.com/webhooks/stream-start',
    onStreamEnd: 'https://your-api.com/webhooks/stream-end'
  }
});

// Start broadcasting
const stream = await streaming.createStream({
  title: 'Product Launch Live',
  description: 'Introducing our new collection',
  privacy: 'public',
  features: {
    chat: true,
    donations: true,
    commerce: true,
    recording: true
  }
});

// Get stream key for OBS/streaming software
console.log('Stream key:', stream.streamKey);
console.log('RTMP URL:', stream.rtmpUrl);

// Monitor stream health
streaming.on('metrics', (metrics) => {
  console.log('Viewers:', metrics.viewerCount);
  console.log('Bitrate:', metrics.bitrate);
  console.log('FPS:', metrics.fps);
});

// Enable live commerce
await streaming.commerce.addProduct(stream.id, {
  productId: 'prod_123',
  displayTime: 30, // Show for 30 seconds
  position: 'bottom-right'
});`,
    social: `// Initialize Social Feed API
import { SocialClient } from '@ecosystem/social-sdk';

const social = new SocialClient({
  apiKey: process.env.ECOSYSTEM_API_KEY,
  mlEndpoint: 'https://ml.ecosystem.io/ranking',
  cacheStrategy: 'aggressive'
});

// Create a post
const post = await social.createPost({
  content: {
    text: 'Check out our new product!',
    media: [
      { type: 'image', url: 'https://...', alt: 'Product photo' }
    ],
    hashtags: ['#newproduct', '#launch'],
    mentions: ['@brand']
  },
  visibility: 'public',
  enableComments: true,
  enableSharing: true
});

// Get personalized feed
const feed = await social.getFeed({
  userId: 'user_123',
  algorithm: 'engagement_optimized',
  filters: {
    contentTypes: ['posts', 'reels', 'stories'],
    timeRange: '24h'
  },
  pagination: {
    limit: 20,
    cursor: null
  }
});

// React to content
await social.addReaction(post.id, {
  type: 'like',
  userId: 'user_123'
});

// Track viral metrics
const analytics = await social.getAnalytics(post.id);
console.log('Viral coefficient:', analytics.viralCoefficient);
console.log('Engagement rate:', analytics.engagementRate);`
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Platform Features
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/features" style={{color: '#000', fontWeight: 700}}>Features</Link>
            <Link href="/demo/use-cases">Use Cases</Link>
            <Link href="/demo/resources">Resources</Link>
            <Link href="/demo/commerce">Commerce</Link>
            <Link href="/demo/social">Social</Link>
            <button className={styles.navCta}>Start Building</button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge}>
            Enterprise-Grade APIs • Battle-Tested at Scale • Production Ready
          </div>
          
          <h1 className={styles.heroTitle}>
            <span className={styles.heroGradient}>
              Features That Power Billion-Dollar Ecosystems
            </span>
          </h1>
          
          <p className={styles.heroSubtitle}>
            Every feature is a complete platform in itself. Messaging that handles billions of conversations. 
            Streaming that rivals Twitch. Social feeds that outperform TikTok. Built for scale, 
            optimized for engagement, ready for your ecosystem.
          </p>

          <div className={styles.heroCta}>
            <button className={styles.primaryBtn}>
              Explore API Documentation →
            </button>
            <button className={styles.ghostBtn}>
              View Integration Guide
            </button>
          </div>
        </div>
      </section>

      {/* Feature Selector */}
      <section style={{
        background: '#f5f5f7',
        padding: '2rem 0',
        borderBottom: '1px solid #e5e5e7'
      }}>
        <div style={{
          maxWidth: '1200px',
          margin: '0 auto',
          padding: '0 2rem',
          display: 'flex',
          gap: '1rem',
          justifyContent: 'center',
          flexWrap: 'wrap'
        }}>
          {Object.entries(features).map(([key, feature]) => (
            <button
              key={key}
              onClick={() => setActiveFeature(key)}
              style={{
                padding: '1rem 2rem',
                border: `2px solid ${activeFeature === key ? '#0a0a0a' : '#e5e5e7'}`,
                borderRadius: '12px',
                background: activeFeature === key ? '#0a0a0a' : 'white',
                color: activeFeature === key ? 'white' : '#000',
                cursor: 'pointer',
                fontSize: '1rem',
                fontWeight: '600',
                display: 'flex',
                alignItems: 'center',
                gap: '0.5rem',
                transition: 'all 0.3s'
              }}
            >
              <span style={{fontSize: '1.5rem'}}>{feature.icon}</span>
              {key === 'messaging' && 'Messaging API'}
              {key === 'streaming' && 'Live Streaming'}
              {key === 'social' && 'Social Feeds'}
            </button>
          ))}
        </div>
      </section>

      {/* Active Feature Detail */}
      <section className={styles.capabilities}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '4rem 2rem'}}>
          {/* Feature Header */}
          <div style={{marginBottom: '3rem', textAlign: 'center'}}>
            <h2 style={{fontSize: '2.5rem', marginBottom: '1rem'}}>
              {features[activeFeature].title}
            </h2>
            <p style={{fontSize: '1.25rem', color: '#666', maxWidth: '800px', margin: '0 auto'}}>
              {features[activeFeature].subtitle}
            </p>
          </div>

          {/* Performance Metrics */}
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
            gap: '1.5rem',
            marginBottom: '4rem'
          }}>
            {Object.entries(features[activeFeature].stats).map(([key, value]) => (
              <div key={key} style={{
                padding: '1.5rem',
                background: 'white',
                borderRadius: '12px',
                border: '1px solid #e5e5e7',
                textAlign: 'center'
              }}>
                <div style={{
                  fontSize: '1.75rem',
                  fontWeight: '700',
                  color: '#0a0a0a',
                  marginBottom: '0.5rem'
                }}>
                  {value}
                </div>
                <div style={{
                  fontSize: '0.875rem',
                  color: '#666',
                  textTransform: 'capitalize'
                }}>
                  {key.replace(/([A-Z])/g, ' $1').trim()}
                </div>
              </div>
            ))}
          </div>

          {/* Capabilities Grid */}
          <div style={{marginBottom: '4rem'}}>
            <h3 style={{fontSize: '1.75rem', marginBottom: '2rem'}}>Core Capabilities</h3>
            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
              gap: '2rem'
            }}>
              {features[activeFeature].capabilities.map((capability, idx) => (
                <div key={idx} style={{
                  padding: '1.5rem',
                  background: 'white',
                  borderRadius: '12px',
                  border: '1px solid #e5e5e7'
                }}>
                  <h4 style={{fontSize: '1.25rem', marginBottom: '0.5rem'}}>
                    {capability.name}
                  </h4>
                  <p style={{color: '#666', marginBottom: '1rem'}}>
                    {capability.description}
                  </p>
                  <div style={{
                    padding: '0.75rem',
                    background: '#f5f5f7',
                    borderRadius: '8px',
                    fontSize: '0.875rem',
                    color: '#444'
                  }}>
                    <strong>Technical:</strong> {capability.technical}
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Implementation Architecture */}
          <div style={{marginBottom: '4rem'}}>
            <h3 style={{fontSize: '1.75rem', marginBottom: '2rem'}}>
              {features[activeFeature].implementation.title}
            </h3>
            <div style={{
              padding: '2rem',
              background: 'white',
              borderRadius: '12px',
              border: '1px solid #e5e5e7'
            }}>
              <ul style={{listStyle: 'none', padding: 0}}>
                {features[activeFeature].implementation.components.map((component, idx) => (
                  <li key={idx} style={{
                    padding: '1rem',
                    borderBottom: idx < features[activeFeature].implementation.components.length - 1 ? '1px solid #f0f0f0' : 'none',
                    display: 'flex',
                    alignItems: 'center',
                    gap: '1rem'
                  }}>
                    <span style={{
                      width: '8px',
                      height: '8px',
                      background: '#0a0a0a',
                      borderRadius: '50%',
                      flexShrink: 0
                    }}></span>
                    {component}
                  </li>
                ))}
              </ul>
            </div>
          </div>

          {/* Code Example */}
          <div style={{marginBottom: '4rem'}}>
            <h3 style={{fontSize: '1.75rem', marginBottom: '2rem'}}>Integration Example</h3>
            <div style={{
              background: '#1e1e1e',
              borderRadius: '12px',
              padding: '2rem',
              overflow: 'auto'
            }}>
              <pre style={{
                margin: 0,
                color: '#e5e5e7',
                fontSize: '0.875rem',
                lineHeight: '1.6'
              }}>
                <code>{integrationCode[activeFeature]}</code>
              </pre>
            </div>
          </div>

          {/* Use Cases */}
          <div>
            <h3 style={{fontSize: '1.75rem', marginBottom: '2rem'}}>Real-World Use Cases</h3>
            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
              gap: '1.5rem'
            }}>
              {features[activeFeature].useCases.map((useCase, idx) => (
                <div key={idx} style={{
                  padding: '1.5rem',
                  background: 'linear-gradient(135deg, #0a0a0a10 0%, #0a0a0a05 100%)',
                  borderRadius: '12px',
                  border: '1px solid #0a0a0a30'
                }}>
                  <div style={{
                    width: '40px',
                    height: '40px',
                    background: '#0a0a0a',
                    borderRadius: '8px',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    color: 'white',
                    fontWeight: '700',
                    marginBottom: '1rem'
                  }}>
                    {idx + 1}
                  </div>
                  <p style={{margin: 0}}>
                    {useCase}
                  </p>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* API Documentation CTA */}
      <section className={styles.ctaSection}>
        <h2>Ready to Build With These Features?</h2>
        <p>Complete API documentation, SDKs, and integration support available</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary}>
            Access API Documentation →
          </button>
          <button className={styles.ctaSecondary}>
            Schedule Technical Demo
          </button>
        </div>
        <p style={{marginTop: '2rem', fontSize: '0.875rem', color: '#666'}}>
          24/7 developer support • 99.99% uptime SLA • Enterprise-ready
        </p>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          <div className={styles.footerBrand}>
            <h3>Platform Features</h3>
            <p>Enterprise-grade infrastructure for next-generation ecosystems</p>
          </div>
          <div className={styles.footerLinks}>
            <div>
              <h4>Features</h4>
              <a href="#messaging">Messaging API</a>
              <a href="#streaming">Live Streaming</a>
              <a href="#social">Social Feeds</a>
              <a href="#commerce">Commerce Engine</a>
            </div>
            <div>
              <h4>Documentation</h4>
              <a href="#">API Reference</a>
              <a href="#">SDKs & Libraries</a>
              <a href="#">Integration Guides</a>
              <a href="#">Code Examples</a>
            </div>
            <div>
              <h4>Support</h4>
              <a href="#">Developer Forum</a>
              <a href="#">Technical Support</a>
              <a href="#">Service Status</a>
              <a href="#">SLA Details</a>
            </div>
            <div>
              <h4>Resources</h4>
              <a href="/demo/use-cases">Use Cases</a>
              <a href="/demo/resources">Best Practices</a>
              <a href="#">Performance Benchmarks</a>
              <a href="#">Security Whitepaper</a>
            </div>
          </div>
        </div>
        <div className={styles.footerBottom}>
          <p>© 2024 Ecosystem Platform. Built for billions. Ready for you.</p>
        </div>
      </footer>
    </div>
  );
}