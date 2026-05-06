'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function ResourcesPageContent() {
  const t = useTranslations('ResourcesPage');
  const [activeResource, setActiveResource] = useState('integration');
  const [selectedTech, setSelectedTech] = useState('react');
  const [selectedImplementation, setSelectedImplementation] = useState('web');

  const integrationGuide = {
    quickStart: {
      title: 'Platform Integration in 4 Steps',
      steps: [
        {
          title: 'API Authentication',
          description: 'Secure OAuth2/JWT token-based authentication',
          code: `// Initialize platform SDK
import { EcosystemSDK } from '@ecosystem/sdk';

const ecosystem = new EcosystemSDK({
  apiKey: process.env.ECOSYSTEM_API_KEY,
  environment: 'production',
  region: 'eu-central-1'
});

// Authenticate user
const session = await ecosystem.auth.login({
  email: 'redacted-email@example.com',
  password: 'secure_password'
});`,
          timeEstimate: '30 minutes'
        },
        {
          title: 'Configure Verticals',
          description: 'Enable and configure your chosen verticals',
          code: `// Configure your platform verticals
await ecosystem.configure({
  verticals: {
    products: {
      enabled: true,
      features: ['catalog', 'inventory', 'reviews'],
      ai: ['recommendations', 'pricing']
    },
    posts: {
      enabled: true,
      features: ['feed', 'stories', 'reels'],
      algorithms: ['viral', 'personalized']
    },
    streams: {
      enabled: true,
      features: ['live', 'vod', 'chat'],
      quality: '4K'
    }
  }
});`,
          timeEstimate: '2 hours'
        },
        {
          title: 'Implement Core Features',
          description: 'Add essential platform features',
          code: `// Social feed implementation
const feed = await ecosystem.social.getFeed({
  userId: session.userId,
  algorithm: 'viral_mixed',
  limit: 50
});

// E-commerce integration
const products = await ecosystem.commerce.search({
  query: 'trending',
  filters: { category: 'fashion' },
  sort: 'popularity'
});

// Live streaming
const stream = await ecosystem.streaming.createLive({
  title: 'Product Launch',
  shopping: true,
  products: ['prod_123', 'prod_456']
});`,
          timeEstimate: '1-2 days'
        },
        {
          title: 'Analytics & Optimization',
          description: 'Track performance and optimize',
          code: `// Real-time analytics
ecosystem.analytics.track({
  event: 'product_viewed',
  properties: {
    productId: 'prod_123',
    source: 'social_feed',
    algorithm: 'viral_coefficient'
  }
});

// A/B testing
const variant = await ecosystem.experiments.getVariant({
  experiment: 'checkout_flow',
  userId: session.userId
});

// Performance monitoring
ecosystem.monitoring.reportMetric({
  name: 'conversion_rate',
  value: 0.124,
  tags: { vertical: 'products' }
});`,
          timeEstimate: '4 hours'
        }
      ]
    },
    sdks: {
      title: 'Platform SDKs & Libraries',
      languages: [
        {
          name: 'JavaScript/TypeScript',
          package: '@ecosystem/sdk-js',
          size: '45KB gzipped',
          features: ['Full API coverage', 'TypeScript support', 'React hooks', 'Real-time updates']
        },
        {
          name: 'Python',
          package: 'ecosystem-sdk',
          size: 'pip install ecosystem-sdk',
          features: ['Async/await support', 'Django integration', 'FastAPI compatible', 'ML pipelines']
        },
        {
          name: 'Go',
          package: 'github.com/ecosystem/sdk-go',
          size: 'Lightweight & fast',
          features: ['Concurrent operations', 'gRPC support', 'Microservice ready', 'Stream processing']
        },
        {
          name: 'Flutter/Dart',
          package: 'ecosystem_sdk',
          size: 'pub.dev/ecosystem_sdk',
          features: ['Cross-platform', 'Native performance', 'Widget library', 'Offline sync']
        },
        {
          name: 'Swift/iOS',
          package: 'EcosystemSDK',
          size: 'CocoaPods/SPM',
          features: ['SwiftUI components', 'Combine integration', 'Push notifications', 'Apple Pay']
        },
        {
          name: 'Kotlin/Android',
          package: 'com.ecosystem:sdk',
          size: 'Maven Central',
          features: ['Jetpack Compose', 'Coroutines', 'Material Design', 'Google Pay']
        }
      ]
    },
    apis: {
      title: 'Core API Endpoints',
      sections: [
        {
          category: 'Commerce APIs',
          endpoints: [
            { method: 'GET', path: '/api/v1/products', description: 'List and search products' },
            { method: 'POST', path: '/api/v1/cart', description: 'Add items to cart' },
            { method: 'POST', path: '/api/v1/checkout', description: 'Process payment and order' },
            { method: 'GET', path: '/api/v1/orders', description: 'Track order status' }
          ]
        },
        {
          category: 'Social APIs',
          endpoints: [
            { method: 'GET', path: '/api/v1/feed', description: 'Get personalized feed' },
            { method: 'POST', path: '/api/v1/posts', description: 'Create new post' },
            { method: 'POST', path: '/api/v1/posts/:id/like', description: 'Like/engage with content' },
            { method: 'GET', path: '/api/v1/trending', description: 'Get trending content' }
          ]
        },
        {
          category: 'Streaming APIs',
          endpoints: [
            { method: 'POST', path: '/api/v1/streams/live', description: 'Start live stream' },
            { method: 'GET', path: '/api/v1/streams', description: 'List active streams' },
            { method: 'POST', path: '/api/v1/streams/:id/join', description: 'Join stream as viewer' },
            { method: 'POST', path: '/api/v1/streams/:id/gift', description: 'Send virtual gift' }
          ]
        },
        {
          category: 'AI APIs',
          endpoints: [
            { method: 'POST', path: '/api/v1/ai/recommend', description: 'Get AI recommendations' },
            { method: 'POST', path: '/api/v1/ai/moderate', description: 'Content moderation' },
            { method: 'POST', path: '/api/v1/ai/translate', description: 'Multi-language support' },
            { method: 'POST', path: '/api/v1/ai/personalize', description: 'Personalization engine' }
          ]
        }
      ]
    }
  };

  const bestPractices = {
    architecture: {
      title: 'Platform Architecture Best Practices',
      practices: [
        {
          name: 'Microservices Isolation',
          description: 'Each vertical runs independently for maximum reliability',
          implementation: `// Service mesh configuration
services:
  products:
    replicas: 10
    memory: 2Gi
    cpu: 1000m
    autoscaling:
      min: 5
      max: 50
      targetCPU: 70%
  
  posts:
    replicas: 20
    memory: 1Gi
    cpu: 500m
    rateLimit: 1000/min`,
          benefits: ['99.99% uptime', 'Independent scaling', 'Fault isolation']
        },
        {
          name: 'Event-Driven Architecture',
          description: 'Real-time updates across all platform components',
          implementation: `// Event streaming setup
const eventBus = ecosystem.events;

// Publish events
eventBus.publish('order.created', {
  orderId: 'ord_123',
  userId: 'usr_456',
  amount: 99.99
});

// Subscribe to events
eventBus.subscribe('order.*', async (event) => {
  await updateInventory(event);
  await notifyUser(event);
  await triggerRecommendations(event);
});`,
          benefits: ['Real-time sync', 'Loose coupling', 'Scalable architecture']
        },
        {
          name: 'Global CDN Distribution',
          description: 'Content delivered from 300+ edge locations',
          implementation: `// CDN configuration
cdn:
  providers:
    - cloudflare
    - fastly
  caching:
    static: 1 year
    api: 5 minutes
    dynamic: real-time
  optimization:
    images: auto-webp
    video: adaptive-bitrate`,
          benefits: ['<50ms latency', 'Reduced bandwidth costs', 'Better UX']
        }
      ]
    },
    performance: {
      title: 'Performance Optimization Guide',
      techniques: [
        {
          name: 'Lazy Loading & Code Splitting',
          description: 'Load only what users need, when they need it',
          impact: '70% faster initial load',
          code: `// React lazy loading
const Shop = lazy(() => import('./Shop'));
const Stream = lazy(() => import('./Stream'));
const Social = lazy(() => import('./Social'));

// Route-based code splitting
<Routes>
  <Route path="/shop" element={
    <Suspense fallback={<Loading />}>
      <Shop />
    </Suspense>
  } />
</Routes>`
        },
        {
          name: 'Real-time Data Synchronization',
          description: 'WebSocket connections for instant updates',
          impact: 'Zero-delay user experience',
          code: `// WebSocket connection
const ws = ecosystem.realtime.connect();

ws.on('product.updated', (data) => {
  updateProductDisplay(data);
});

ws.on('stream.started', (data) => {
  showLiveNotification(data);
});

ws.on('message.received', (data) => {
  appendToChat(data);
});`
        },
        {
          name: 'Intelligent Caching Strategy',
          description: 'Multi-layer caching for optimal performance',
          impact: '10x faster response times',
          code: `// Cache configuration
const cache = ecosystem.cache;

// Memory cache (L1)
cache.memory.set('user:123', userData, '5m');

// Redis cache (L2)
cache.redis.set('products:trending', products, '1h');

// CDN cache (L3)
cache.cdn.purge('/api/products/*');`
        }
      ]
    },
    security: {
      title: 'Security Best Practices',
      measures: [
        {
          name: 'Zero-Trust Architecture',
          description: 'Never trust, always verify - even internal services',
          implementation: ['mTLS between services', 'JWT token rotation', 'API rate limiting', 'DDoS protection']
        },
        {
          name: 'Data Encryption',
          description: 'End-to-end encryption for sensitive data',
          implementation: ['AES-256 at rest', 'TLS 1.3 in transit', 'Field-level encryption', 'Key rotation']
        },
        {
          name: 'Compliance & Privacy',
          description: 'GDPR, CCPA, and PCI DSS compliant',
          implementation: ['Data anonymization', 'Right to deletion', 'Audit logging', 'Consent management']
        }
      ]
    }
  };

  const caseStudies = {
    studies: [
      {
        id: 'fashionverse',
        name: 'FashionVerse',
        subtitle: 'From €2M to €200M in 18 months',
        industry: 'Fashion & Apparel',
        challenge: 'Traditional fashion retailer losing market share to social commerce platforms',
        solution: {
          platform: 'TikTok + Amazon hybrid for fashion',
          verticals: ['Products', 'Posts', 'Streams'],
          features: ['Virtual try-on', 'Style matching AI', 'Influencer collaborations']
        },
        implementation: {
          timeline: '8 weeks',
          team: '3 developers + 1 designer',
          investment: '€100K platform + €50K marketing'
        },
        results: {
          users: '5M active users',
          revenue: '€200M ARR',
          engagement: '3 hours daily average',
          conversion: '15% (up from 2%)',
          virality: '8.5 viral coefficient'
        },
        metrics: [
          { label: 'GMV Growth', value: '10,000%', period: '18 months' },
          { label: 'User Acquisition Cost', value: '€2', period: 'down from €50' },
          { label: 'Customer Lifetime Value', value: '€850', period: 'up from €75' },
          { label: 'Platform Valuation', value: '€1B', period: 'unicorn status' }
        ],
        quote: {
          text: 'We went from competing with Amazon to becoming the Amazon of fashion. Our users do not just shop - they create, share, and live fashion on our platform.',
          author: 'Sarah Chen',
          title: 'CEO, FashionVerse'
        }
      },
      {
        id: 'autoconnect',
        name: 'AutoConnect',
        subtitle: 'The automotive industry first social marketplace',
        industry: 'Automotive',
        challenge: 'Fragmented automotive market with dealers, parts suppliers, and enthusiasts on different platforms',
        solution: {
          platform: 'Complete automotive ecosystem',
          verticals: ['Automotive', 'Services', 'Streams', 'Posts'],
          features: ['VIN-based matching', 'Live car auctions', 'Mechanic booking', 'Racing streams']
        },
        implementation: {
          timeline: '10 weeks',
          team: '5 developers + 2 specialists',
          investment: '€150K platform + €100K partnerships'
        },
        results: {
          dealers: '15K verified dealers',
          revenue: '€450M GMV',
          transactions: '€1.2M daily',
          services: '50K mechanics',
          content: '100K daily posts'
        },
        metrics: [
          { label: 'Transaction Volume', value: '€450M', period: 'annually' },
          { label: 'Average Order Value', value: '€12,500', period: 'per transaction' },
          { label: 'Dealer Retention', value: '98%', period: 'annual' },
          { label: 'Market Share', value: '35%', period: 'in 12 months' }
        ],
        quote: {
          text: 'We unified an entire industry. Dealers, mechanics, parts suppliers, and enthusiasts - everyone is on AutoConnect now. It is not just a platform; it is the automotive ecosystem.',
          author: 'Marcus Weber',
          title: 'Founder, AutoConnect'
        }
      },
      {
        id: 'healthsphere',
        name: 'HealthSphere',
        subtitle: 'Revolutionizing healthcare with social wellness',
        industry: 'Healthcare & Wellness',
        challenge: 'Disconnected healthcare services with poor patient engagement',
        solution: {
          platform: 'Health social network + telemedicine + pharmacy',
          verticals: ['Services', 'Products', 'Posts', 'Streams'],
          features: ['Doctor consultations', 'Prescription delivery', 'Fitness challenges', 'Health tracking']
        },
        implementation: {
          timeline: '12 weeks',
          team: '6 developers + healthcare specialists',
          investment: '€200K platform + compliance'
        },
        results: {
          patients: '2M active users',
          doctors: '25K verified',
          consultations: '100K monthly',
          prescriptions: '€50M fulfilled',
          wellness: '85% engagement'
        },
        metrics: [
          { label: 'Patient Satisfaction', value: '4.9/5', period: 'average rating' },
          { label: 'Consultation Time', value: '5 min', period: 'average wait' },
          { label: 'Medication Adherence', value: '92%', period: 'up from 50%' },
          { label: 'Healthcare Costs', value: '-40%', period: 'per patient' }
        ],
        quote: {
          text: 'HealthSphere transformed how people think about health. It is not just about being sick - it is about being well, connected, and empowered.',
          author: 'Dr. Maria Rodriguez',
          title: 'Chief Medical Officer'
        }
      }
    ]
  };

  const implementationOptions = {
    web: {
      title: 'Web Platform Implementation',
      description: 'Modern web application with React/Next.js',
      stack: {
        frontend: ['React 18', 'Next.js 14', 'TypeScript', 'Tailwind CSS'],
        state: ['Redux Toolkit', 'React Query', 'Zustand'],
        realtime: ['WebSockets', 'Socket.io', 'Server-Sent Events'],
        deployment: ['Vercel', 'AWS CloudFront', 'Docker']
      },
      pricing: {
        basic: {
          name: 'Basic Web Platform',
          price: '€25,000',
          timeline: '4 weeks',
          includes: [
            'Responsive web application',
            'Core ecosystem features',
            'Basic customization',
            'Standard UI components',
            'OAuth authentication',
            'Basic analytics'
          ]
        },
        professional: {
          name: 'Professional Web Platform',
          price: '€50,000',
          timeline: '6 weeks',
          includes: [
            'Everything in Basic',
            'Custom UI/UX design',
            'Advanced features',
            'PWA capabilities',
            'Real-time updates',
            'A/B testing framework',
            'Advanced analytics'
          ]
        },
        enterprise: {
          name: 'Enterprise Web Platform',
          price: '€100,000+',
          timeline: '8-12 weeks',
          includes: [
            'Everything in Professional',
            'Custom architecture',
            'Microservices setup',
            'Multi-region deployment',
            'Advanced security',
            'Custom integrations',
            'Dedicated support'
          ]
        }
      }
    },
    mobile: {
      title: 'Mobile App Implementation',
      description: 'Native iOS and Android apps with Flutter',
      stack: {
        framework: ['Flutter 3.16', 'Dart 3.2'],
        state: ['Riverpod', 'GetX', 'Bloc'],
        native: ['Platform Channels', 'Native Modules'],
        backend: ['Firebase', 'Supabase', 'Custom APIs']
      },
      pricing: {
        basic: {
          name: 'Basic Mobile Apps',
          price: '€35,000',
          timeline: '6 weeks',
          includes: [
            'iOS & Android apps',
            'Core ecosystem features',
            'Standard UI design',
            'Push notifications',
            'Basic offline support',
            'App store deployment'
          ]
        },
        professional: {
          name: 'Professional Mobile Apps',
          price: '€75,000',
          timeline: '8 weeks',
          includes: [
            'Everything in Basic',
            'Custom UI/UX design',
            'Advanced animations',
            'Full offline mode',
            'Biometric authentication',
            'In-app purchases',
            'Deep linking'
          ]
        },
        enterprise: {
          name: 'Enterprise Mobile Apps',
          price: '€150,000+',
          timeline: '12-16 weeks',
          includes: [
            'Everything in Professional',
            'Custom native modules',
            'AR/VR features',
            'Advanced security',
            'MDM support',
            'White-label options',
            'Dedicated team'
          ]
        }
      }
    },
    fullstack: {
      title: 'Full-Stack Implementation',
      description: 'Complete web + mobile + backend solution',
      stack: {
        web: ['React/Next.js', 'TypeScript', 'GraphQL'],
        mobile: ['Flutter', 'React Native', 'Native'],
        backend: ['Node.js', 'Go', 'Python'],
        infrastructure: ['AWS/GCP', 'Kubernetes', 'Docker']
      },
      pricing: {
        startup: {
          name: 'Startup Package',
          price: '€75,000',
          timeline: '8 weeks',
          includes: [
            'Web application',
            'Mobile apps (iOS/Android)',
            'Backend infrastructure',
            'Basic customization',
            'Standard features',
            'Cloud deployment'
          ]
        },
        growth: {
          name: 'Growth Package',
          price: '€150,000',
          timeline: '12 weeks',
          includes: [
            'Everything in Startup',
            'Custom design system',
            'Advanced features',
            'Multi-language support',
            'Analytics dashboard',
            'Marketing tools',
            'Priority support'
          ]
        },
        enterprise: {
          name: 'Enterprise Package',
          price: '€300,000+',
          timeline: '16-20 weeks',
          includes: [
            'Everything in Growth',
            'Custom architecture',
            'Unlimited customization',
            'Multi-region setup',
            'Compliance features',
            'SLA guarantee',
            'Dedicated team',
            'Source code ownership'
          ]
        }
      }
    }
  };

  const migrationGuide = {
    title: 'Platform Migration Strategies',
    strategies: [
      {
        name: 'Data Migration',
        description: 'Seamlessly transfer existing data',
        steps: [
          'Export data from current platforms',
          'Transform to ecosystem format',
          'Validate data integrity',
          'Import with zero downtime'
        ],
        tools: ['ETL pipelines', 'Data validation', 'Rollback support']
      },
      {
        name: 'User Migration',
        description: 'Move users without friction',
        steps: [
          'Single sign-on integration',
          'Gradual feature rollout',
          'Incentivized onboarding',
          'Retention campaigns'
        ],
        tools: ['OAuth bridges', 'Migration wizards', 'Reward programs']
      },
      {
        name: 'SEO & Traffic',
        description: 'Maintain search rankings',
        steps: [
          '301 redirects setup',
          'Sitemap migration',
          'Schema markup',
          'Performance optimization'
        ],
        tools: ['SEO audit tools', 'Redirect managers', 'Performance monitors']
      }
    ]
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Resources
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/features">Features</Link>
            <Link href="/demo/use-cases">Use Cases</Link>
            <Link href="/demo/resources" style={{color: '#000', fontWeight: 700}}>Resources</Link>
            <Link href="/demo/platform-builder">Platform Builder</Link>
            <button className={styles.navCta}>Start Building</button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge}>
            Integration Guides • Best Practices • Case Studies • Implementation Packages
          </div>
          
          <h1 className={styles.heroTitle}>
            <span className={styles.heroGradient}>
              Everything You Need to Build Your Ecosystem
            </span>
          </h1>
          
          <p className={styles.heroSubtitle}>
            From technical documentation to proven strategies. Access comprehensive resources 
            that guide you from concept to launch. Production-ready code, enterprise best practices, 
            and real-world case studies from platforms generating millions in revenue.
          </p>

          <div className={styles.heroCta}>
            <button className={styles.primaryBtn}>
              Access Developer Portal →
            </button>
            <button className={styles.ghostBtn}>
              Download SDK
            </button>
          </div>
        </div>
      </section>

      {/* Resource Selector */}
      <section style={{background: '#f5f5f7', padding: '2rem 0'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{
            display: 'flex',
            gap: '1rem',
            overflowX: 'auto',
            padding: '1rem 0'
          }}>
            {[
              { id: 'integration', label: 'Integration Guide', initial: 'I' },
              { id: 'practices', label: 'Best Practices', initial: 'B' },
              { id: 'cases', label: 'Case Studies', initial: 'C' },
              { id: 'implementation', label: 'Implementation & Pricing', initial: 'P' },
              { id: 'migration', label: 'Migration Guide', initial: 'M' }
            ].map(resource => (
              <button
                key={resource.id}
                onClick={() => setActiveResource(resource.id)}
                style={{
                  padding: '1rem 2rem',
                  border: `2px solid ${activeResource === resource.id ? '#0a0a0a' : '#e5e5e7'}`,
                  borderRadius: '12px',
                  background: activeResource === resource.id ? '#0a0a0a' : 'white',
                  color: activeResource === resource.id ? 'white' : '#000',
                  cursor: 'pointer',
                  whiteSpace: 'nowrap',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '0.5rem',
                  fontSize: '1rem',
                  fontWeight: '600'
                }}
              >
                <span style={{
                  width: '28px',
                  height: '28px',
                  background: activeResource === resource.id ? 'white' : '#0a0a0a',
                  color: activeResource === resource.id ? '#0a0a0a' : 'white',
                  borderRadius: '6px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontWeight: '700',
                  fontSize: '0.875rem'
                }}>{resource.initial}</span>
                {resource.label}
              </button>
            ))}
          </div>
        </div>
      </section>

      {/* Integration Guide */}
      {activeResource === 'integration' && (
        <section style={{padding: '4rem 0'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2.5rem', marginBottom: '3rem', textAlign: 'center'}}>
              {integrationGuide.quickStart.title}
            </h2>

            {integrationGuide.quickStart.steps.map((step, idx) => (
              <div key={idx} style={{
                marginBottom: '3rem',
                padding: '2rem',
                background: 'white',
                borderRadius: '16px',
                border: '1px solid #e5e5e7'
              }}>
                <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '1rem'}}>
                  <h3 style={{fontSize: '1.5rem'}}>
                    Step {idx + 1}: {step.title}
                  </h3>
                  <span style={{
                    padding: '0.5rem 1rem',
                    background: '#0a0a0a',
                    color: 'white',
                    borderRadius: '20px',
                    fontSize: '0.875rem'
                  }}>
                    {step.timeEstimate}
                  </span>
                </div>
                <p style={{marginBottom: '1.5rem', color: '#666'}}>
                  {step.description}
                </p>
                <pre style={{
                  background: '#1e1e1e',
                  color: '#fff',
                  padding: '1.5rem',
                  borderRadius: '8px',
                  overflow: 'auto',
                  fontSize: '0.875rem'
                }}>
                  <code>{step.code}</code>
                </pre>
              </div>
            ))}

            {/* SDKs Section */}
            <div style={{marginTop: '4rem'}}>
              <h3 style={{fontSize: '2rem', marginBottom: '2rem'}}>
                {integrationGuide.sdks.title}
              </h3>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
                gap: '1.5rem'
              }}>
                {integrationGuide.sdks.languages.map((sdk, idx) => (
                  <div key={idx} style={{
                    padding: '1.5rem',
                    background: 'white',
                    borderRadius: '12px',
                    border: '1px solid #e5e5e7'
                  }}>
                    <h4 style={{fontSize: '1.25rem', marginBottom: '0.5rem'}}>
                      {sdk.name}
                    </h4>
                    <code style={{
                      display: 'block',
                      padding: '0.5rem',
                      background: '#f5f5f7',
                      borderRadius: '4px',
                      marginBottom: '1rem',
                      fontSize: '0.875rem'
                    }}>
                      {sdk.package}
                    </code>
                    <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '1rem'}}>
                      {sdk.size}
                    </div>
                    <ul style={{margin: 0, padding: '0 0 0 1.25rem'}}>
                      {sdk.features.map((feature, i) => (
                        <li key={i} style={{marginBottom: '0.25rem', fontSize: '0.875rem'}}>
                          {feature}
                        </li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </section>
      )}

      {/* Best Practices */}
      {activeResource === 'practices' && (
        <section style={{padding: '4rem 0'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            {/* Architecture */}
            <div style={{marginBottom: '4rem'}}>
              <h2 style={{fontSize: '2rem', marginBottom: '2rem'}}>
                {bestPractices.architecture.title}
              </h2>
              {bestPractices.architecture.practices.map((practice, idx) => (
                <div key={idx} style={{
                  marginBottom: '2rem',
                  padding: '2rem',
                  background: 'white',
                  borderRadius: '16px',
                  border: '1px solid #e5e5e7'
                }}>
                  <h3 style={{fontSize: '1.5rem', marginBottom: '0.5rem'}}>
                    {practice.name}
                  </h3>
                  <p style={{color: '#666', marginBottom: '1.5rem'}}>
                    {practice.description}
                  </p>
                  <pre style={{
                    background: '#f5f5f7',
                    padding: '1rem',
                    borderRadius: '8px',
                    marginBottom: '1rem',
                    fontSize: '0.875rem',
                    overflow: 'auto'
                  }}>
                    <code>{practice.implementation}</code>
                  </pre>
                  <div style={{display: 'flex', gap: '1rem'}}>
                    {practice.benefits.map((benefit, i) => (
                      <span key={i} style={{
                        padding: '0.5rem 1rem',
                        background: '#0a0a0a10',
                        color: '#0a0a0a',
                        borderRadius: '20px',
                        fontSize: '0.875rem',
                        fontWeight: '600'
                      }}>
                        {benefit}
                      </span>
                    ))}
                  </div>
                </div>
              ))}
            </div>

            {/* Performance */}
            <div style={{marginBottom: '4rem'}}>
              <h2 style={{fontSize: '2rem', marginBottom: '2rem'}}>
                {bestPractices.performance.title}
              </h2>
              {bestPractices.performance.techniques.map((technique, idx) => (
                <div key={idx} style={{
                  marginBottom: '2rem',
                  padding: '2rem',
                  background: 'white',
                  borderRadius: '16px',
                  border: '1px solid #e5e5e7'
                }}>
                  <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '1rem'}}>
                    <h3 style={{fontSize: '1.5rem'}}>
                      {technique.name}
                    </h3>
                    <span style={{
                      padding: '0.5rem 1rem',
                      background: '#FFD700',
                      color: '#000',
                      borderRadius: '20px',
                      fontSize: '0.875rem',
                      fontWeight: '600'
                    }}>
                      {technique.impact}
                    </span>
                  </div>
                  <p style={{color: '#666', marginBottom: '1.5rem'}}>
                    {technique.description}
                  </p>
                  <pre style={{
                    background: '#1e1e1e',
                    color: '#fff',
                    padding: '1rem',
                    borderRadius: '8px',
                    fontSize: '0.875rem',
                    overflow: 'auto'
                  }}>
                    <code>{technique.code}</code>
                  </pre>
                </div>
              ))}
            </div>

            {/* Security */}
            <div>
              <h2 style={{fontSize: '2rem', marginBottom: '2rem'}}>
                {bestPractices.security.title}
              </h2>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
                gap: '1.5rem'
              }}>
                {bestPractices.security.measures.map((measure, idx) => (
                  <div key={idx} style={{
                    padding: '1.5rem',
                    background: 'white',
                    borderRadius: '12px',
                    border: '1px solid #e5e5e7'
                  }}>
                    <h4 style={{fontSize: '1.25rem', marginBottom: '0.5rem'}}>
                      {measure.name}
                    </h4>
                    <p style={{color: '#666', marginBottom: '1rem'}}>
                      {measure.description}
                    </p>
                    <ul style={{margin: 0, padding: '0 0 0 1.25rem'}}>
                      {measure.implementation.map((item, i) => (
                        <li key={i} style={{marginBottom: '0.25rem', fontSize: '0.875rem'}}>
                          {item}
                        </li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </section>
      )}

      {/* Case Studies */}
      {activeResource === 'cases' && (
        <section style={{padding: '4rem 0'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2.5rem', marginBottom: '3rem', textAlign: 'center'}}>
              Platform Success Stories
            </h2>

            {caseStudies.studies.map((study, idx) => (
              <div key={idx} style={{
                marginBottom: '4rem',
                padding: '3rem',
                background: 'linear-gradient(135deg, #f5f5f7 0%, #ffffff 100%)',
                borderRadius: '20px',
                border: '2px solid #e5e5e7'
              }}>
                <div style={{marginBottom: '2rem'}}>
                  <span style={{
                    padding: '0.5rem 1rem',
                    background: '#0a0a0a',
                    color: 'white',
                    borderRadius: '20px',
                    fontSize: '0.875rem',
                    fontWeight: '600'
                  }}>
                    {study.industry}
                  </span>
                  <h3 style={{fontSize: '2.5rem', marginTop: '1rem'}}>
                    {study.name}
                  </h3>
                  <p style={{fontSize: '1.25rem', color: '#0a0a0a', fontWeight: '600'}}>
                    {study.subtitle}
                  </p>
                </div>

                <div style={{
                  display: 'grid',
                  gridTemplateColumns: '1fr 1fr',
                  gap: '2rem',
                  marginBottom: '2rem'
                }}>
                  <div>
                    <h4 style={{marginBottom: '1rem'}}>Challenge</h4>
                    <p style={{
                      padding: '1rem',
                      background: '#fff4f4',
                      borderRadius: '8px',
                      border: '1px solid #0a0a0a30'
                    }}>
                      {study.challenge}
                    </p>
                  </div>
                  <div>
                    <h4 style={{marginBottom: '1rem'}}>Solution</h4>
                    <div style={{
                      padding: '1rem',
                      background: '#f0fff4',
                      borderRadius: '8px',
                      border: '1px solid #0a0a0a30'
                    }}>
                      <div style={{marginBottom: '0.5rem'}}>
                        <strong>Platform:</strong> {study.solution.platform}
                      </div>
                      <div style={{marginBottom: '0.5rem'}}>
                        <strong>Verticals:</strong> {study.solution.verticals.join(', ')}
                      </div>
                      <div>
                        <strong>Key Features:</strong> {study.solution.features.join(', ')}
                      </div>
                    </div>
                  </div>
                </div>

                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
                  gap: '1.5rem',
                  marginBottom: '2rem'
                }}>
                  {study.metrics.map((metric, i) => (
                    <div key={i} style={{
                      textAlign: 'center',
                      padding: '1.5rem',
                      background: 'white',
                      borderRadius: '12px'
                    }}>
                      <div style={{
                        fontSize: '2rem',
                        fontWeight: '700',
                        color: '#0a0a0a',
                        marginBottom: '0.5rem'
                      }}>
                        {metric.value}
                      </div>
                      <div style={{fontSize: '0.875rem', fontWeight: '600', marginBottom: '0.25rem'}}>
                        {metric.label}
                      </div>
                      <div style={{fontSize: '0.75rem', color: '#666'}}>
                        {metric.period}
                      </div>
                    </div>
                  ))}
                </div>

                <blockquote style={{
                  margin: 0,
                  padding: '1.5rem',
                  background: 'linear-gradient(135deg, #0a0a0a10 0%, #0a0a0a05 100%)',
                  borderLeft: '4px solid #0a0a0a',
                  borderRadius: '8px'
                }}>
                  <p style={{fontStyle: 'italic', fontSize: '1.125rem', marginBottom: '1rem'}}>
                    "{study.quote.text}"
                  </p>
                  <footer>
                    <strong>{study.quote.author}</strong>, {study.quote.title}
                  </footer>
                </blockquote>
              </div>
            ))}
          </div>
        </section>
      )}

      {/* Implementation & Pricing */}
      {activeResource === 'implementation' && (
        <section style={{padding: '4rem 0'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2.5rem', marginBottom: '1rem', textAlign: 'center'}}>
              Implementation Packages & Pricing
            </h2>
            <p style={{fontSize: '1.25rem', color: '#666', textAlign: 'center', marginBottom: '3rem'}}>
              Choose your platform type and implementation package
            </p>

            {/* Implementation Type Selector */}
            <div style={{
              display: 'flex',
              justifyContent: 'center',
              gap: '1rem',
              marginBottom: '3rem'
            }}>
              {[
                { id: 'web', label: 'Web Platform', initial: 'W' },
                { id: 'mobile', label: 'Mobile Apps', initial: 'M' },
                { id: 'fullstack', label: 'Full-Stack Solution', initial: 'F' }
              ].map(impl => (
                <button
                  key={impl.id}
                  onClick={() => setSelectedImplementation(impl.id)}
                  style={{
                    padding: '1rem 2rem',
                    border: `2px solid ${selectedImplementation === impl.id ? '#0a0a0a' : '#e5e5e7'}`,
                    borderRadius: '12px',
                    background: selectedImplementation === impl.id ? '#0a0a0a' : 'white',
                    color: selectedImplementation === impl.id ? 'white' : '#000',
                    cursor: 'pointer',
                    display: 'flex',
                    alignItems: 'center',
                    gap: '0.5rem',
                    fontSize: '1rem',
                    fontWeight: '600'
                  }}
                >
                  <span style={{
                    width: '32px',
                    height: '32px',
                    background: selectedImplementation === impl.id ? 'white' : '#0a0a0a',
                    color: selectedImplementation === impl.id ? '#0a0a0a' : 'white',
                    borderRadius: '8px',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontWeight: '700',
                    fontSize: '1rem'
                  }}>{impl.initial}</span>
                  {impl.label}
                </button>
              ))}
            </div>

            {/* Selected Implementation Details */}
            <div>
              <h3 style={{fontSize: '2rem', marginBottom: '1rem'}}>
                {implementationOptions[selectedImplementation].title}
              </h3>
              <p style={{color: '#666', marginBottom: '2rem'}}>
                {implementationOptions[selectedImplementation].description}
              </p>

              {/* Tech Stack */}
              <div style={{
                padding: '1.5rem',
                background: '#f5f5f7',
                borderRadius: '12px',
                marginBottom: '3rem'
              }}>
                <h4 style={{marginBottom: '1rem'}}>Technology Stack</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
                  gap: '1rem'
                }}>
                  {Object.entries(implementationOptions[selectedImplementation].stack).map(([category, techs]) => (
                    <div key={category}>
                      <strong style={{textTransform: 'capitalize'}}>{category}:</strong>
                      <ul style={{margin: '0.5rem 0 0', padding: '0 0 0 1.25rem'}}>
                        {techs.map((tech, idx) => (
                          <li key={idx} style={{fontSize: '0.875rem', marginBottom: '0.25rem'}}>
                            {tech}
                          </li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              </div>

              {/* Pricing Tiers */}
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
                gap: '2rem'
              }}>
                {Object.entries(implementationOptions[selectedImplementation].pricing).map(([tier, details]) => (
                  <div key={tier} style={{
                    padding: '2rem',
                    background: tier === 'professional' ? 
                      'linear-gradient(135deg, #0a0a0a10 0%, #0a0a0a05 100%)' : 
                      'white',
                    borderRadius: '16px',
                    border: tier === 'professional' ? 
                      '2px solid #0a0a0a' : 
                      '1px solid #e5e5e7',
                    position: 'relative'
                  }}>
                    {tier === 'professional' && (
                      <div style={{
                        position: 'absolute',
                        top: '-12px',
                        left: '50%',
                        transform: 'translateX(-50%)',
                        padding: '0.25rem 1rem',
                        background: '#0a0a0a',
                        color: 'white',
                        borderRadius: '20px',
                        fontSize: '0.75rem',
                        fontWeight: '600'
                      }}>
                        MOST POPULAR
                      </div>
                    )}
                    
                    <h4 style={{fontSize: '1.5rem', marginBottom: '0.5rem'}}>
                      {details.name}
                    </h4>
                    
                    <div style={{marginBottom: '1rem'}}>
                      <span style={{fontSize: '2.5rem', fontWeight: '700'}}>
                        {details.price}
                      </span>
                      <span style={{color: '#666', marginLeft: '0.5rem'}}>
                        one-time
                      </span>
                    </div>
                    
                    <div style={{
                      padding: '0.5rem 0',
                      borderBottom: '1px solid #e5e5e7',
                      marginBottom: '1rem',
                      fontSize: '0.875rem',
                      color: '#666'
                    }}>
                      Delivery: {details.timeline}
                    </div>
                    
                    <ul style={{margin: 0, padding: '0 0 0 1.25rem', marginBottom: '1.5rem'}}>
                      {details.includes.map((feature, idx) => (
                        <li key={idx} style={{
                          marginBottom: '0.5rem',
                          fontSize: '0.875rem'
                        }}>
                          {feature}
                        </li>
                      ))}
                    </ul>
                    
                    <button style={{
                      width: '100%',
                      padding: '1rem',
                      background: tier === 'professional' ? '#0a0a0a' : 'white',
                      color: tier === 'professional' ? 'white' : '#0a0a0a',
                      border: tier === 'professional' ? 'none' : '2px solid #0a0a0a',
                      borderRadius: '8px',
                      fontSize: '1rem',
                      fontWeight: '600',
                      cursor: 'pointer'
                    }}>
                      Get Started →
                    </button>
                  </div>
                ))}
              </div>

              {/* Additional Costs */}
              <div style={{
                marginTop: '3rem',
                padding: '2rem',
                background: '#fff9e6',
                borderRadius: '16px',
                border: '2px solid #FFD700'
              }}>
                <h4 style={{marginBottom: '1rem'}}>Additional Costs & Revenue Model</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
                  gap: '2rem'
                }}>
                  <div>
                    <strong>Infrastructure Costs:</strong>
                    <ul style={{margin: '0.5rem 0 0', padding: '0 0 0 1.25rem'}}>
                      <li>€2,500-10,000/month based on scale</li>
                      <li>Includes hosting, CDN, databases</li>
                      <li>Auto-scaling with usage</li>
                    </ul>
                  </div>
                  <div>
                    <strong>Revenue Share:</strong>
                    <ul style={{margin: '0.5rem 0 0', padding: '0 0 0 1.25rem'}}>
                      <li>2.5% of platform revenue</li>
                      <li>Covers ongoing updates</li>
                      <li>24/7 support included</li>
                    </ul>
                  </div>
                  <div>
                    <strong>Optional Add-ons:</strong>
                    <ul style={{margin: '0.5rem 0 0', padding: '0 0 0 1.25rem'}}>
                      <li>Custom AI training: €10K</li>
                      <li>White-label branding: €5K</li>
                      <li>Priority support: €2K/month</li>
                    </ul>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>
      )}

      {/* Migration Guide */}
      {activeResource === 'migration' && (
        <section style={{padding: '4rem 0'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2.5rem', marginBottom: '3rem', textAlign: 'center'}}>
              {migrationGuide.title}
            </h2>

            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
              gap: '2rem'
            }}>
              {migrationGuide.strategies.map((strategy, idx) => (
                <div key={idx} style={{
                  padding: '2rem',
                  background: 'white',
                  borderRadius: '16px',
                  border: '1px solid #e5e5e7'
                }}>
                  <h3 style={{fontSize: '1.5rem', marginBottom: '1rem'}}>
                    {strategy.name}
                  </h3>
                  <p style={{color: '#666', marginBottom: '1.5rem'}}>
                    {strategy.description}
                  </p>
                  
                  <h4 style={{marginBottom: '1rem'}}>Migration Steps:</h4>
                  <ol style={{margin: '0 0 1.5rem', padding: '0 0 0 1.25rem'}}>
                    {strategy.steps.map((step, i) => (
                      <li key={i} style={{marginBottom: '0.5rem', fontSize: '0.875rem'}}>
                        {step}
                      </li>
                    ))}
                  </ol>
                  
                  <div style={{
                    padding: '1rem',
                    background: '#f5f5f7',
                    borderRadius: '8px'
                  }}>
                    <strong style={{fontSize: '0.875rem'}}>Tools & Support:</strong>
                    <div style={{display: 'flex', flexWrap: 'wrap', gap: '0.5rem', marginTop: '0.5rem'}}>
                      {strategy.tools.map((tool, i) => (
                        <span key={i} style={{
                          padding: '0.25rem 0.75rem',
                          background: 'white',
                          borderRadius: '20px',
                          fontSize: '0.75rem',
                          border: '1px solid #e5e5e7'
                        }}>
                          {tool}
                        </span>
                      ))}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </section>
      )}

      {/* CTA Section */}
      <section className={styles.ctaSection}>
        <h2>Ready to Build Your Platform?</h2>
        <p>Access all resources and start building your ecosystem today</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary}>
            Start Free Trial →
          </button>
          <button className={styles.ctaSecondary}>
            Book Technical Consultation
          </button>
        </div>
        <p style={{marginTop: '2rem', fontSize: '0.875rem', color: '#666'}}>
          Full documentation • Sample code • 24/7 support • Success guarantee
        </p>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          <div className={styles.footerBrand}>
            <h3>Developer Resources</h3>
            <p>Everything you need to build, launch, and scale your ecosystem</p>
          </div>
          <div className={styles.footerLinks}>
            <div>
              <h4>Documentation</h4>
              <a href="#integration">API Reference</a>
              <a href="#integration">SDK Guides</a>
              <a href="#integration">Code Examples</a>
              <a href="#integration">Webhooks</a>
            </div>
            <div>
              <h4>Resources</h4>
              <a href="#practices">Best Practices</a>
              <a href="#cases">Case Studies</a>
              <a href="#migration">Migration Guide</a>
              <a href="#implementation">Pricing</a>
            </div>
            <div>
              <h4>Support</h4>
              <a href="#">Developer Forum</a>
              <a href="#">Stack Overflow</a>
              <a href="#">GitHub</a>
              <a href="#">Status Page</a>
            </div>
            <div>
              <h4>Get Started</h4>
              <a href="#">Create Account</a>
              <a href="#">Download SDK</a>
              <a href="#">View Demo</a>
              <a href="#">Contact Sales</a>
            </div>
          </div>
        </div>
        <div className={styles.footerBottom}>
          <p>© 2024 Ecosystem Platform. Build the future. Own the platform.</p>
        </div>
      </footer>
    </div>
  );
}