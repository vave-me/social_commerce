'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function InfrastructurePageContent() {
  const t = useTranslations('DemoPage');
  const [activeCategory, setActiveCategory] = useState('core');
  const [selectedConfig, setSelectedConfig] = useState('tiktok');

  const microservicesCategories = {
    core: {
      name: 'Core Platform Services',
      count: 12,
      description: 'Foundation services that power every ecosystem',
      color: '#0a0a0a',
      services: [
        { name: 'Identity & Auth', desc: 'SSO, OAuth, 2FA, biometrics', load: '500K auth/sec' },
        { name: 'Social Graph Engine', desc: 'Relationships, followers, connections', load: '10M queries/sec' },
        { name: 'Content Delivery', desc: 'Global CDN, edge caching', load: '100TB daily' },
        { name: 'Payment Processing', desc: 'Multi-currency, wallets, crypto', load: '100K TPS' },
        { name: 'Notification System', desc: 'Push, email, SMS, in-app', load: '1M/sec' },
        { name: 'Search & Discovery', desc: 'Elasticsearch, AI ranking', load: '500K searches/sec' },
        { name: 'Analytics Engine', desc: 'Real-time metrics, BI', load: '50B events/day' },
        { name: 'AI Trinity Core', desc: 'GPT-4, Claude, custom models', load: '10M inferences/day' },
        { name: 'Security Gateway', desc: 'WAF, DDoS protection', load: '1M threats blocked/day' },
        { name: 'Rate Limiting', desc: 'Adaptive throttling', load: '100M checks/hour' },
        { name: 'Event Bus', desc: 'Kafka, real-time streams', load: '10M events/sec' },
        { name: 'API Gateway', desc: 'GraphQL, REST, gRPC', load: '500K req/sec' }
      ]
    },
    vertical: {
      name: 'Vertical-Specific Services',
      count: 18,
      description: 'Specialized services activated based on your verticals',
      color: '#1a1a1a',
      services: [
        { name: 'Product Catalog', desc: 'Inventory, variants, pricing', load: '10M products' },
        { name: 'Order Processing', desc: 'Cart, checkout, fulfillment', load: '1M orders/day' },
        { name: 'Property Listings', desc: 'Real estate data, tours', load: '5M properties' },
        { name: 'Service Booking', desc: 'Appointments, calendars', load: '100K bookings/day' },
        { name: 'Automotive Data', desc: 'VIN, specs, history', load: '50M vehicles' },
        { name: 'Deal Aggregator', desc: 'Offers, coupons, flash sales', load: '10K deals/sec' },
        { name: 'Ticketing Engine', desc: 'Events, seats, QR codes', load: '1M tickets/event' },
        { name: 'Job Board System', desc: 'Listings, applications, ATS', load: '500K jobs' },
        { name: 'Post Management', desc: 'Content, comments, reactions', load: '100M posts/day' },
        { name: 'Stream Platform', desc: 'Live video, chat, gifts', load: '1M concurrent' },
        { name: 'Live Commerce', desc: 'Shopping shows, auctions', load: '€10M/hour' },
        { name: 'Marketplace Engine', desc: 'Multi-vendor, commissions', load: '100K sellers' },
        { name: 'Subscription Manager', desc: 'Recurring billing, tiers', load: '10M subscribers' },
        { name: 'Wishlist Service', desc: 'Saves, favorites, collections', load: '1B items' },
        { name: 'Review System', desc: 'Ratings, verification', load: '10M reviews/day' },
        { name: 'Recommendation Engine', desc: 'Collaborative filtering, AI', load: '100M recs/hour' },
        { name: 'Viral Mechanics', desc: 'Challenges, trends, rewards', load: '10x amplification' },
        { name: 'Creator Tools', desc: 'Editor, effects, music', load: '50M creations/day' }
      ]
    },
    intelligence: {
      name: 'AI & Automation Services',
      count: 8,
      description: 'Intelligent services that make your ecosystem self-operating',
      color: '#2a2a2a',
      services: [
        { name: 'AI Assistant', desc: 'Customer support, sales', load: '1M conversations/day' },
        { name: 'AI Scheduler', desc: 'Automated planning, optimization', load: '100K schedules/day' },
        { name: 'AI Manager', desc: 'Decision making, operations', load: '10K decisions/hour' },
        { name: 'Pattern Detection', desc: 'Anomalies, trends, insights', load: '1B patterns/day' },
        { name: 'Predictive Analytics', desc: 'Forecasting, ML models', load: '100M predictions/day' },
        { name: 'Content Moderation', desc: 'NSFW, spam, toxicity', load: '10M checks/hour' },
        { name: 'Fraud Detection', desc: 'Payments, accounts, behavior', load: '€100M saved/year' },
        { name: 'Personalization', desc: 'Feeds, recommendations', load: '1B personalizations/day' }
      ]
    },
    infrastructure: {
      name: 'Infrastructure Services',
      count: 10,
      description: 'Supporting services ensuring 99.99% uptime',
      color: '#3a3a3a',
      services: [
        { name: 'Kubernetes Orchestration', desc: 'Auto-scaling, self-healing', load: '10K pods' },
        { name: 'Service Mesh', desc: 'Istio, traffic management', load: '1M req/sec' },
        { name: 'Message Queue', desc: 'RabbitMQ, Redis, Kafka', load: '10M msg/sec' },
        { name: 'Cache Layer', desc: 'Redis, Memcached, CDN', load: '100TB cached' },
        { name: 'Database Cluster', desc: 'PostgreSQL, MongoDB, Cassandra', load: '1PB data' },
        { name: 'Backup & Recovery', desc: 'Continuous, geo-redundant', load: '100TB/day' },
        { name: 'Log Aggregation', desc: 'ELK stack, real-time', load: '1TB logs/day' },
        { name: 'Monitoring', desc: 'Prometheus, Grafana', load: '1M metrics/sec' },
        { name: 'CI/CD Pipeline', desc: 'GitOps, automated deploy', load: '1000 deploys/day' },
        { name: 'Edge Computing', desc: '300+ PoPs globally', load: '<10ms latency' }
      ]
    }
  };

  const platformConfigurations = {
    tiktok: {
      name: 'TikTok-Style Platform',
      icon: '📹',
      description: 'Vertical video social platform with commerce',
      services: 28,
      verticals: ['Posts', 'Streams', 'Products'],
      keyFeatures: [
        'Infinite scroll video feed',
        'Live streaming with gifts',
        'In-video shopping tags',
        'AI-powered For You page',
        'Creator monetization tools',
        'Duets and stitches'
      ],
      performance: {
        users: '10M daily active',
        videos: '500M daily views',
        streams: '100K concurrent',
        commerce: '€50M GMV/month'
      }
    },
    instagram: {
      name: 'Instagram-Style Platform',
      icon: '📸',
      description: 'Photo and story sharing with shopping',
      services: 25,
      verticals: ['Posts', 'Products', 'Services'],
      keyFeatures: [
        'Photo and video posts',
        '24-hour stories',
        'Shoppable posts',
        'Reels for short videos',
        'IGTV for long content',
        'Direct messaging'
      ],
      performance: {
        users: '5M daily active',
        posts: '50M daily',
        stories: '100M daily',
        commerce: '€30M GMV/month'
      }
    },
    facebook: {
      name: 'Facebook-Style Platform',
      icon: '👥',
      description: 'Full social network with marketplace',
      services: 32,
      verticals: ['Posts', 'Services', 'Jobs', 'Properties', 'Deals'],
      keyFeatures: [
        'News feed algorithm',
        'Groups and pages',
        'Events management',
        'Marketplace',
        'Job postings',
        'Dating features'
      ],
      performance: {
        users: '15M monthly active',
        groups: '500K active',
        marketplace: '10M listings',
        events: '100K monthly'
      }
    },
    amazon: {
      name: 'Amazon-Style Platform',
      icon: '🛒',
      description: 'E-commerce marketplace with social',
      services: 30,
      verticals: ['Products', 'Services', 'Deals', 'Posts'],
      keyFeatures: [
        'Product marketplace',
        'Prime subscription',
        'One-click checkout',
        'Reviews and Q&A',
        'Recommendation engine',
        'Same-day delivery'
      ],
      performance: {
        products: '100M SKUs',
        sellers: '1M vendors',
        orders: '500K daily',
        gmv: '€200M/month'
      }
    },
    custom: {
      name: 'Custom Ecosystem',
      icon: '🚀',
      description: 'Your vision, unlimited possibilities',
      services: '40+',
      verticals: ['All 9 Verticals Available'],
      keyFeatures: [
        'Choose any combination',
        'Activate verticals on demand',
        'Custom algorithms',
        'Your business rules',
        'White-label everything',
        'Infinite scalability'
      ],
      performance: {
        scale: 'Unlimited',
        users: 'Billions ready',
        throughput: 'TikTok-level',
        flexibility: '100%'
      }
    }
  };

  const performanceMetrics = [
    {
      category: 'Traffic Handling',
      metrics: [
        { label: 'Concurrent Users', value: '10M+', detail: 'Per ecosystem instance' },
        { label: 'Requests/Second', value: '500K+', detail: 'With auto-scaling' },
        { label: 'Video Streams', value: '1M+', detail: 'Concurrent HD streams' },
        { label: 'API Latency', value: '<50ms', detail: 'P99 globally' }
      ]
    },
    {
      category: 'Data Processing',
      metrics: [
        { label: 'Events/Day', value: '50B+', detail: 'Real-time processing' },
        { label: 'Storage', value: 'Petabyte+', detail: 'Auto-tiering to S3' },
        { label: 'Analytics', value: 'Real-time', detail: 'Sub-second queries' },
        { label: 'ML Inference', value: '10M/day', detail: 'GPU accelerated' }
      ]
    },
    {
      category: 'Commerce Scale',
      metrics: [
        { label: 'Transactions/Sec', value: '100K+', detail: 'Payment processing' },
        { label: 'Product Catalog', value: '100M+', detail: 'SKUs supported' },
        { label: 'Order Processing', value: '1M/day', detail: 'Full fulfillment' },
        { label: 'GMV Capacity', value: '€1B+', detail: 'Monthly processing' }
      ]
    },
    {
      category: 'Reliability',
      metrics: [
        { label: 'Uptime SLA', value: '99.99%', detail: 'Guaranteed availability' },
        { label: 'Auto-Scaling', value: '<30s', detail: 'Response to load' },
        { label: 'Disaster Recovery', value: '<1hr', detail: 'RTO guarantee' },
        { label: 'Data Durability', value: '11 9s', detail: 'No data loss ever' }
      ]
    }
  ];

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav} style={{background: 'white', borderBottom: '1px solid #e5e5e7'}}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand} style={{color: '#0a0a0a', fontWeight: '700'}}>
            Infrastructure OS
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo" style={{color: '#6b6b6b'}}>Overview</Link>
            <Link href="/demo/commerce" style={{color: '#6b6b6b'}}>Commerce</Link>
            <Link href="/demo/social" style={{color: '#6b6b6b'}}>Social</Link>
            <Link href="/demo/infrastructure" style={{color: '#0a0a0a', fontWeight: 700}}>Infrastructure</Link>
            <Link href="/demo/verticals" style={{color: '#6b6b6b'}}>Verticals</Link>
            <button className={styles.navCta} style={{
              background: '#0a0a0a',
              color: 'white',
              border: 'none',
              padding: '0.75rem 1.5rem',
              borderRadius: '8px',
              fontWeight: '600',
              cursor: 'pointer'
            }}>
              Explore Architecture →
            </button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero} style={{
        background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
        padding: '6rem 0',
        position: 'relative',
        overflow: 'hidden'
      }}>
        <div style={{
          position: 'absolute',
          top: '10%',
          right: '-15%',
          width: '800px',
          height: '800px',
          background: 'radial-gradient(circle, rgba(255,255,255,0.02) 0%, transparent 70%)',
          borderRadius: '50%'
        }} />
        <div style={{
          position: 'absolute',
          bottom: '-20%',
          left: '-10%',
          width: '600px',
          height: '600px',
          background: 'radial-gradient(circle, rgba(255,255,255,0.03) 0%, transparent 70%)',
          borderRadius: '50%'
        }} />
        
        <div className={styles.heroContent}>
          <div style={{
            display: 'inline-block',
            padding: '0.5rem 1rem',
            background: 'rgba(255, 255, 255, 0.1)',
            borderRadius: '20px',
            marginBottom: '2rem',
            border: '1px solid rgba(255, 255, 255, 0.2)'
          }}>
            <span style={{color: 'white', fontSize: '0.875rem', fontWeight: '600'}}>
              40+ MICROSERVICES • INFINITE SCALE • ZERO LIMITS
            </span>
          </div>
          
          <h1 className={styles.heroTitle} style={{fontSize: '4rem', marginBottom: '1.5rem'}}>
            <span style={{
              background: 'linear-gradient(135deg, #ffffff 0%, #e0e0e0 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              fontWeight: '700',
              lineHeight: '1.1'
            }}>
              The Infrastructure That<br/>
              Powers Billion-User Platforms
            </span>
          </h1>
          
          <p className={styles.heroSubtitle} style={{
            color: '#b0b0b0',
            fontSize: '1.5rem',
            maxWidth: '900px',
            margin: '0 auto 3rem',
            lineHeight: '1.6'
          }}>
            40+ independent microservices orchestrated to handle TikTok-scale traffic. 
            From 0 to 10 million users without breaking a sweat. This is infrastructure 
            built for the next generation of platforms.
          </p>

          <div style={{display: 'flex', gap: '1rem', justifyContent: 'center', marginBottom: '4rem'}}>
            <button style={{
              padding: '1rem 2rem',
              background: 'white',
              color: '#0a0a0a',
              border: 'none',
              borderRadius: '10px',
              fontSize: '1.125rem',
              fontWeight: '600',
              cursor: 'pointer',
              transition: 'all 0.3s ease'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.transform = 'translateY(-2px)';
              e.currentTarget.style.boxShadow = '0 10px 30px rgba(255,255,255,0.2)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.transform = 'translateY(0)';
              e.currentTarget.style.boxShadow = 'none';
            }}>
              Explore Architecture →
            </button>
            <button style={{
              padding: '1rem 2rem',
              background: 'transparent',
              color: 'white',
              border: '2px solid rgba(255,255,255,0.3)',
              borderRadius: '10px',
              fontSize: '1.125rem',
              fontWeight: '600',
              cursor: 'pointer',
              transition: 'all 0.3s ease'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.borderColor = 'white';
              e.currentTarget.style.background = 'rgba(255,255,255,0.1)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.borderColor = 'rgba(255,255,255,0.3)';
              e.currentTarget.style.background = 'transparent';
            }}>
              See Performance Metrics
            </button>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(4, 1fr)',
            gap: '2rem',
            maxWidth: '1000px',
            margin: '0 auto'
          }}>
            {[
              {value: '40+', label: 'Microservices'},
              {value: '10M+', label: 'Concurrent Users'},
              {value: '50B+', label: 'Daily Events'},
              {value: '<50ms', label: 'P99 Latency'}
            ].map((metric, idx) => (
              <div key={idx} style={{textAlign: 'center'}}>
                <div style={{
                  fontSize: '2.5rem',
                  fontWeight: '700',
                  color: 'white',
                  marginBottom: '0.5rem'
                }}>{metric.value}</div>
                <div style={{
                  fontSize: '0.875rem',
                  color: '#8a8a8a',
                  textTransform: 'uppercase',
                  letterSpacing: '1px'
                }}>{metric.label}</div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Microservices Architecture */}
      <section style={{padding: '5rem 0', background: 'white'}}>
        <div style={{maxWidth: '1400px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{textAlign: 'center', marginBottom: '4rem'}}>
            <span style={{
              display: 'inline-block',
              padding: '0.5rem 1rem',
              background: '#f0f0f0',
              borderRadius: '20px',
              fontSize: '0.875rem',
              fontWeight: '600',
              color: '#6b6b6b',
              marginBottom: '1rem'
            }}>MICROSERVICES ARCHITECTURE</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>40+ Services. Infinite Combinations.</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Each service is a building block. Combine them to create any platform imaginable.
            </p>
          </div>

          {/* Category Selector */}
          <div style={{
            display: 'flex',
            gap: '1rem',
            justifyContent: 'center',
            marginBottom: '3rem',
            flexWrap: 'wrap'
          }}>
            {Object.keys(microservicesCategories).map(category => (
              <button
                key={category}
                onClick={() => setActiveCategory(category)}
                style={{
                  padding: '0.75rem 1.5rem',
                  background: activeCategory === category ? '#0a0a0a' : 'white',
                  color: activeCategory === category ? 'white' : '#0a0a0a',
                  border: activeCategory === category ? 'none' : '2px solid #e5e5e7',
                  borderRadius: '8px',
                  fontWeight: '600',
                  cursor: 'pointer',
                  transition: 'all 0.3s ease',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '0.5rem'
                }}
              >
                <span style={{
                  fontSize: '1.25rem',
                  fontWeight: '700'
                }}>{microservicesCategories[category].count}</span>
                {microservicesCategories[category].name}
              </button>
            ))}
          </div>

          {/* Active Category Display */}
          <div style={{
            background: 'linear-gradient(135deg, #fafafa 0%, #f5f5f5 100%)',
            borderRadius: '20px',
            padding: '3rem',
            border: '1px solid #e5e5e7'
          }}>
            <div style={{marginBottom: '2rem'}}>
              <h3 style={{fontSize: '2rem', color: '#0a0a0a', marginBottom: '0.5rem'}}>
                {microservicesCategories[activeCategory].name}
              </h3>
              <p style={{color: '#6b6b6b'}}>
                {microservicesCategories[activeCategory].description}
              </p>
            </div>

            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
              gap: '1rem'
            }}>
              {microservicesCategories[activeCategory].services.map((service, idx) => (
                <div key={idx} style={{
                  padding: '1.5rem',
                  background: 'white',
                  borderRadius: '12px',
                  border: '1px solid #e5e5e7',
                  transition: 'all 0.3s ease',
                  cursor: 'default'
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.transform = 'translateY(-2px)';
                  e.currentTarget.style.boxShadow = '0 8px 16px rgba(0,0,0,0.08)';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.transform = 'translateY(0)';
                  e.currentTarget.style.boxShadow = 'none';
                }}>
                  <div style={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'start',
                    marginBottom: '0.75rem'
                  }}>
                    <h4 style={{
                      fontSize: '1.125rem',
                      color: '#0a0a0a',
                      fontWeight: '600'
                    }}>{service.name}</h4>
                    <span style={{
                      padding: '0.25rem 0.5rem',
                      background: microservicesCategories[activeCategory].color,
                      color: 'white',
                      borderRadius: '4px',
                      fontSize: '0.75rem',
                      fontWeight: '600'
                    }}>ACTIVE</span>
                  </div>
                  <p style={{
                    fontSize: '0.875rem',
                    color: '#6b6b6b',
                    marginBottom: '0.75rem'
                  }}>{service.desc}</p>
                  <div style={{
                    padding: '0.5rem',
                    background: '#f5f5f5',
                    borderRadius: '6px',
                    fontSize: '0.8125rem',
                    color: '#4a4a4a',
                    fontWeight: '600'
                  }}>
                    Handles: {service.load}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* Platform Configurations */}
      <section style={{padding: '5rem 0', background: '#fafafa'}}>
        <div style={{maxWidth: '1400px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{textAlign: 'center', marginBottom: '4rem'}}>
            <span style={{
              display: 'inline-block',
              padding: '0.5rem 1rem',
              background: '#0a0a0a',
              color: 'white',
              borderRadius: '20px',
              fontSize: '0.875rem',
              fontWeight: '600',
              marginBottom: '1rem'
            }}>PLATFORM CONFIGURATIONS</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>Same Infrastructure. Any Platform.</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Build TikTok, Instagram, Facebook, or Amazon. Or build something entirely new.
            </p>
          </div>

          {/* Platform Selector */}
          <div style={{
            display: 'flex',
            gap: '1rem',
            justifyContent: 'center',
            marginBottom: '3rem',
            flexWrap: 'wrap'
          }}>
            {Object.keys(platformConfigurations).map(platform => (
              <button
                key={platform}
                onClick={() => setSelectedConfig(platform)}
                style={{
                  padding: '0.75rem 1.5rem',
                  background: selectedConfig === platform ? '#0a0a0a' : 'white',
                  color: selectedConfig === platform ? 'white' : '#0a0a0a',
                  border: selectedConfig === platform ? 'none' : '2px solid #e5e5e7',
                  borderRadius: '8px',
                  fontWeight: '600',
                  cursor: 'pointer',
                  transition: 'all 0.3s ease',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '0.5rem'
                }}
              >
                <span style={{fontSize: '1.25rem'}}>{platformConfigurations[platform].icon}</span>
                {platformConfigurations[platform].name}
              </button>
            ))}
          </div>

          {/* Selected Configuration Display */}
          <div style={{
            background: selectedConfig === 'custom' 
              ? 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)' 
              : 'white',
            borderRadius: '20px',
            padding: '3rem',
            border: selectedConfig === 'custom' ? '2px solid #2a2a2a' : '1px solid #e5e5e7'
          }}>
            <div style={{
              display: 'grid',
              gridTemplateColumns: '1fr 2fr',
              gap: '3rem'
            }}>
              <div>
                <div style={{
                  fontSize: '4rem',
                  marginBottom: '1rem',
                  textAlign: 'center'
                }}>{platformConfigurations[selectedConfig].icon}</div>
                <h3 style={{
                  fontSize: '1.75rem',
                  color: selectedConfig === 'custom' ? 'white' : '#0a0a0a',
                  marginBottom: '0.5rem'
                }}>{platformConfigurations[selectedConfig].name}</h3>
                <p style={{
                  color: selectedConfig === 'custom' ? '#b0b0b0' : '#6b6b6b',
                  marginBottom: '2rem'
                }}>
                  {platformConfigurations[selectedConfig].description}
                </p>
                
                <div style={{
                  padding: '1rem',
                  background: selectedConfig === 'custom' 
                    ? 'rgba(255, 255, 255, 0.1)' 
                    : '#f5f5f5',
                  borderRadius: '8px',
                  marginBottom: '1rem'
                }}>
                  <div style={{
                    fontSize: '0.875rem',
                    color: selectedConfig === 'custom' ? '#8a8a8a' : '#6b6b6b',
                    marginBottom: '0.5rem'
                  }}>Active Services</div>
                  <div style={{
                    fontSize: '2rem',
                    fontWeight: '700',
                    color: selectedConfig === 'custom' ? 'white' : '#0a0a0a'
                  }}>{platformConfigurations[selectedConfig].services}</div>
                </div>

                <div style={{
                  padding: '1rem',
                  background: selectedConfig === 'custom' 
                    ? 'rgba(255, 255, 255, 0.1)' 
                    : '#f5f5f5',
                  borderRadius: '8px'
                }}>
                  <div style={{
                    fontSize: '0.875rem',
                    color: selectedConfig === 'custom' ? '#8a8a8a' : '#6b6b6b',
                    marginBottom: '0.5rem'
                  }}>Verticals</div>
                  <div style={{
                    fontSize: '0.875rem',
                    fontWeight: '600',
                    color: selectedConfig === 'custom' ? 'white' : '#0a0a0a'
                  }}>
                    {Array.isArray(platformConfigurations[selectedConfig].verticals) 
                      ? platformConfigurations[selectedConfig].verticals.join(', ')
                      : platformConfigurations[selectedConfig].verticals}
                  </div>
                </div>
              </div>

              <div>
                <h4 style={{
                  fontSize: '1.25rem',
                  color: selectedConfig === 'custom' ? 'white' : '#0a0a0a',
                  marginBottom: '1.5rem'
                }}>Key Features</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(2, 1fr)',
                  gap: '1rem',
                  marginBottom: '2rem'
                }}>
                  {platformConfigurations[selectedConfig].keyFeatures.map((feature, idx) => (
                    <div key={idx} style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: '0.75rem'
                    }}>
                      <span style={{
                        width: '24px',
                        height: '24px',
                        background: selectedConfig === 'custom' ? 'white' : '#0a0a0a',
                        color: selectedConfig === 'custom' ? '#0a0a0a' : 'white',
                        borderRadius: '50%',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        fontSize: '0.875rem',
                        flexShrink: 0
                      }}>✓</span>
                      <span style={{
                        color: selectedConfig === 'custom' ? '#e0e0e0' : '#4a4a4a',
                        fontSize: '0.9375rem'
                      }}>{feature}</span>
                    </div>
                  ))}
                </div>

                <h4 style={{
                  fontSize: '1.25rem',
                  color: selectedConfig === 'custom' ? 'white' : '#0a0a0a',
                  marginBottom: '1.5rem'
                }}>Performance Metrics</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(2, 1fr)',
                  gap: '1rem'
                }}>
                  {Object.entries(platformConfigurations[selectedConfig].performance).map(([key, value]) => (
                    <div key={key} style={{
                      padding: '1rem',
                      background: selectedConfig === 'custom' 
                        ? 'rgba(255, 255, 255, 0.05)' 
                        : '#fafafa',
                      borderRadius: '8px',
                      border: `1px solid ${selectedConfig === 'custom' ? 'rgba(255, 255, 255, 0.1)' : '#e5e5e7'}`
                    }}>
                      <div style={{
                        fontSize: '0.75rem',
                        color: selectedConfig === 'custom' ? '#8a8a8a' : '#6b6b6b',
                        textTransform: 'uppercase',
                        marginBottom: '0.25rem'
                      }}>{key}</div>
                      <div style={{
                        fontSize: '1.25rem',
                        fontWeight: '700',
                        color: selectedConfig === 'custom' ? 'white' : '#0a0a0a'
                      }}>{value}</div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Performance Metrics */}
      <section style={{padding: '5rem 0', background: 'linear-gradient(180deg, #0a0a0a 0%, #1a1a1a 100%)'}}>
        <div style={{maxWidth: '1400px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{textAlign: 'center', marginBottom: '4rem'}}>
            <span style={{
              display: 'inline-block',
              padding: '0.5rem 1rem',
              background: 'rgba(255, 255, 255, 0.1)',
              borderRadius: '20px',
              fontSize: '0.875rem',
              fontWeight: '600',
              color: 'white',
              marginBottom: '1rem',
              border: '1px solid rgba(255, 255, 255, 0.2)'
            }}>PERFORMANCE AT SCALE</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              background: 'linear-gradient(135deg, #ffffff 0%, #e0e0e0 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              marginBottom: '1rem'
            }}>Built for Billions. Ready Today.</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#b0b0b0',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Infrastructure that handles TikTok-scale traffic from day one
            </p>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
            gap: '2rem'
          }}>
            {performanceMetrics.map((category, idx) => (
              <div key={idx} style={{
                background: 'rgba(255, 255, 255, 0.03)',
                borderRadius: '20px',
                padding: '2rem',
                border: '1px solid rgba(255, 255, 255, 0.1)',
                backdropFilter: 'blur(10px)'
              }}>
                <h3 style={{
                  fontSize: '1.5rem',
                  color: 'white',
                  marginBottom: '1.5rem'
                }}>{category.category}</h3>
                <div style={{space: '1rem'}}>
                  {category.metrics.map((metric, i) => (
                    <div key={i} style={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      padding: '1rem',
                      background: 'rgba(255, 255, 255, 0.05)',
                      borderRadius: '8px',
                      marginBottom: '1rem',
                      alignItems: 'center'
                    }}>
                      <div>
                        <div style={{
                          color: 'white',
                          fontWeight: '600',
                          marginBottom: '0.25rem'
                        }}>{metric.label}</div>
                        <div style={{
                          fontSize: '0.75rem',
                          color: '#8a8a8a'
                        }}>{metric.detail}</div>
                      </div>
                      <div style={{
                        fontSize: '1.5rem',
                        fontWeight: '700',
                        color: 'white'
                      }}>{metric.value}</div>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section style={{
        padding: '6rem 0',
        background: 'linear-gradient(135deg, #fafafa 0%, #f0f0f0 100%)',
        textAlign: 'center'
      }}>
        <div style={{maxWidth: '800px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{
            fontSize: '3rem',
            fontWeight: '700',
            color: '#0a0a0a',
            marginBottom: '1rem'
          }}>40+ Microservices. Infinite Possibilities.</h2>
          <p style={{
            fontSize: '1.25rem',
            color: '#6b6b6b',
            marginBottom: '3rem'
          }}>
            The same infrastructure powering billion-dollar platforms can power yours.
          </p>
          
          <div style={{display: 'flex', gap: '1rem', justifyContent: 'center', flexWrap: 'wrap'}}>
            <button style={{
              padding: '1rem 2rem',
              background: '#0a0a0a',
              color: 'white',
              border: 'none',
              borderRadius: '10px',
              fontSize: '1.125rem',
              fontWeight: '600',
              cursor: 'pointer',
              transition: 'all 0.3s ease'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.background = '#1a1a1a';
              e.currentTarget.style.transform = 'translateY(-2px)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.background = '#0a0a0a';
              e.currentTarget.style.transform = 'translateY(0)';
            }}>
              Explore Your Infrastructure →
            </button>
            <button style={{
              padding: '1rem 2rem',
              background: 'white',
              color: '#0a0a0a',
              border: '2px solid #0a0a0a',
              borderRadius: '10px',
              fontSize: '1.125rem',
              fontWeight: '600',
              cursor: 'pointer',
              transition: 'all 0.3s ease'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.background = '#0a0a0a';
              e.currentTarget.style.color = 'white';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.background = 'white';
              e.currentTarget.style.color = '#0a0a0a';
            }}>
              See Architecture Diagram
            </button>
          </div>
          
          <p style={{
            marginTop: '2rem',
            fontSize: '1rem',
            color: '#8a8a8a'
          }}>
            Handle millions from day one • Scale to billions • Pay only for what you use
          </p>
        </div>
      </section>
    </div>
  );
}