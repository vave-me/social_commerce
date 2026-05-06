'use client';

import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from './EnhancedDemo.module.css';

export default function DemoPageContent() {
  const t = useTranslations('DemoPage');
  
  const [selectedVerticals, setSelectedVerticals] = useState([]);
  const [ecosystemName, setEcosystemName] = useState('');
  const [showEcosystemBuilder, setShowEcosystemBuilder] = useState(false);

  const [configStep, setConfigStep] = useState(1);
  const [selectedSocialFeatures, setSelectedSocialFeatures] = useState([]);
  const [selectedAIAgents, setSelectedAIAgents] = useState([]);
  const [selectedIntegrations, setSelectedIntegrations] = useState([]);
  const [selectedCoreModules, setSelectedCoreModules] = useState([]);
  
  // New configuration states
  const [deploymentType, setDeploymentType] = useState('fullstack');
  const [hostingProvider, setHostingProvider] = useState('aws');
  const [aiProvider, setAiProvider] = useState('deepseek');
  const [complianceOptions, setComplianceOptions] = useState([]);
  const [performanceLevel, setPerformanceLevel] = useState('optimized');
  const [supportTier, setSupportTier] = useState('standard');

  // Load saved configuration on mount
  useEffect(() => {
    const savedConfig = localStorage.getItem('ecosystemConfig');
    if (savedConfig) {
      try {
        const config = JSON.parse(savedConfig);
        setSelectedVerticals(config.selectedVerticals || []);
        setEcosystemName(config.ecosystemName || '');
        setSelectedSocialFeatures(config.selectedSocialFeatures || []);
        setSelectedAIAgents(config.selectedAIAgents || []);
        setSelectedIntegrations(config.selectedIntegrations || []);
        setSelectedCoreModules(config.selectedCoreModules || []);
        setDeploymentType(config.deploymentType || 'fullstack');
        setHostingProvider(config.hostingProvider || 'aws');
        setAiProvider(config.aiProvider || 'deepseek');
        setComplianceOptions(config.complianceOptions || []);
        setPerformanceLevel(config.performanceLevel || 'optimized');
        setSupportTier(config.supportTier || 'standard');
      } catch (e) {
        console.error('Failed to load saved configuration:', e);
      }
    }
  }, []);

  // Save configuration whenever it changes
  useEffect(() => {
    const config = {
      selectedVerticals,
      ecosystemName,
      selectedSocialFeatures,
      selectedAIAgents,
      selectedIntegrations,
      selectedCoreModules,
      deploymentType,
      hostingProvider,
      aiProvider,
      complianceOptions,
      performanceLevel,
      supportTier,
      savedAt: new Date().toISOString()
    };
    localStorage.setItem('ecosystemConfig', JSON.stringify(config));
  }, [
    selectedVerticals,
    ecosystemName,
    selectedSocialFeatures,
    selectedAIAgents,
    selectedIntegrations,
    selectedCoreModules,
    deploymentType,
    hostingProvider,
    aiProvider,
    complianceOptions,
    performanceLevel,
    supportTier
  ]);

  const verticals = [
    { 
      id: 'products', 
      name: 'Products Commerce', 
      price: '€15,000', 
      description: 'Enterprise multi-vendor marketplace supporting 100K+ SKUs with real-time inventory synchronization, dynamic pricing algorithms, and AI-powered catalog management',
      features: ['Multi-warehouse management', 'B2B/B2C hybrid support', 'Advanced search with Elasticsearch', 'Automated supplier onboarding']
    },
    { 
      id: 'posts', 
      name: 'Social Content Platform', 
      price: '€12,000', 
      description: 'Professional content distribution system with viral mechanics, supporting 1M+ daily posts with intelligent feed algorithms and content moderation',
      features: ['Content recommendation engine', 'Automated moderation AI', 'Trending detection algorithms', 'Creator analytics dashboard']
    },
    { 
      id: 'streams', 
      name: 'Enterprise Streaming Infrastructure', 
      price: '€18,000', 
      description: 'Broadcast-quality live streaming supporting 100K concurrent viewers with adaptive bitrate, DVR functionality, and real-time transcoding',
      features: ['Multi-CDN distribution', 'Live commerce integration', 'Stream recording and VOD', 'Interactive overlays and polls']
    },
    { 
      id: 'services', 
      name: 'Professional Services Exchange', 
      price: '€14,000', 
      description: 'B2B service marketplace with intelligent matching, automated scheduling, contract management, and integrated invoicing systems',
      features: ['Smart provider matching', 'Calendar synchronization', 'SLA management', 'Escrow payment protection']
    },
    { 
      id: 'properties', 
      name: 'Real Estate Platform', 
      price: '€16,000', 
      description: 'Complete property ecosystem with MLS integration, 3D virtual tours, mortgage calculators, and lead management systems',
      features: ['MLS data synchronization', 'Virtual staging tools', 'Document management', 'CRM integration']
    },
    { 
      id: 'automotive', 
      name: 'Automotive Marketplace', 
      price: '€17,000', 
      description: 'Vehicle trading platform with VIN decoding, condition reporting, dealer management, and financing integration',
      features: ['Vehicle history reports', 'Parts compatibility engine', 'Dealer inventory sync', 'Test drive scheduling']
    },
    { 
      id: 'deals', 
      name: 'Dynamic Deals Engine', 
      price: '€10,000', 
      description: 'Flash sale and group buying platform with countdown timers, inventory allocation, and viral sharing mechanics',
      features: ['Algorithmic pricing', 'Inventory reservation', 'Group formation logic', 'Referral tracking']
    },
    { 
      id: 'tickets', 
      name: 'Event Management Suite', 
      price: '€13,000', 
      description: 'Ticketing platform supporting 50K+ concurrent purchases with seat selection, dynamic pricing, and access control',
      features: ['Venue mapping tools', 'QR code validation', 'Waitlist management', 'Revenue optimization']
    },
    { 
      id: 'jobs', 
      name: 'Talent Acquisition Platform', 
      price: '€11,000', 
      description: 'ATS-integrated recruitment platform with AI matching, video interviews, and comprehensive applicant tracking',
      features: ['Resume parsing AI', 'Skill assessment tools', 'Interview scheduling', 'Compliance tracking']
    },
    { 
      id: 'custom', 
      name: 'Industry-Specific Vertical', 
      price: 'Custom Quote', 
      description: 'Tailored vertical for specialized industries: Healthcare, Finance, Education, Dating, or unique business models',
      features: ['Custom data models', 'Industry compliance', 'Specialized workflows', 'Domain-specific features'],
      custom: true 
    }
  ];

  const socialFeatures = [
    { 
      id: 'comments', 
      name: 'Enterprise Commentary System', 
      price: '€3,000', 
      description: 'Nested discussion threads with moderation queue, sentiment analysis, and spam detection supporting 10M+ comments',
      specs: 'Real-time updates, @mentions, rich media support'
    },
    { 
      id: 'messaging', 
      name: 'Secure Messaging Infrastructure', 
      price: '€5,000', 
      description: 'End-to-end encrypted messaging with group chats, file sharing, and presence indicators for 1M+ concurrent users',
      specs: 'WebRTC video calls, message history, offline sync'
    },
    { 
      id: 'likes', 
      name: 'Engagement Analytics Engine', 
      price: '€2,000', 
      description: 'Multi-reaction system with real-time counters, trending algorithms, and engagement scoring',
      specs: 'Custom reactions, engagement heatmaps, viral tracking'
    },
    { 
      id: 'reviews', 
      name: 'Trust & Review System', 
      price: '€4,000', 
      description: 'Verified purchase reviews with photo/video uploads, helpful voting, and automated quality scoring',
      specs: 'Review incentives, seller responses, fraud detection'
    },
    { 
      id: 'following', 
      name: 'Social Graph Infrastructure', 
      price: '€4,500', 
      description: 'Bidirectional relationship mapping with privacy controls, recommendation engine, and network analysis',
      specs: 'Interest-based matching, influence scoring, growth analytics'
    },
    { 
      id: 'sharing', 
      name: 'Viral Distribution Network', 
      price: '€3,500', 
      description: 'Omnichannel sharing with tracking pixels, referral attribution, and viral coefficient optimization',
      specs: 'Deep linking, social previews, share analytics'
    },
    { 
      id: 'stories', 
      name: 'Stories & Ephemeral Content', 
      price: '€6,000', 
      description: '24-hour disappearing content with AR filters, music, and interactive stickers',
      specs: 'Face filters, location tags, story highlights'
    },
    { 
      id: 'groups', 
      name: 'Groups & Communities', 
      price: '€5,500', 
      description: 'Private and public communities with roles, moderation tools, and activity feeds',
      specs: 'Member approval, group analytics, content moderation'
    },
    { 
      id: 'events', 
      name: 'Events & Virtual Meetups', 
      price: '€4,500', 
      description: 'Event creation, ticketing, RSVPs, and live streaming integration',
      specs: 'Calendar sync, reminder notifications, attendee management'
    },
    { 
      id: 'polls', 
      name: 'Interactive Polls & Voting', 
      price: '€2,500', 
      description: 'Real-time polling with multiple choice, ranking, and prediction markets',
      specs: 'Anonymous voting, result visualization, time-limited polls'
    },
    { 
      id: 'forums', 
      name: 'Discussion Forums & Q&A', 
      price: '€3,500', 
      description: 'Threaded discussions with best answer selection and reputation system',
      specs: 'Topic categorization, search, expert badges'
    },
    { 
      id: 'badges', 
      name: 'Gamification & Achievements', 
      price: '€3,000', 
      description: 'Points, badges, leaderboards, and milestone rewards',
      specs: 'Custom achievements, progress tracking, reward redemption'
    },
    { 
      id: 'live', 
      name: 'Live Audio Spaces', 
      price: '€5,000', 
      description: 'Clubhouse-style audio rooms with speakers, moderators, and audience',
      specs: 'Hand raising, stage management, recording capability'
    },
    { 
      id: 'dating', 
      name: 'Dating & Matching Features', 
      price: '€7,000', 
      description: 'Swipe matching, compatibility algorithms, and icebreakers',
      specs: 'Photo verification, safety features, video dates'
    },
    { 
      id: 'marketplace', 
      name: 'Social Commerce Hub', 
      price: '€6,000', 
      description: 'Peer-to-peer marketplace with escrow and dispute resolution',
      specs: 'Seller verification, shipping integration, ratings'
    },
    { 
      id: 'subscriptions', 
      name: 'Creator Subscriptions', 
      price: '€4,500', 
      description: 'Paid memberships with tiers, exclusive content, and recurring billing',
      specs: 'Subscriber perks, content gating, analytics'
    },
    { 
      id: 'tips', 
      name: 'Tipping & Donations', 
      price: '€3,500', 
      description: 'Direct creator support with super chats, gifts, and donations',
      specs: 'Virtual gifts, donation goals, supporter recognition'
    }
  ];

  const aiAgents = [
    { 
      id: 'assistant', 
      name: 'Cognitive AI Assistant', 
      price: '€8,000', 
      description: 'Multi-modal AI supporting 50+ languages with context awareness, learning capabilities, and 99.9% accuracy',
      capabilities: ['Natural language understanding', 'Predictive assistance', 'Task automation', 'Personalization engine']
    },
    { 
      id: 'scheduler', 
      name: 'Intelligent Scheduler', 
      price: '€6,000', 
      description: 'AI-powered scheduling with conflict resolution, resource optimization, and predictive planning',
      capabilities: ['Calendar optimization', 'Resource allocation', 'Demand forecasting', 'Automated rescheduling']
    },
    { 
      id: 'manager', 
      name: 'Autonomous Platform Manager', 
      price: '€10,000', 
      description: 'Self-managing AI system handling operations, scaling, optimization, and incident response',
      capabilities: ['Performance optimization', 'Anomaly detection', 'Cost optimization', 'Predictive maintenance']
    },
    { 
      id: 'moderator', 
      name: 'AI Content Moderator', 
      price: '€7,000', 
      description: 'Real-time content and behavior moderation with NSFW detection and toxicity filtering',
      capabilities: ['NSFW detection', 'Toxicity filtering', 'Spam detection', 'Policy enforcement']
    },
    { 
      id: 'analyst', 
      name: 'AI Business Analyst', 
      price: '€9,000', 
      description: 'Business intelligence AI providing insights, predictions, and strategic recommendations',
      capabilities: ['Predictive analytics', 'Trend analysis', 'Revenue optimization', 'Market insights']
    },
    { 
      id: 'recommender', 
      name: 'AI Recommendation Engine', 
      price: '€8,500', 
      description: 'Personalization AI with collaborative filtering and deep learning for discovery',
      capabilities: ['Personalized feeds', 'Product recommendations', 'Content discovery', 'Cross-selling']
    },
    { 
      id: 'translator', 
      name: 'AI Translator', 
      price: '€5,000', 
      description: 'Real-time translation for 100+ languages with cultural adaptation',
      capabilities: ['100+ languages', 'Real-time translation', 'Cultural adaptation', 'Voice translation']
    },
    { 
      id: 'sales', 
      name: 'AI Sales Agent', 
      price: '€11,000', 
      description: 'Automated sales with lead qualification, negotiation, and closing capabilities',
      capabilities: ['Lead qualification', 'Price negotiation', 'Upselling', 'Deal closing']
    },
    { 
      id: 'support', 
      name: 'AI Support Agent', 
      price: '€7,500', 
      description: '24/7 customer support automation with ticket routing and resolution',
      capabilities: ['Ticket automation', 'Issue resolution', 'Escalation handling', 'Knowledge base']
    },
    { 
      id: 'fraud', 
      name: 'AI Fraud Detection', 
      price: '€9,500', 
      description: 'Advanced fraud prevention with machine learning and pattern recognition',
      capabilities: ['Payment fraud detection', 'Account takeover prevention', 'Identity verification', 'Risk scoring']
    },
    { 
      id: 'seo', 
      name: 'AI SEO Optimizer', 
      price: '€6,500', 
      description: 'Automated SEO optimization with content generation and keyword research',
      capabilities: ['Content optimization', 'Keyword research', 'Meta generation', 'Schema markup']
    }
  ];

  const integrations = [
    { id: 'erp', name: 'ERP Integration', price: '€7,000', description: 'SAP, Oracle, Microsoft Dynamics connectors' },
    { id: 'google', name: 'Google Merchant', price: '€2,500', description: 'Product feed and shopping integration' },
    { id: 'email', name: 'Email Marketing', price: '€3,000', description: 'Campaign management and automation' },
    { id: 'media', name: 'Media Processing', price: '€4,000', description: 'Image and video optimization pipeline' },
    { id: 'geocoding', name: 'Location Services', price: '€2,000', description: 'Maps, geocoding, and radius search' },
    { id: 'newsletter', name: 'Newsletter System', price: '€2,500', description: 'Subscription management and distribution' },
    { id: 'support', name: 'Customer Support', price: '€5,000', description: 'Ticketing and helpdesk integration' },
    { id: 'payment', name: 'Payment Gateways', price: '€6,000', description: 'Stripe, PayPal, crypto integration' },
    { id: 'shipping', name: 'Shipping APIs', price: '€4,500', description: 'DHL, FedEx, UPS integration' },
    { id: 'tax', name: 'Tax Compliance', price: '€5,500', description: 'Global tax calculation and compliance' },
    { id: 'accounting', name: 'Accounting Systems', price: '€4,000', description: 'QuickBooks, Xero sync' },
    { id: 'crm', name: 'CRM Integration', price: '€5,000', description: 'Salesforce, HubSpot sync' },
    { id: 'analytics', name: 'Analytics Platforms', price: '€3,500', description: 'Google Analytics, Mixpanel' },
    { id: 'warehouse', name: 'Warehouse Management', price: '€6,500', description: 'WMS integration and automation' },
    { id: 'social', name: 'Social Media APIs', price: '€3,000', description: 'Facebook, Twitter, LinkedIn' },
    { id: 'sms', name: 'SMS Gateway', price: '€2,500', description: 'Twilio, Vonage integration' },
    { id: 'blockchain', name: 'Blockchain Integration', price: '€8,000', description: 'NFT, smart contracts' },
    { id: 'cdn', name: 'CDN Integration', price: '€3,500', description: 'Cloudflare, Akamai, Fastly' },
    { id: 'backup', name: 'Backup Services', price: '€4,000', description: 'Automated backup solutions' },
    { id: 'monitoring', name: 'Monitoring Tools', price: '€3,000', description: 'Datadog, New Relic, Sentry' },
    { id: 'affiliate', name: 'Affiliate Networks', price: '€4,500', description: 'Commission tracking and management' }
  ];

  const coreModules = [
    { id: 'users', name: 'User Management', price: 'Included', description: 'Authentication, profiles, and permissions', required: true },
    { id: 'payments', name: 'Payment Processing', price: 'Included', description: 'Multi-gateway payment orchestration', required: true },
    { id: 'categories', name: 'Taxonomy System', price: 'Included', description: 'Hierarchical categorization', required: true },
    { id: 'notifications', name: 'Notification Engine', price: 'Included', description: 'Multi-channel notifications', required: true },
    { id: 'baskets', name: 'Shopping Cart', price: '€3,000', description: 'Persistent cart management' },
    { id: 'wishlists', name: 'Wishlists', price: '€2,000', description: 'Save for later functionality' },
    { id: 'ordering', name: 'Order Management', price: '€5,000', description: 'Complete order lifecycle' },
    { id: 'inventory', name: 'Inventory Control', price: '€4,000', description: 'Stock management and tracking' }
  ];
  
  const infrastructurePlans = {
    starter: { name: 'Starter', users: '100K', cost: '€2,500/month' },
    growth: { name: 'Growth', users: '1M', cost: '€5,000/month' },
    scale: { name: 'Scale', users: '10M+', cost: '€10,000/month' },
    enterprise: { name: 'Enterprise', users: 'Unlimited', cost: 'Custom' }
  };

  const deploymentOptions = [
    { id: 'cloud', name: 'Cloud Deployment', description: 'Fully managed on our infrastructure' },
    { id: 'onprem', name: 'On-Premise', description: 'Deploy on your infrastructure' },
    { id: 'hybrid', name: 'Hybrid Cloud', description: 'Mix of cloud and on-premise' },
    { id: 'multicloud', name: 'Multi-Cloud', description: 'Deploy across multiple providers' }
  ];

  const hostingProviders = [
    { id: 'aws', name: 'AWS', description: 'Amazon Web Services' },
    { id: 'gcp', name: 'Google Cloud', description: 'Google Cloud Platform' },
    { id: 'azure', name: 'Microsoft Azure', description: 'Microsoft cloud' },
    { id: 'alibaba', name: 'Alibaba Cloud', description: 'Asian markets focus' },
    { id: 'custom', name: 'Custom Infrastructure', description: 'Your own servers' }
  ];

  const aiProviderOptions = [
    { id: 'openai', name: 'OpenAI GPT-4', description: 'Most advanced, highest cost' },
    { id: 'anthropic', name: 'Claude 3', description: 'Balanced performance' },
    { id: 'deepseek', name: 'DeepSeek', description: 'Cost-effective, fast' },
    { id: 'llama', name: 'Llama 3', description: 'Open source, customizable' },
    { id: 'custom', name: 'Custom Models', description: 'Your trained models' }
  ];

  const performanceTiers = [
    { id: 'starter', name: 'Starter', description: 'Up to 10K users', multiplier: 1 },
    { id: 'growth', name: 'Growth', description: 'Up to 100K users', multiplier: 1.5 },
    { id: 'scale', name: 'Scale', description: 'Up to 1M users', multiplier: 2 },
    { id: 'enterprise', name: 'Enterprise', description: '10M+ users', multiplier: 3 }
  ];

  const supportTiers = [
    { id: 'basic', name: 'Basic Support', description: 'Business hours', price: '€500/mo' },
    { id: 'standard', name: 'Standard Support', description: '24/5 support', price: '€1,500/mo' },
    { id: 'premium', name: 'Premium Support', description: '24/7 + SLA', price: '€3,000/mo' },
    { id: 'enterprise', name: 'Enterprise Support', description: 'Dedicated team', price: '€10,000/mo' }
  ];

  const calculateTotalPrice = () => {
    let total = 0;
    
    // Add verticals
    selectedVerticals.forEach(id => {
      const vertical = verticals.find(v => v.id === id);
      if (vertical && !vertical.custom) {
        total += parseInt(vertical.price.replace(/[^0-9]/g, ''));
      }
    });
    
    // Add social features
    selectedSocialFeatures.forEach(id => {
      const feature = socialFeatures.find(f => f.id === id);
      if (feature) {
        total += parseInt(feature.price.replace(/[^0-9]/g, ''));
      }
    });
    
    // Add AI agents
    selectedAIAgents.forEach(id => {
      const agent = aiAgents.find(a => a.id === id);
      if (agent) {
        total += parseInt(agent.price.replace(/[^0-9]/g, ''));
      }
    });
    
    // Add integrations
    selectedIntegrations.forEach(id => {
      const integration = integrations.find(i => i.id === id);
      if (integration) {
        total += parseInt(integration.price.replace(/[^0-9]/g, ''));
      }
    });
    
    // Add core modules
    selectedCoreModules.forEach(id => {
      const module = coreModules.find(m => m.id === id);
      if (module && module.price !== 'Included') {
        total += parseInt(module.price.replace(/[^0-9]/g, ''));
      }
    });
    
    return total;
  };

  const ecosystemExamples = [
    {
      name: 'CarTok',
      description: 'TikTok for Automotive',
      verticals: ['automotive', 'streams', 'posts', 'services'],
      users: '2M+',
      gmv: '€75M',
      growth: '300%'
    },
    {
      name: 'FoodGram',
      description: 'Instagram for Food',
      verticals: ['posts', 'products', 'services', 'streams'],
      users: '500K',
      gmv: '€50M',
      growth: '250%'
    },
    {
      name: 'PropertyBook',
      description: 'Facebook for Real Estate',
      verticals: ['properties', 'posts', 'services', 'products'],
      users: '300K',
      gmv: '€2B',
      growth: '400%'
    }
  ];

  const toggleVertical = (id) => {
    setSelectedVerticals(prev => 
      prev.includes(id) 
        ? prev.filter(v => v !== id)
        : [...prev, id]
    );
  };

  const calculateEcosystemPower = () => {
    const base = selectedVerticals.length;
    return base > 0 ? Math.pow(base, 2) : 0;
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Ecosystem OS
          </div>
          
          <div className={styles.navLinks}>
            <a href="#builder">Build Ecosystem</a>
            <a href="#examples">Success Stories</a>
            <Link href="/demo/commerce">Commerce</Link>
            <Link href="/demo/social">Social Builder</Link>
            <Link href="/demo/infrastructure">Infrastructure</Link>
            <Link href="/demo/intelligence">AI Trinity</Link>
            <Link href="/demo/verticals">Verticals</Link>
            <button className={styles.navCta}>Create Your TikTok</button>
          </div>
        </div>
      </nav>

      {/* Revolutionary Hero Section */}
      <section className={styles.hero}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge}>
            Don't Use TikTok. BE TikTok. • 40+ Microservices • 9 Verticals • ∞ Possibilities
          </div>
          
          <h1 className={styles.heroTitle}>
            <span className={styles.heroGradient}>
              Create Your Own TikTok, Facebook, or Instagram
            </span>
          </h1>
          
          <p className={styles.heroSubtitle}>
            Stop losing customers to social media. Build your own social platform specialized 
            for your industry. Every business becomes an ecosystem. Every product becomes content. 
            Every user becomes a creator. You own everything.
          </p>

          <div className={styles.heroCta}>
            <button 
              className={styles.primaryBtn}
              onClick={() => setShowEcosystemBuilder(true)}
            >
              Build Your Ecosystem in 8 Weeks →
            </button>
            <button className={styles.ghostBtn}>
              See Live Ecosystems
            </button>
          </div>

          <div className={styles.heroMetrics}>
            <div className={styles.metric}>
              <div className={styles.metricValue}>40+</div>
              <div className={styles.metricLabel}>Microservices</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>9</div>
              <div className={styles.metricLabel}>Verticals</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>∞</div>
              <div className={styles.metricLabel}>Ecosystems</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>8 weeks</div>
              <div className={styles.metricLabel}>To Launch</div>
            </div>
          </div>
        </div>
      </section>

      {/* The Problem & Solution */}
      <section className={styles.problemSection}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>The Revolution</span>
          <h2>Stop Being a Guest. Become the Host.</h2>
          <p>Every business faces the same problem. We solved it forever.</p>
        </div>

        <div style={{
          display: 'grid',
          gridTemplateColumns: '1fr 1fr',
          gap: '2rem',
          maxWidth: '1200px',
          margin: '4rem auto',
          padding: '0 2rem'
        }}>
          {/* Problem Side */}
          <div style={{
            padding: '2.5rem',
            background: 'linear-gradient(180deg, #fafafa 0%, #f5f5f5 100%)',
            borderRadius: '20px',
            border: '1px solid #e5e5e7',
            position: 'relative'
          }}>
            {/* Subtle indicator */}
            <div style={{
              position: 'absolute',
              top: 0,
              left: 0,
              right: 0,
              height: '3px',
              background: 'linear-gradient(90deg, #d0d0d0 0%, #e5e5e7 100%)',
              borderRadius: '20px 20px 0 0'
            }}></div>
            
            <div style={{
              display: 'flex',
              alignItems: 'center',
              gap: '0.75rem',
              marginBottom: '1.5rem'
            }}>
              <div style={{
                width: '8px',
                height: '8px',
                borderRadius: '50%',
                background: '#8a8a8a'
              }}></div>
              <h3 style={{
                fontSize: '1.5rem',
                fontWeight: '700',
                color: '#2a2a2a',
                margin: 0
              }}>
                The Hidden Tax of Platform Dependency
              </h3>
            </div>
            
            <ul style={{listStyle: 'none', padding: 0, margin: 0}}>
              {[
                { platform: 'TikTok Strategy', consequence: 'They own your audience' },
                { platform: 'Instagram Sales', consequence: 'They control your data' },
                { platform: 'Facebook Ads', consequence: 'They change the rules' },
                { platform: 'Amazon Listing', consequence: 'They become your competitor' },
              ].map((item, idx) => (
                <li key={idx} style={{
                  padding: '1rem',
                  marginBottom: '0.75rem',
                  background: 'white',
                  borderRadius: '10px',
                  border: '1px solid #f0f0f0',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '1rem',
                  transition: 'all 0.2s ease'
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.transform = 'translateX(-4px)';
                  e.currentTarget.style.borderColor = '#d0d0d0';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.transform = 'translateX(0)';
                  e.currentTarget.style.borderColor = '#f0f0f0';
                }}>
                  <span style={{
                    fontSize: '0.9375rem',
                    fontWeight: '600',
                    color: '#4a4a4a',
                    minWidth: '120px'
                  }}>
                    {item.platform}
                  </span>
                  <span style={{
                    fontSize: '1.25rem',
                    color: '#d0d0d0'
                  }}>→</span>
                  <span style={{
                    fontSize: '0.875rem',
                    color: '#8a8a8a',
                    fontStyle: 'italic'
                  }}>
                    {item.consequence}
                  </span>
                </li>
              ))}
              
              {/* Result Box */}
              <li style={{
                marginTop: '1.5rem',
                padding: '1.25rem',
                background: 'linear-gradient(135deg, rgba(0,0,0,0.03) 0%, rgba(0,0,0,0.01) 100%)',
                borderRadius: '12px',
                border: '1px solid #e5e5e7'
              }}>
                <div style={{
                  fontSize: '0.75rem',
                  fontWeight: '700',
                  color: '#8a8a8a',
                  textTransform: 'uppercase',
                  letterSpacing: '0.1em',
                  marginBottom: '0.5rem'
                }}>
                  Current Reality
                </div>
                <div style={{
                  fontSize: '0.9375rem',
                  color: '#4a4a4a',
                  lineHeight: 1.5
                }}>
                  Zero ownership • Zero control • Shrinking margins • Platform risk
                </div>
              </li>
            </ul>
          </div>

          {/* Solution Side */}
          <div style={{
            padding: '2.5rem',
            background: 'linear-gradient(180deg, #ffffff 0%, #fafafa 100%)',
            borderRadius: '20px',
            border: '2px solid #0a0a0a',
            position: 'relative',
            boxShadow: '0 8px 24px rgba(0,0,0,0.08)'
          }}>
            {/* Premium indicator */}
            <div style={{
              position: 'absolute',
              top: 0,
              left: 0,
              right: 0,
              height: '3px',
              background: 'linear-gradient(90deg, #0a0a0a 0%, #2a2a2a 100%)',
              borderRadius: '20px 20px 0 0'
            }}></div>
            
            <div style={{
              display: 'flex',
              alignItems: 'center',
              gap: '0.75rem',
              marginBottom: '1.5rem'
            }}>
              <div style={{
                width: '8px',
                height: '8px',
                borderRadius: '50%',
                background: '#0a0a0a'
              }}></div>
              <h3 style={{
                fontSize: '1.5rem',
                fontWeight: '700',
                color: '#0a0a0a',
                margin: 0
              }}>
                Your Platform. Your Rules. Your Revenue.
              </h3>
            </div>
            
            <ul style={{listStyle: 'none', padding: 0, margin: 0}}>
              {[
                { action: 'Your TikTok', benefit: 'You own every follower' },
                { action: 'Your Instagram', benefit: 'You keep all data' },
                { action: 'Your Facebook', benefit: 'You control algorithms' },
                { action: 'Your Amazon', benefit: 'You set the terms' },
              ].map((item, idx) => (
                <li key={idx} style={{
                  padding: '1rem',
                  marginBottom: '0.75rem',
                  background: 'linear-gradient(135deg, rgba(10,10,10,0.02) 0%, rgba(10,10,10,0.01) 100%)',
                  borderRadius: '10px',
                  border: '1px solid #e5e5e7',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '1rem',
                  transition: 'all 0.2s ease'
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.transform = 'translateX(4px)';
                  e.currentTarget.style.borderColor = '#0a0a0a';
                  e.currentTarget.style.background = 'linear-gradient(135deg, rgba(10,10,10,0.04) 0%, rgba(10,10,10,0.02) 100%)';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.transform = 'translateX(0)';
                  e.currentTarget.style.borderColor = '#e5e5e7';
                  e.currentTarget.style.background = 'linear-gradient(135deg, rgba(10,10,10,0.02) 0%, rgba(10,10,10,0.01) 100%)';
                }}>
                  <span style={{
                    fontSize: '0.9375rem',
                    fontWeight: '600',
                    color: '#0a0a0a',
                    minWidth: '120px'
                  }}>
                    {item.action}
                  </span>
                  <span style={{
                    fontSize: '1.25rem',
                    color: '#4a4a4a'
                  }}>→</span>
                  <span style={{
                    fontSize: '0.875rem',
                    color: '#2a2a2a',
                    fontWeight: '500'
                  }}>
                    {item.benefit}
                  </span>
                </li>
              ))}
              
              {/* Result Box */}
              <li style={{
                marginTop: '1.5rem',
                padding: '1.25rem',
                background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
                borderRadius: '12px',
                color: 'white'
              }}>
                <div style={{
                  fontSize: '0.75rem',
                  fontWeight: '700',
                  textTransform: 'uppercase',
                  letterSpacing: '0.1em',
                  marginBottom: '0.5rem',
                  opacity: 0.8
                }}>
                  Your Future
                </div>
                <div style={{
                  fontSize: '0.9375rem',
                  lineHeight: 1.5
                }}>
                  100% ownership • Total control • Maximum margins • Zero platform risk
                </div>
              </li>
            </ul>
          </div>
        </div>
      </section>

      {/* Interactive Ecosystem Builder */}
      <section className={styles.ecosystemBuilder} id="builder">
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>Enterprise Ecosystem Configuration</span>
          <h2>Configure Your Digital Ecosystem</h2>
          <p>One-time implementation fee + Infrastructure costs (€2.5K-10K/month) + 2.5% revenue share</p>
        </div>

        <div style={{
          maxWidth: '1400px',
          margin: '3rem auto',
          padding: '0 2rem'
        }}>
          {/* Pricing Overview */}
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
            gap: '1.5rem',
            marginBottom: '3rem'
          }}>
            <div style={{
              padding: '1.5rem',
              background: '#fff',
              borderRadius: '12px',
              border: '2px solid #e5e5e7',
              textAlign: 'center'
            }}>
              <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                ONE-TIME SETUP
              </div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#000'}}>
                €50K - €200K
              </div>
              <p style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
                Implementation & configuration based on selected modules
              </p>
            </div>
            
            <div style={{
              padding: '1.5rem',
              background: '#fff',
              borderRadius: '12px',
              border: '2px solid #0a0a0a',
              textAlign: 'center'
            }}>
              <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                INFRASTRUCTURE
              </div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#0a0a0a'}}>
                €2.5K - €10K/mo
              </div>
              <p style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
                Scales with your user base from 100K to 10M+ users
              </p>
            </div>
            
            <div style={{
              padding: '1.5rem',
              background: '#fff',
              borderRadius: '12px',
              border: '2px solid #e5e5e7',
              textAlign: 'center'
            }}>
              <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                REVENUE SHARE
              </div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#000'}}>
                2.5% GMV
              </div>
              <p style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
                Success-based pricing - only pay when you earn
              </p>
            </div>
          </div>

          {/* Progress Steps */}
          <div style={{
            display: 'flex',
            justifyContent: 'space-between',
            marginBottom: '3rem',
            position: 'relative'
          }}>
            <div style={{
              position: 'absolute',
              top: '20px',
              left: '10%',
              right: '10%',
              height: '2px',
              background: '#e5e5e7',
              zIndex: 0
            }}></div>
            {[
              { num: 1, label: 'Core Verticals' },
              { num: 2, label: 'Social Features' },
              { num: 3, label: 'AI Capabilities' },
              { num: 4, label: 'Integrations' },
              { num: 5, label: 'Core Modules' },
              { num: 6, label: 'Deployment' },
              { num: 7, label: 'Advanced Options' }
            ].map((step) => (
              <div key={step.num} style={{
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                position: 'relative',
                zIndex: 1,
                cursor: 'pointer'
              }} onClick={() => setConfigStep(step.num)}>
                <div style={{
                  width: '40px',
                  height: '40px',
                  borderRadius: '50%',
                  background: configStep >= step.num ? '#000' : '#fff',
                  border: `2px solid ${configStep >= step.num ? '#000' : '#e5e5e7'}`,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  color: configStep >= step.num ? '#fff' : '#666',
                  fontWeight: '600'
                }}>
                  {step.num}
                </div>
                <span style={{
                  marginTop: '0.5rem',
                  fontSize: '0.875rem',
                  color: configStep === step.num ? '#000' : '#666'
                }}>
                  {step.label}
                </span>
              </div>
            ))}
          </div>

          {/* Step 1: Verticals */}
          {configStep === 1 && (
            <div>
              <h3 style={{marginBottom: '1rem'}}>Step 1: Select Core Verticals</h3>
              <p style={{color: '#666', marginBottom: '2rem'}}>
                One-time implementation fee per vertical. Choose the modules that will power your ecosystem.
              </p>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
                gap: '1rem',
                marginBottom: '3rem'
              }}>
                {verticals.map(vertical => (
                  <div
                    key={vertical.id}
                    onClick={() => toggleVertical(vertical.id)}
                    style={{
                      padding: '1.5rem',
                      border: `2px solid ${selectedVerticals.includes(vertical.id) ? '#000' : '#e5e5e7'}`,
                      borderRadius: '8px',
                      cursor: 'pointer',
                      background: selectedVerticals.includes(vertical.id) ? '#f5f5f7' : '#fff',
                      transition: 'all 0.3s'
                    }}
                  >
                    <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem'}}>
                      <h4 style={{margin: 0}}>{vertical.name}</h4>
                      <span style={{
                        fontWeight: '600',
                        color: vertical.custom ? '#666' : '#000'
                      }}>
                        {vertical.price}
                      </span>
                    </div>
                    <p style={{fontSize: '0.875rem', color: '#666', margin: 0}}>
                      {vertical.description}
                    </p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Step 2: Social Features */}
          {configStep === 2 && (
            <div>
              <h3 style={{marginBottom: '2rem'}}>Step 2: Social & Engagement Features</h3>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
                gap: '1rem',
                marginBottom: '3rem'
              }}>
                {socialFeatures.map(feature => (
                  <div
                    key={feature.id}
                    onClick={() => {
                      setSelectedSocialFeatures(prev =>
                        prev.includes(feature.id)
                          ? prev.filter(f => f !== feature.id)
                          : [...prev, feature.id]
                      );
                    }}
                    style={{
                      padding: '1.5rem',
                      border: `2px solid ${selectedSocialFeatures.includes(feature.id) ? '#000' : '#e5e5e7'}`,
                      borderRadius: '8px',
                      cursor: 'pointer',
                      background: selectedSocialFeatures.includes(feature.id) ? '#f5f5f7' : '#fff',
                      transition: 'all 0.3s'
                    }}
                  >
                    <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem'}}>
                      <h4 style={{margin: 0}}>{feature.name}</h4>
                      <span style={{fontWeight: '600', color: '#000'}}>
                        {feature.price}
                      </span>
                    </div>
                    <p style={{fontSize: '0.875rem', color: '#666', margin: 0}}>
                      {feature.description}
                    </p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Step 3: AI Agents */}
          {configStep === 3 && (
            <div>
              <h3 style={{marginBottom: '2rem'}}>Step 3: AI Intelligence Layer</h3>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
                gap: '1.5rem',
                marginBottom: '3rem'
              }}>
                {aiAgents.map(agent => (
                  <div
                    key={agent.id}
                    onClick={() => {
                      setSelectedAIAgents(prev =>
                        prev.includes(agent.id)
                          ? prev.filter(a => a !== agent.id)
                          : [...prev, agent.id]
                      );
                    }}
                    style={{
                      padding: '2rem',
                      border: `2px solid ${selectedAIAgents.includes(agent.id) ? '#000' : '#e5e5e7'}`,
                      borderRadius: '8px',
                      cursor: 'pointer',
                      background: selectedAIAgents.includes(agent.id) ? '#f5f5f7' : '#fff',
                      transition: 'all 0.3s'
                    }}
                  >
                    <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '1rem'}}>
                      <h4 style={{margin: 0, fontSize: '1.25rem'}}>{agent.name}</h4>
                      <span style={{fontWeight: '600', color: '#0a0a0a', fontSize: '1.125rem'}}>
                        {agent.price}
                      </span>
                    </div>
                    <p style={{fontSize: '0.9375rem', color: '#666', margin: 0}}>
                      {agent.description}
                    </p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Step 4: Integrations */}
          {configStep === 4 && (
            <div>
              <h3 style={{marginBottom: '2rem'}}>Step 4: Enterprise Integrations</h3>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
                gap: '1rem',
                marginBottom: '3rem'
              }}>
                {integrations.map(integration => (
                  <div
                    key={integration.id}
                    onClick={() => {
                      setSelectedIntegrations(prev =>
                        prev.includes(integration.id)
                          ? prev.filter(i => i !== integration.id)
                          : [...prev, integration.id]
                      );
                    }}
                    style={{
                      padding: '1.5rem',
                      border: `2px solid ${selectedIntegrations.includes(integration.id) ? '#000' : '#e5e5e7'}`,
                      borderRadius: '8px',
                      cursor: 'pointer',
                      background: selectedIntegrations.includes(integration.id) ? '#f5f5f7' : '#fff',
                      transition: 'all 0.3s'
                    }}
                  >
                    <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem'}}>
                      <h4 style={{margin: 0}}>{integration.name}</h4>
                      <span style={{fontWeight: '600', color: '#000'}}>
                        {integration.price}
                      </span>
                    </div>
                    <p style={{fontSize: '0.875rem', color: '#666', margin: 0}}>
                      {integration.description}
                    </p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Step 5: Core Modules */}
          {configStep === 5 && (
            <div>
              <h3 style={{marginBottom: '2rem'}}>Step 5: Core Platform Modules</h3>
              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
                gap: '1rem',
                marginBottom: '3rem'
              }}>
                {coreModules.map(module => (
                  <div
                    key={module.id}
                    onClick={() => {
                      if (!module.required) {
                        setSelectedCoreModules(prev =>
                          prev.includes(module.id)
                            ? prev.filter(m => m !== module.id)
                            : [...prev, module.id]
                        );
                      }
                    }}
                    style={{
                      padding: '1.5rem',
                      border: `2px solid ${module.required || selectedCoreModules.includes(module.id) ? '#000' : '#e5e5e7'}`,
                      borderRadius: '8px',
                      cursor: module.required ? 'default' : 'pointer',
                      background: module.required ? '#f0f0f0' : selectedCoreModules.includes(module.id) ? '#f5f5f7' : '#fff',
                      transition: 'all 0.3s',
                      opacity: module.required ? 0.9 : 1
                    }}
                  >
                    <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem'}}>
                      <h4 style={{margin: 0}}>{module.name}</h4>
                      <span style={{
                        fontWeight: '600',
                        color: module.price === 'Included' ? '#666' : '#000'
                      }}>
                        {module.price}
                      </span>
                    </div>
                    <p style={{fontSize: '0.875rem', color: '#666', margin: 0}}>
                      {module.description}
                    </p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Step 6: Deployment Configuration */}
          {configStep === 6 && (
            <div>
              <h3 style={{marginBottom: '2rem'}}>Step 6: Deployment & Infrastructure</h3>
              
              {/* Deployment Type */}
              <div style={{marginBottom: '3rem'}}>
                <h4 style={{marginBottom: '1rem'}}>Deployment Model</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
                  gap: '1rem'
                }}>
                  {[
                    {
                      id: 'backend',
                      name: 'Backend Only',
                      price: 'Base Price',
                      description: 'Headless API infrastructure with complete backend services, ready for your custom frontend implementation',
                      features: ['REST & GraphQL APIs', 'WebSocket support', 'Complete documentation', 'SDKs included']
                    },
                    {
                      id: 'web',
                      name: 'Backend + Web Application',
                      price: '+€25,000',
                      description: 'Full backend infrastructure plus production-ready React/Next.js web application with responsive design',
                      features: ['Progressive Web App', 'Server-side rendering', 'SEO optimized', 'WCAG 2.1 compliant']
                    },
                    {
                      id: 'mobile',
                      name: 'Backend + Mobile Apps',
                      price: '+€35,000',
                      description: 'Complete backend with native iOS and Android applications built with Flutter for optimal performance',
                      features: ['iOS & Android apps', 'Push notifications', 'Offline support', 'App store deployment']
                    },
                    {
                      id: 'fullstack',
                      name: 'Complete Ecosystem',
                      price: '+€50,000',
                      description: 'Full-stack solution with backend, web application, and mobile apps - everything you need to launch',
                      features: ['All platforms included', 'Unified experience', 'Cross-platform sync', 'Priority support'],
                      recommended: true
                    }
                  ].map(option => (
                    <div
                      key={option.id}
                      onClick={() => setDeploymentType(option.id)}
                      style={{
                        padding: '1.5rem',
                        border: `2px solid ${deploymentType === option.id ? '#000' : '#e5e5e7'}`,
                        borderRadius: '8px',
                        cursor: 'pointer',
                        background: deploymentType === option.id ? '#f5f5f7' : '#fff',
                        position: 'relative',
                        transition: 'all 0.3s'
                      }}
                    >
                      {option.recommended && (
                        <div style={{
                          position: 'absolute',
                          top: '-10px',
                          right: '10px',
                          padding: '0.25rem 0.75rem',
                          background: '#000',
                          color: 'white',
                          borderRadius: '4px',
                          fontSize: '0.75rem',
                          fontWeight: '600'
                        }}>
                          RECOMMENDED
                        </div>
                      )}
                      <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem'}}>
                        <h4 style={{margin: 0}}>{option.name}</h4>
                        <span style={{fontWeight: '600', color: '#000'}}>
                          {option.price}
                        </span>
                      </div>
                      <p style={{fontSize: '0.875rem', color: '#666', marginBottom: '1rem'}}>
                        {option.description}
                      </p>
                      <ul style={{margin: 0, padding: '0 0 0 1.25rem', fontSize: '0.8125rem', color: '#666'}}>
                        {option.features.map((feature, idx) => (
                          <li key={idx} style={{marginBottom: '0.25rem'}}>{feature}</li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              </div>

              {/* Hosting Provider */}
              <div style={{marginBottom: '3rem'}}>
                <h4 style={{marginBottom: '1rem'}}>Infrastructure Provider</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
                  gap: '1rem'
                }}>
                  {[
                    {
                      id: 'aws',
                      name: 'AWS Cloud',
                      description: 'Enterprise-grade cloud infrastructure with 99.99% SLA',
                      features: ['Auto-scaling', 'Multi-region', 'CDN included', 'Managed services'],
                      cost: 'Standard pricing'
                    },
                    {
                      id: 'gcp',
                      name: 'Google Cloud',
                      description: 'Google global infrastructure with advanced AI capabilities',
                      features: ['Kubernetes native', 'BigQuery analytics', 'AI/ML tools', 'Global network'],
                      cost: 'Standard pricing'
                    },
                    {
                      id: 'azure',
                      name: 'Microsoft Azure',
                      description: 'Enterprise integration with Microsoft ecosystem',
                      features: ['Active Directory', 'Office 365 integration', 'Hybrid cloud', 'Enterprise support'],
                      cost: 'Standard pricing'
                    },
                    {
                      id: 'baremetal',
                      name: 'Dedicated Servers',
                      description: 'Bare metal servers for maximum performance and control',
                      features: ['Full control', 'No virtualization', 'Custom hardware', 'Private cloud'],
                      cost: '+30% premium'
                    },
                    {
                      id: 'hybrid',
                      name: 'Hybrid Solution',
                      description: 'Combination of cloud and on-premise infrastructure',
                      features: ['Data sovereignty', 'Compliance ready', 'Custom setup', 'Flexible scaling'],
                      cost: 'Custom pricing'
                    }
                  ].map(provider => (
                    <div
                      key={provider.id}
                      onClick={() => setHostingProvider(provider.id)}
                      style={{
                        padding: '1.5rem',
                        border: `2px solid ${hostingProvider === provider.id ? '#000' : '#e5e5e7'}`,
                        borderRadius: '8px',
                        cursor: 'pointer',
                        background: hostingProvider === provider.id ? '#f5f5f7' : '#fff',
                        transition: 'all 0.3s'
                      }}
                    >
                      <h4 style={{margin: '0 0 0.5rem'}}>{provider.name}</h4>
                      <p style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.75rem'}}>
                        {provider.description}
                      </p>
                      <div style={{fontSize: '0.8125rem', color: '#000', marginBottom: '0.5rem', fontWeight: '600'}}>
                        {provider.cost}
                      </div>
                      <ul style={{margin: 0, padding: '0 0 0 1.25rem', fontSize: '0.8125rem', color: '#666'}}>
                        {provider.features.map((feature, idx) => (
                          <li key={idx} style={{marginBottom: '0.25rem'}}>{feature}</li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              </div>

              {/* Performance Level */}
              <div style={{marginBottom: '3rem'}}>
                <h4 style={{marginBottom: '1rem'}}>Performance Tier</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(3, 1fr)',
                  gap: '1rem'
                }}>
                  {[
                    {
                      id: 'standard',
                      name: 'Standard',
                      description: 'Up to 100K concurrent users',
                      specs: '99.9% uptime, 200ms latency',
                      cost: 'Base infrastructure'
                    },
                    {
                      id: 'optimized',
                      name: 'Optimized',
                      description: 'Up to 1M concurrent users',
                      specs: '99.95% uptime, 100ms latency',
                      cost: '+50% infrastructure',
                      recommended: true
                    },
                    {
                      id: 'premium',
                      name: 'Premium',
                      description: 'Unlimited scale',
                      specs: '99.99% uptime, 50ms latency',
                      cost: '+100% infrastructure'
                    }
                  ].map(tier => (
                    <div
                      key={tier.id}
                      onClick={() => setPerformanceLevel(tier.id)}
                      style={{
                        padding: '1.5rem',
                        border: `2px solid ${performanceLevel === tier.id ? '#000' : '#e5e5e7'}`,
                        borderRadius: '8px',
                        cursor: 'pointer',
                        background: performanceLevel === tier.id ? '#f5f5f7' : '#fff',
                        position: 'relative',
                        transition: 'all 0.3s'
                      }}
                    >
                      {tier.recommended && (
                        <div style={{
                          position: 'absolute',
                          top: '-10px',
                          left: '50%',
                          transform: 'translateX(-50%)',
                          padding: '0.25rem 0.75rem',
                          background: '#000',
                          color: 'white',
                          borderRadius: '4px',
                          fontSize: '0.75rem',
                          fontWeight: '600'
                        }}>
                          RECOMMENDED
                        </div>
                      )}
                      <h4 style={{margin: '0 0 0.5rem'}}>{tier.name}</h4>
                      <p style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                        {tier.description}
                      </p>
                      <p style={{fontSize: '0.8125rem', color: '#666', marginBottom: '0.5rem'}}>
                        {tier.specs}
                      </p>
                      <div style={{fontSize: '0.875rem', fontWeight: '600', color: '#000'}}>
                        {tier.cost}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}

          {/* Step 7: AI & Advanced Configuration */}
          {configStep === 7 && (
            <div>
              <h3 style={{marginBottom: '2rem'}}>Step 7: AI Provider & Advanced Options</h3>
              
              {/* AI Provider Selection */}
              <div style={{marginBottom: '3rem'}}>
                <h4 style={{marginBottom: '1rem'}}>AI Model Provider</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
                  gap: '1rem'
                }}>
                  {[
                    {
                      id: 'openai',
                      name: 'OpenAI GPT-4',
                      description: 'Industry-leading language models with advanced reasoning',
                      pricing: '~€0.03/1K tokens',
                      features: ['GPT-4 Turbo', 'DALL-E 3', 'Whisper', 'Code Interpreter'],
                      best: 'General intelligence'
                    },
                    {
                      id: 'anthropic',
                      name: 'Anthropic Claude',
                      description: 'Constitutional AI with enhanced safety and reliability',
                      pricing: '~€0.025/1K tokens',
                      features: ['Claude 3 Opus', 'Long context', 'Code analysis', 'Research tasks'],
                      best: 'Complex reasoning'
                    },
                    {
                      id: 'deepseek',
                      name: 'DeepSeek',
                      description: 'Cost-effective models optimized for production workloads',
                      pricing: '~€0.001/1K tokens',
                      features: ['DeepSeek-V2', 'Multi-modal', 'Fast inference', 'Coding tasks'],
                      best: 'Cost efficiency',
                      recommended: true
                    },
                    {
                      id: 'gemini',
                      name: 'Google Gemini',
                      description: 'Google multimodal AI with native integration',
                      pricing: '~€0.02/1K tokens',
                      features: ['Gemini Pro', 'Multi-modal', 'Google integration', 'Real-time'],
                      best: 'Google ecosystem'
                    },
                    {
                      id: 'hybrid',
                      name: 'Hybrid Strategy',
                      description: 'Smart routing between providers based on task requirements',
                      pricing: 'Optimized costs',
                      features: ['Best model selection', 'Fallback support', 'Cost optimization', 'Load balancing'],
                      best: 'Reliability & cost'
                    }
                  ].map(provider => (
                    <div
                      key={provider.id}
                      onClick={() => setAiProvider(provider.id)}
                      style={{
                        padding: '1.5rem',
                        border: `2px solid ${aiProvider === provider.id ? '#000' : '#e5e5e7'}`,
                        borderRadius: '8px',
                        cursor: 'pointer',
                        background: aiProvider === provider.id ? '#f5f5f7' : '#fff',
                        position: 'relative',
                        transition: 'all 0.3s'
                      }}
                    >
                      {provider.recommended && (
                        <div style={{
                          position: 'absolute',
                          top: '-10px',
                          right: '10px',
                          padding: '0.25rem 0.75rem',
                          background: '#000',
                          color: 'white',
                          borderRadius: '4px',
                          fontSize: '0.75rem',
                          fontWeight: '600'
                        }}>
                          BEST VALUE
                        </div>
                      )}
                      <h4 style={{margin: '0 0 0.5rem'}}>{provider.name}</h4>
                      <p style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                        {provider.description}
                      </p>
                      <div style={{fontSize: '0.875rem', fontWeight: '600', color: '#000', marginBottom: '0.5rem'}}>
                        {provider.pricing}
                      </div>
                      <div style={{fontSize: '0.8125rem', color: '#666', marginBottom: '0.75rem'}}>
                        <strong>Best for:</strong> {provider.best}
                      </div>
                      <ul style={{margin: 0, padding: '0 0 0 1.25rem', fontSize: '0.8125rem', color: '#666'}}>
                        {provider.features.map((feature, idx) => (
                          <li key={idx} style={{marginBottom: '0.25rem'}}>{feature}</li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              </div>

              {/* Compliance & Security */}
              <div style={{marginBottom: '3rem'}}>
                <h4 style={{marginBottom: '1rem'}}>Compliance & Security</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
                  gap: '1rem'
                }}>
                  {[
                    { id: 'gdpr', name: 'GDPR Compliance', price: 'Included', description: 'EU data protection regulations' },
                    { id: 'hipaa', name: 'HIPAA Compliance', price: '+€10,000', description: 'Healthcare data standards' },
                    { id: 'pci', name: 'PCI DSS Level 1', price: '+€15,000', description: 'Payment card security' },
                    { id: 'sox', name: 'SOX Compliance', price: '+€12,000', description: 'Financial reporting standards' },
                    { id: 'iso27001', name: 'ISO 27001', price: '+€8,000', description: 'Information security management' },
                    { id: 'soc2', name: 'SOC 2 Type II', price: '+€10,000', description: 'Service organization controls' }
                  ].map(compliance => (
                    <div
                      key={compliance.id}
                      onClick={() => setComplianceOptions(prev =>
                        prev.includes(compliance.id)
                          ? prev.filter(c => c !== compliance.id)
                          : [...prev, compliance.id]
                      )}
                      style={{
                        padding: '1rem',
                        border: `2px solid ${complianceOptions.includes(compliance.id) ? '#000' : '#e5e5e7'}`,
                        borderRadius: '8px',
                        cursor: 'pointer',
                        background: complianceOptions.includes(compliance.id) ? '#f5f5f7' : '#fff',
                        transition: 'all 0.3s'
                      }}
                    >
                      <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '0.25rem'}}>
                        <span style={{fontWeight: '600'}}>{compliance.name}</span>
                        <span style={{fontSize: '0.875rem', color: compliance.price === 'Included' ? '#666' : '#000'}}>
                          {compliance.price}
                        </span>
                      </div>
                      <p style={{fontSize: '0.8125rem', color: '#666', margin: 0}}>
                        {compliance.description}
                      </p>
                    </div>
                  ))}
                </div>
              </div>

              {/* Support Tier */}
              <div>
                <h4 style={{marginBottom: '1rem'}}>Support & Maintenance</h4>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(3, 1fr)',
                  gap: '1rem'
                }}>
                  {[
                    {
                      id: 'standard',
                      name: 'Standard Support',
                      description: 'Business hours support with 24h response time',
                      price: 'Included',
                      features: ['Email support', 'Documentation', 'Community forum']
                    },
                    {
                      id: 'priority',
                      name: 'Priority Support',
                      description: '24/7 support with 4h response time',
                      price: '+€2,000/month',
                      features: ['Phone support', 'Dedicated manager', 'Priority fixes']
                    },
                    {
                      id: 'enterprise',
                      name: 'Enterprise Support',
                      description: '24/7 dedicated team with 1h response time',
                      price: '+€5,000/month',
                      features: ['Dedicated team', 'SLA guarantee', 'Custom development']
                    }
                  ].map(tier => (
                    <div
                      key={tier.id}
                      onClick={() => setSupportTier(tier.id)}
                      style={{
                        padding: '1.5rem',
                        border: `2px solid ${supportTier === tier.id ? '#000' : '#e5e5e7'}`,
                        borderRadius: '8px',
                        cursor: 'pointer',
                        background: supportTier === tier.id ? '#f5f5f7' : '#fff',
                        transition: 'all 0.3s'
                      }}
                    >
                      <h4 style={{margin: '0 0 0.5rem'}}>{tier.name}</h4>
                      <p style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                        {tier.description}
                      </p>
                      <div style={{fontSize: '0.875rem', fontWeight: '600', color: '#000', marginBottom: '0.75rem'}}>
                        {tier.price}
                      </div>
                      <ul style={{margin: 0, padding: '0 0 0 1.25rem', fontSize: '0.8125rem', color: '#666'}}>
                        {tier.features.map((feature, idx) => (
                          <li key={idx} style={{marginBottom: '0.25rem'}}>{feature}</li>
                        ))}
                      </ul>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}

          {/* Navigation Buttons */}
          <div style={{
            display: 'flex',
            justifyContent: 'space-between',
            marginTop: '2rem'
          }}>
            <button
              onClick={() => setConfigStep(Math.max(1, configStep - 1))}
              style={{
                padding: '1rem 2rem',
                border: '2px solid #e5e5e7',
                borderRadius: '8px',
                background: '#fff',
                cursor: 'pointer',
                fontSize: '1rem',
                fontWeight: '600',
                visibility: configStep === 1 ? 'hidden' : 'visible'
              }}
            >
              ← Previous Step
            </button>
            
            {configStep < 7 ? (
              <button
                onClick={() => setConfigStep(configStep + 1)}
                style={{
                  padding: '1rem 2rem',
                  background: '#000',
                  color: 'white',
                  border: 'none',
                  borderRadius: '8px',
                  cursor: 'pointer',
                  fontSize: '1rem',
                  fontWeight: '600'
                }}
              >
                Next Step →
              </button>
            ) : (
              <button
                style={{
                  padding: '1rem 2rem',
                  background: '#000',
                  color: 'white',
                  border: 'none',
                  borderRadius: '8px',
                  cursor: 'pointer',
                  fontSize: '1rem',
                  fontWeight: '600'
                }}
              >
                Generate Final Quote →
              </button>
            )}
          </div>

          {/* Configuration Summary Panel */}
          <div style={{
            position: 'fixed',
            right: '20px',
            top: '50%',
            transform: 'translateY(-50%)',
            width: '320px',
            padding: '1.5rem',
            background: 'white',
            borderRadius: '12px',
            boxShadow: '0 10px 40px rgba(0,0,0,0.1)',
            border: '2px solid #e5e5e7',
            maxHeight: '600px',
            overflowY: 'auto'
          }}>
            <h3 style={{marginBottom: '1rem', fontSize: '1.25rem'}}>Configuration Summary</h3>
            
            <div style={{marginBottom: '1.5rem'}}>
              <label style={{display: 'block', marginBottom: '0.5rem', fontSize: '0.875rem', fontWeight: '600'}}>
                Platform Name:
              </label>
              <input
                type="text"
                placeholder="Your Platform Name"
                value={ecosystemName}
                onChange={(e) => setEcosystemName(e.target.value)}
                style={{
                  width: '100%',
                  padding: '0.5rem',
                  border: '1px solid #e5e5e7',
                  borderRadius: '6px',
                  fontSize: '0.875rem'
                }}
              />
            </div>

            {/* Configuration Overview */}
            <div style={{fontSize: '0.875rem', marginBottom: '1.5rem'}}>
              <h4 style={{fontSize: '0.875rem', fontWeight: '600', marginBottom: '0.75rem', textTransform: 'uppercase', color: '#666'}}>
                Platform Configuration
              </h4>
              
              <div style={{marginBottom: '0.5rem', paddingBottom: '0.5rem', borderBottom: '1px solid #f0f0f0'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Deployment:</span>
                  <strong>{deploymentType === 'backend' ? 'Backend Only' : 
                          deploymentType === 'web' ? 'Backend + Web' :
                          deploymentType === 'mobile' ? 'Backend + Mobile' :
                          'Full Stack'}</strong>
                </div>
              </div>
              
              <div style={{marginBottom: '0.5rem', paddingBottom: '0.5rem', borderBottom: '1px solid #f0f0f0'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Infrastructure:</span>
                  <strong>{hostingProvider === 'aws' ? 'AWS' :
                          hostingProvider === 'gcp' ? 'Google Cloud' :
                          hostingProvider === 'azure' ? 'Azure' :
                          hostingProvider === 'baremetal' ? 'Dedicated' :
                          'Hybrid'}</strong>
                </div>
              </div>
              
              <div style={{marginBottom: '0.5rem', paddingBottom: '0.5rem', borderBottom: '1px solid #f0f0f0'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>AI Provider:</span>
                  <strong>{aiProvider === 'openai' ? 'OpenAI' :
                          aiProvider === 'anthropic' ? 'Anthropic' :
                          aiProvider === 'deepseek' ? 'DeepSeek' :
                          aiProvider === 'gemini' ? 'Gemini' :
                          'Hybrid'}</strong>
                </div>
              </div>
              
              <div style={{marginBottom: '0.5rem', paddingBottom: '0.5rem', borderBottom: '1px solid #f0f0f0'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Performance:</span>
                  <strong>{performanceLevel === 'standard' ? 'Standard' :
                          performanceLevel === 'optimized' ? 'Optimized' :
                          'Premium'}</strong>
                </div>
              </div>
              
              <div style={{marginBottom: '0.5rem', paddingBottom: '0.5rem', borderBottom: '1px solid #f0f0f0'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Support:</span>
                  <strong>{supportTier === 'standard' ? 'Standard' :
                          supportTier === 'priority' ? 'Priority' :
                          'Enterprise'}</strong>
                </div>
              </div>
            </div>
            
            {/* Module Summary */}
            <div style={{fontSize: '0.875rem', marginBottom: '1rem'}}>
              <h4 style={{fontSize: '0.875rem', fontWeight: '600', marginBottom: '0.75rem', textTransform: 'uppercase', color: '#666'}}>
                Selected Modules
              </h4>
              <div style={{marginBottom: '0.5rem'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Core Verticals:</span>
                  <strong>{selectedVerticals.length}</strong>
                </div>
              </div>
              <div style={{marginBottom: '0.5rem'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Social Features:</span>
                  <strong>{selectedSocialFeatures.length}</strong>
                </div>
              </div>
              <div style={{marginBottom: '0.5rem'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>AI Agents:</span>
                  <strong>{selectedAIAgents.length}</strong>
                </div>
              </div>
              <div style={{marginBottom: '0.5rem'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Integrations:</span>
                  <strong>{selectedIntegrations.length}</strong>
                </div>
              </div>
              <div style={{marginBottom: '0.5rem'}}>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span>Platform Modules:</span>
                  <strong>{selectedCoreModules.length + 4}</strong>
                </div>
              </div>
              {complianceOptions.length > 0 && (
                <div>
                  <div style={{display: 'flex', justifyContent: 'space-between'}}>
                    <span>Compliance:</span>
                    <strong>{complianceOptions.length}</strong>
                  </div>
                </div>
              )}
            </div>

            {/* Pricing Breakdown */}
            <div style={{
              marginBottom: '1.5rem',
              padding: '1rem',
              background: '#f5f5f7',
              borderRadius: '8px',
              border: '1px solid #e5e5e7'
            }}>
              <h4 style={{fontSize: '1rem', marginBottom: '0.75rem'}}>Pricing Structure</h4>
              
              <div style={{marginBottom: '1rem'}}>
                <div style={{fontSize: '0.75rem', color: '#666', marginBottom: '0.25rem'}}>
                  ONE-TIME IMPLEMENTATION
                </div>
                <div style={{display: 'flex', justifyContent: 'space-between'}}>
                  <span style={{fontSize: '0.875rem'}}>Setup & Configuration:</span>
                  <strong>€{calculateTotalPrice().toLocaleString()}</strong>
                </div>
              </div>

              <div style={{
                paddingTop: '0.75rem',
                borderTop: '1px solid #e5e5e7'
              }}>
                <div style={{fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem'}}>
                  ONGOING COSTS
                </div>
                <div style={{marginBottom: '0.5rem'}}>
                  <div style={{display: 'flex', justifyContent: 'space-between', fontSize: '0.875rem'}}>
                    <span>Infrastructure:</span>
                    <strong>€2,500-10,000/month</strong>
                  </div>
                  <div style={{fontSize: '0.75rem', color: '#666', marginLeft: '1rem'}}>
                    Based on scale (100K to 10M+ users)
                  </div>
                </div>
                <div>
                  <div style={{display: 'flex', justifyContent: 'space-between', fontSize: '0.875rem'}}>
                    <span>Revenue Share:</span>
                    <strong>2.5% of GMV</strong>
                  </div>
                  <div style={{fontSize: '0.75rem', color: '#666', marginLeft: '1rem'}}>
                    Only pay when you succeed
                  </div>
                </div>
              </div>
            </div>

            {/* ROI Example */}
            <div style={{
              padding: '0.75rem',
              background: '#f9f9f9',
              borderRadius: '8px',
              marginBottom: '1rem',
              fontSize: '0.875rem',
              border: '1px solid #e5e5e7'
            }}>
              <strong>Example ROI (€10M GMV/year):</strong>
              <div style={{marginTop: '0.5rem', fontSize: '0.8125rem'}}>
                Infrastructure: €60,000/year<br />
                Revenue Share: €250,000/year<br />
                <strong>Total: €310,000 (3.1% of revenue)</strong><br />
                <span style={{fontWeight: '600'}}>vs 15-30% on other platforms</span>
              </div>
            </div>

            <div style={{
              padding: '0.75rem',
              background: '#f5f5f7',
              borderRadius: '8px',
              marginBottom: '1rem',
              fontSize: '0.875rem'
            }}>
              <strong>What's Included:</strong>
              <div style={{marginTop: '0.5rem', fontSize: '0.8125rem'}}>
                ✓ 8-week implementation<br />
                ✓ 24/7 technical support<br />
                ✓ Continuous updates<br />
                ✓ 99.99% uptime SLA<br />
                ✓ No vendor lock-in
              </div>
            </div>

            <button 
              className={styles.primaryBtn} 
              style={{width: '100%', marginBottom: '0.5rem'}}
            >
              Get Detailed Quote →
            </button>
            
            <button 
              style={{
                width: '100%',
                padding: '0.75rem',
                border: '1px solid #e5e5e7',
                borderRadius: '8px',
                background: 'white',
                cursor: 'pointer',
                fontSize: '0.875rem'
              }}
            >
              Download Configuration
            </button>
          </div>
        </div>
      </section>

      {/* Live Ecosystem Examples */}
      <section className={styles.successStories} id="examples">
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>Live Ecosystems</span>
          <h2>They Stopped Using Platforms. They Became Platforms.</h2>
          <p>Real businesses that created their own TikTok, Facebook, or Instagram</p>
        </div>

        <div style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
          gap: '2rem',
          maxWidth: '1200px',
          margin: '3rem auto',
          padding: '0 2rem'
        }}>
          {ecosystemExamples.map((ecosystem, idx) => (
            <div key={idx} className={styles.successCard}>
              <div style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                marginBottom: '1rem'
              }}>
                <h3 style={{fontSize: '1.5rem', margin: 0}}>{ecosystem.name}</h3>
                <span style={{
                  background: '#0a0a0a',
                  color: 'white',
                  padding: '0.25rem 0.75rem',
                  borderRadius: '20px',
                  fontSize: '0.875rem'
                }}>LIVE</span>
              </div>
              
              <p style={{color: '#666', marginBottom: '1.5rem'}}>{ecosystem.description}</p>
              
              <div style={{
                display: 'flex',
                flexWrap: 'wrap',
                gap: '0.5rem',
                marginBottom: '1.5rem'
              }}>
                {ecosystem.verticals.map((v, i) => (
                  <span key={i} style={{
                    padding: '0.25rem 0.75rem',
                    background: '#f5f5f7',
                    borderRadius: '20px',
                    fontSize: '0.75rem',
                    textTransform: 'capitalize'
                  }}>
                    {v}
                  </span>
                ))}
              </div>

              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(3, 1fr)',
                gap: '1rem',
                paddingTop: '1rem',
                borderTop: '1px solid #f0f0f0'
              }}>
                <div>
                  <div style={{fontSize: '1.5rem', fontWeight: '700'}}>{ecosystem.users}</div>
                  <div style={{fontSize: '0.75rem', color: '#666'}}>Active Users</div>
                </div>
                <div>
                  <div style={{fontSize: '1.5rem', fontWeight: '700'}}>{ecosystem.gmv}</div>
                  <div style={{fontSize: '0.75rem', color: '#666'}}>Annual GMV</div>
                </div>
                <div>
                  <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#0a0a0a'}}>+{ecosystem.growth}</div>
                  <div style={{fontSize: '0.75rem', color: '#666'}}>YoY Growth</div>
                </div>
              </div>

              <button style={{
                width: '100%',
                marginTop: '1.5rem',
                padding: '0.75rem',
                border: '1px solid #e5e5e7',
                borderRadius: '8px',
                background: 'white',
                cursor: 'pointer'
              }}>
                Explore {ecosystem.name} →
              </button>
            </div>
          ))}
        </div>
      </section>

      {/* How It Works - Premium Timeline */}
      <section className={styles.timeline} style={{
        background: 'linear-gradient(180deg, #ffffff 0%, #fafafa 100%)',
        padding: '6rem 0',
        position: 'relative',
        overflow: 'hidden'
      }}>
        {/* Background decoration */}
        <div style={{
          position: 'absolute',
          top: '50%',
          left: '10%',
          width: '300px',
          height: '300px',
          background: 'radial-gradient(circle, rgba(0,0,0,0.02) 0%, transparent 70%)',
          borderRadius: '50%',
          transform: 'translateY(-50%)'
        }}></div>
        <div style={{
          position: 'absolute',
          top: '50%',
          right: '10%',
          width: '400px',
          height: '400px',
          background: 'radial-gradient(circle, rgba(0,0,0,0.015) 0%, transparent 70%)',
          borderRadius: '50%',
          transform: 'translateY(-50%)'
        }}></div>

        <div className={styles.sectionHeader} style={{marginBottom: '4rem'}}>
          <span className={styles.badge} style={{
            background: 'linear-gradient(135deg, #0a0a0a 0%, #2a2a2a 100%)',
            color: 'white',
            padding: '0.5rem 1.5rem',
            borderRadius: '100px',
            fontSize: '0.75rem',
            fontWeight: '700',
            letterSpacing: '0.1em',
            textTransform: 'uppercase'
          }}>Implementation Process</span>
          <h2 style={{
            fontSize: '3.5rem',
            fontWeight: '800',
            color: '#0a0a0a',
            marginBottom: '1rem',
            letterSpacing: '-0.03em'
          }}>
            8 Weeks to Market Dominance
          </h2>
          <p style={{
            fontSize: '1.25rem',
            color: '#6b6b6b',
            maxWidth: '700px',
            margin: '0 auto',
            lineHeight: 1.6
          }}>
            While competitors spend years and millions in development, 
            you'll be live and generating revenue in just 8 weeks.
          </p>
        </div>

        <div style={{
          maxWidth: '1200px',
          margin: '0 auto',
          padding: '0 2rem',
          position: 'relative'
        }}>
          {/* Timeline Line */}
          <div style={{
            position: 'absolute',
            left: '50%',
            top: 0,
            bottom: 0,
            width: '2px',
            background: 'linear-gradient(180deg, #e5e5e7 0%, #d0d0d0 50%, #e5e5e7 100%)',
            transform: 'translateX(-50%)',
            zIndex: 0
          }}></div>

          {/* Timeline Items */}
          {[
            {
              phase: 'Weeks 1-2',
              stage: 'Discovery & Design',
              title: 'Architect Your Digital Empire',
              description: 'Strategic ecosystem mapping and competitive moat design',
              tasks: [
                'Market opportunity analysis',
                'Vertical selection & prioritization',
                'User journey orchestration',
                'Viral loop engineering',
                'Revenue model optimization'
              ],
              deliverables: 'Complete ecosystem blueprint',
              color: '#e5e5e7'
            },
            {
              phase: 'Weeks 3-4',
              stage: 'Platform Configuration',
              title: 'Assemble Your Technology Stack',
              description: 'Custom configuration of 40+ microservices for your industry',
              tasks: [
                'Microservice activation & orchestration',
                'AI model training & fine-tuning',
                'Brand identity implementation',
                'Payment gateway integration',
                'Security & compliance setup'
              ],
              deliverables: 'Fully configured platform',
              color: '#d0d0d0'
            },
            {
              phase: 'Weeks 5-6',
              stage: 'Content & Testing',
              title: 'Prime Your Ecosystem',
              description: 'Data migration and quality assurance across all systems',
              tasks: [
                'Legacy data migration',
                'Content seeding strategy',
                'Creator onboarding preparation',
                'End-to-end testing',
                'Performance optimization'
              ],
              deliverables: 'Production-ready ecosystem',
              color: '#8a8a8a'
            },
            {
              phase: 'Weeks 7-8',
              stage: 'Launch & Scale',
              title: 'Ignite Market Disruption',
              description: 'Strategic go-to-market execution and growth acceleration',
              tasks: [
                'Soft launch with beta users',
                'Creator acquisition campaign',
                'Viral mechanics activation',
                'Analytics & monitoring setup',
                'Growth optimization'
              ],
              deliverables: 'Live ecosystem with first users',
              color: '#0a0a0a'
            }
          ].map((item, idx) => (
            <div key={idx} style={{
              display: 'flex',
              alignItems: 'center',
              marginBottom: '4rem',
              position: 'relative',
              flexDirection: idx % 2 === 0 ? 'row' : 'row-reverse'
            }}>
              {/* Content Card */}
              <div style={{
                flex: 1,
                padding: '2.5rem',
                background: 'white',
                borderRadius: '20px',
                border: `2px solid ${item.color}`,
                boxShadow: '0 4px 24px rgba(0,0,0,0.04)',
                position: 'relative',
                marginLeft: idx % 2 === 0 ? 0 : '4rem',
                marginRight: idx % 2 === 0 ? '4rem' : 0,
                transition: 'all 0.3s ease',
                cursor: 'pointer'
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.transform = 'translateY(-4px)';
                e.currentTarget.style.boxShadow = '0 12px 32px rgba(0,0,0,0.08)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.transform = 'translateY(0)';
                e.currentTarget.style.boxShadow = '0 4px 24px rgba(0,0,0,0.04)';
              }}>
                {/* Phase Badge */}
                <div style={{
                  position: 'absolute',
                  top: '-12px',
                  left: '2rem',
                  background: item.color,
                  color: idx === 3 ? 'white' : '#0a0a0a',
                  padding: '0.375rem 1rem',
                  borderRadius: '100px',
                  fontSize: '0.75rem',
                  fontWeight: '700',
                  letterSpacing: '0.05em',
                  textTransform: 'uppercase'
                }}>
                  {item.phase}
                </div>

                {/* Stage Indicator */}
                <div style={{
                  fontSize: '0.875rem',
                  color: '#8a8a8a',
                  fontWeight: '600',
                  marginBottom: '0.75rem',
                  textTransform: 'uppercase',
                  letterSpacing: '0.05em'
                }}>
                  {item.stage}
                </div>

                {/* Title */}
                <h3 style={{
                  fontSize: '1.75rem',
                  fontWeight: '700',
                  color: '#0a0a0a',
                  marginBottom: '0.75rem',
                  lineHeight: 1.2
                }}>
                  {item.title}
                </h3>

                {/* Description */}
                <p style={{
                  fontSize: '1rem',
                  color: '#6b6b6b',
                  marginBottom: '1.5rem',
                  lineHeight: 1.5
                }}>
                  {item.description}
                </p>

                {/* Task List */}
                <div style={{
                  marginBottom: '1.5rem',
                  paddingLeft: '1.25rem',
                  borderLeft: '2px solid #f0f0f0'
                }}>
                  {item.tasks.map((task, i) => (
                    <div key={i} style={{
                      fontSize: '0.875rem',
                      color: '#4a4a4a',
                      marginBottom: '0.5rem',
                      display: 'flex',
                      alignItems: 'center'
                    }}>
                      <span style={{
                        width: '6px',
                        height: '6px',
                        background: item.color,
                        borderRadius: '50%',
                        marginRight: '0.75rem',
                        flexShrink: 0
                      }}></span>
                      {task}
                    </div>
                  ))}
                </div>

                {/* Deliverable */}
                <div style={{
                  padding: '0.75rem 1rem',
                  background: 'linear-gradient(135deg, rgba(10,10,10,0.02) 0%, rgba(10,10,10,0.01) 100%)',
                  borderRadius: '8px',
                  fontSize: '0.875rem'
                }}>
                  <strong style={{color: '#0a0a0a'}}>Deliverable:</strong>{' '}
                  <span style={{color: '#6b6b6b'}}>{item.deliverables}</span>
                </div>
              </div>

              {/* Center Node */}
              <div style={{
                position: 'absolute',
                left: '50%',
                transform: 'translateX(-50%)',
                width: '48px',
                height: '48px',
                background: 'white',
                border: `3px solid ${item.color}`,
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                zIndex: 1,
                boxShadow: '0 4px 12px rgba(0,0,0,0.1)'
              }}>
                <span style={{
                  fontSize: '1.25rem',
                  fontWeight: '800',
                  color: item.color === '#0a0a0a' ? '#0a0a0a' : '#4a4a4a'
                }}>
                  {idx + 1}
                </span>
              </div>
            </div>
          ))}

          {/* Success Indicator */}
          <div style={{
            textAlign: 'center',
            marginTop: '2rem'
          }}>
            <div style={{
              display: 'inline-block',
              padding: '1.5rem 3rem',
              background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
              borderRadius: '100px',
              color: 'white',
              boxShadow: '0 8px 24px rgba(0,0,0,0.15)'
            }}>
              <div style={{fontSize: '1.5rem', fontWeight: '700', marginBottom: '0.5rem'}}>
                🚀 Your Ecosystem is Live
              </div>
              <div style={{fontSize: '0.875rem', opacity: 0.9}}>
                Ready to capture your market while competitors are still planning
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* The AI Trinity for Ecosystems */}
      <section className={styles.aiSection}>
        <div className={styles.aiContent}>
          <div className={styles.aiText}>
            <span className={styles.badge}>AI-Powered Ecosystem</span>
            <h2>Three AI Agents That Run Your Universe</h2>
            <p>
              Not just features - autonomous agents that manage your entire ecosystem 24/7. 
              They understand all verticals, optimize across channels, and grow your platform.
            </p>
          </div>

          <div className={styles.aiFeatures}>
            <div className={styles.aiFeature}>
              <h4>AI Assistant</h4>
              <p>Serves millions of users across all verticals. "Show me cars under €20K" works whether you have 1 or 9 verticals.</p>
              <div style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
                10,000+ concurrent conversations • 50+ languages • All verticals
              </div>
            </div>
            <div className={styles.aiFeature}>
              <h4>AI Scheduler</h4>
              <p>"Every day at noon, feature trending products from top creators" - manages cross-vertical automation.</p>
              <div style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
                Ecosystem-wide automation • Viral optimization • Content curation
              </div>
            </div>
            <div className={styles.aiFeature}>
              <h4>AI Manager</h4>
              <p>Optimizes your entire ecosystem. Detects trends, scales resources, maximizes engagement across all verticals.</p>
              <div style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
                Self-operating platform • Revenue optimization • Growth hacking
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Network Effects Visualization */}
      <section className={styles.networkSection}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>The Mathematics of Domination</span>
          <h2>Network Effects: How Ecosystems Become Unstoppable</h2>
          <p>Each vertical multiplies the value of others exponentially</p>
        </div>

        <div style={{
          maxWidth: '1200px',
          margin: '4rem auto',
          padding: '0 2rem'
        }}>
          {/* Section Title */}
          <div style={{textAlign: 'center', marginBottom: '3rem'}}>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '800',
              color: '#0a0a0a',
              marginBottom: '1rem',
              letterSpacing: '-0.02em'
            }}>
              The Network Effect Multiplier
            </h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '700px',
              margin: '0 auto',
              lineHeight: 1.6
            }}>
              Each vertical exponentially amplifies your ecosystem's gravitational pull. 
              More verticals = deeper moat = impossible competition.
            </p>
          </div>

          {/* Power Grid */}
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(4, 1fr)',
            gap: '1.5rem',
            marginBottom: '4rem'
          }}>
            <div style={{
              textAlign: 'center',
              padding: '2rem 1.5rem',
              background: 'linear-gradient(180deg, #ffffff 0%, #fafafa 100%)',
              borderRadius: '16px',
              border: '1px solid #e5e5e7',
              position: 'relative',
              transition: 'all 0.3s ease',
              cursor: 'pointer'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.transform = 'translateY(-4px)';
              e.currentTarget.style.boxShadow = '0 12px 24px rgba(0,0,0,0.08)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.transform = 'translateY(0)';
              e.currentTarget.style.boxShadow = 'none';
            }}>
              <div style={{
                fontSize: '3rem',
                fontWeight: '800',
                background: 'linear-gradient(135deg, #d4d4d4 0%, #a0a0a0 100%)',
                WebkitBackgroundClip: 'text',
                WebkitTextFillColor: 'transparent',
                marginBottom: '0.5rem'
              }}>1</div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a', fontWeight: '600', textTransform: 'uppercase', letterSpacing: '0.05em'}}>Vertical</div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#4a4a4a', marginTop: '0.5rem'}}>1x</div>
              <div style={{fontSize: '0.75rem', color: '#8a8a8a', marginTop: '0.25rem'}}>Baseline</div>
            </div>

            <div style={{
              textAlign: 'center',
              padding: '2rem 1.5rem',
              background: 'linear-gradient(180deg, #ffffff 0%, #fafafa 100%)',
              borderRadius: '16px',
              border: '1px solid #d0d0d0',
              position: 'relative',
              transition: 'all 0.3s ease',
              cursor: 'pointer'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.transform = 'translateY(-4px)';
              e.currentTarget.style.boxShadow = '0 12px 24px rgba(0,0,0,0.1)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.transform = 'translateY(0)';
              e.currentTarget.style.boxShadow = 'none';
            }}>
              <div style={{
                fontSize: '3rem',
                fontWeight: '800',
                background: 'linear-gradient(135deg, #8a8a8a 0%, #6b6b6b 100%)',
                WebkitBackgroundClip: 'text',
                WebkitTextFillColor: 'transparent',
                marginBottom: '0.5rem'
              }}>3</div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a', fontWeight: '600', textTransform: 'uppercase', letterSpacing: '0.05em'}}>Verticals</div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#3a3a3a', marginTop: '0.5rem'}}>9x</div>
              <div style={{fontSize: '0.75rem', color: '#8a8a8a', marginTop: '0.25rem'}}>Exponential</div>
            </div>

            <div style={{
              textAlign: 'center',
              padding: '2rem 1.5rem',
              background: 'linear-gradient(180deg, #ffffff 0%, #fafafa 100%)',
              borderRadius: '16px',
              border: '1px solid #b0b0b0',
              position: 'relative',
              transition: 'all 0.3s ease',
              cursor: 'pointer'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.transform = 'translateY(-4px)';
              e.currentTarget.style.boxShadow = '0 12px 24px rgba(0,0,0,0.12)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.transform = 'translateY(0)';
              e.currentTarget.style.boxShadow = 'none';
            }}>
              <div style={{
                fontSize: '3rem',
                fontWeight: '800',
                background: 'linear-gradient(135deg, #4a4a4a 0%, #2a2a2a 100%)',
                WebkitBackgroundClip: 'text',
                WebkitTextFillColor: 'transparent',
                marginBottom: '0.5rem'
              }}>5</div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a', fontWeight: '600', textTransform: 'uppercase', letterSpacing: '0.05em'}}>Verticals</div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#2a2a2a', marginTop: '0.5rem'}}>25x</div>
              <div style={{fontSize: '0.75rem', color: '#8a8a8a', marginTop: '0.25rem'}}>Dominant</div>
            </div>

            <div style={{
              textAlign: 'center',
              padding: '2rem 1.5rem',
              background: 'linear-gradient(180deg, #0a0a0a 0%, #1a1a1a 100%)',
              borderRadius: '16px',
              position: 'relative',
              transition: 'all 0.3s ease',
              cursor: 'pointer',
              boxShadow: '0 8px 24px rgba(0,0,0,0.15)'
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.transform = 'translateY(-4px) scale(1.02)';
              e.currentTarget.style.boxShadow = '0 16px 32px rgba(0,0,0,0.2)';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.transform = 'translateY(0) scale(1)';
              e.currentTarget.style.boxShadow = '0 8px 24px rgba(0,0,0,0.15)';
            }}>
              <div style={{
                position: 'absolute',
                top: '-10px',
                right: '-10px',
                background: 'linear-gradient(135deg, #ffd700 0%, #ffed4e 100%)',
                padding: '0.25rem 0.75rem',
                borderRadius: '100px',
                fontSize: '0.625rem',
                fontWeight: '800',
                color: '#0a0a0a',
                textTransform: 'uppercase',
                letterSpacing: '0.1em'
              }}>MAX</div>
              <div style={{
                fontSize: '3rem',
                fontWeight: '800',
                background: 'linear-gradient(135deg, #ffffff 0%, #e0e0e0 100%)',
                WebkitBackgroundClip: 'text',
                WebkitTextFillColor: 'transparent',
                marginBottom: '0.5rem'
              }}>9</div>
              <div style={{fontSize: '0.875rem', color: '#b0b0b0', fontWeight: '600', textTransform: 'uppercase', letterSpacing: '0.05em'}}>Verticals</div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#ffffff', marginTop: '0.5rem'}}>81x</div>
              <div style={{fontSize: '0.75rem', color: '#b0b0b0', marginTop: '0.25rem'}}>Monopolistic</div>
            </div>
          </div>

          {/* The Ecosystem Equation */}
          <div style={{
            padding: '3rem',
            background: 'linear-gradient(180deg, #fafafa 0%, #f5f5f5 100%)',
            borderRadius: '24px',
            border: '1px solid #e5e5e7',
            position: 'relative',
            overflow: 'hidden'
          }}>
            {/* Decorative element */}
            <div style={{
              position: 'absolute',
              top: 0,
              left: 0,
              right: 0,
              height: '4px',
              background: 'linear-gradient(90deg, transparent 0%, #0a0a0a 50%, transparent 100%)'
            }}></div>

            <h3 style={{
              fontSize: '2rem',
              fontWeight: '700',
              marginBottom: '2rem',
              color: '#0a0a0a',
              textAlign: 'center'
            }}>The Ecosystem Evolution Matrix</h3>
            
            <div style={{
              display: 'grid',
              gap: '1.5rem',
              marginBottom: '2rem'
            }}>
              <div style={{
                padding: '1.5rem',
                background: 'white',
                borderRadius: '12px',
                borderLeft: '4px solid #e5e5e7',
                transition: 'all 0.3s ease'
              }}
              onMouseEnter={(e) => e.currentTarget.style.borderLeftColor = '#d0d0d0'}
              onMouseLeave={(e) => e.currentTarget.style.borderLeftColor = '#e5e5e7'}>
                <div style={{display: 'flex', alignItems: 'center', gap: '1rem', marginBottom: '0.5rem'}}>
                  <span style={{fontSize: '0.875rem', fontWeight: '700', color: '#8a8a8a'}}>STAGE 0</span>
                  <span style={{fontSize: '1.125rem', fontWeight: '700', color: '#0a0a0a'}}>Traditional E-Commerce</span>
                </div>
                <div style={{fontSize: '0.9375rem', color: '#6b6b6b'}}>
                  Browse → Purchase → Exit → Forgotten
                </div>
                <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginTop: '0.5rem'}}>
                  Customer Lifetime: <strong>3 minutes</strong> | Retention: <strong>2%</strong>
                </div>
              </div>

              <div style={{
                padding: '1.5rem',
                background: 'white',
                borderRadius: '12px',
                borderLeft: '4px solid #d0d0d0',
                transition: 'all 0.3s ease'
              }}
              onMouseEnter={(e) => e.currentTarget.style.borderLeftColor = '#b0b0b0'}
              onMouseLeave={(e) => e.currentTarget.style.borderLeftColor = '#d0d0d0'}>
                <div style={{display: 'flex', alignItems: 'center', gap: '1rem', marginBottom: '0.5rem'}}>
                  <span style={{fontSize: '0.875rem', fontWeight: '700', color: '#8a8a8a'}}>STAGE 1</span>
                  <span style={{fontSize: '1.125rem', fontWeight: '700', color: '#0a0a0a'}}>Single Vertical Platform</span>
                </div>
                <div style={{fontSize: '0.9375rem', color: '#6b6b6b'}}>
                  Discover → Engage → Purchase → Return → Habit
                </div>
                <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginTop: '0.5rem'}}>
                  Customer Lifetime: <strong>3 months</strong> | Retention: <strong>25%</strong>
                </div>
              </div>

              <div style={{
                padding: '1.5rem',
                background: 'white',
                borderRadius: '12px',
                borderLeft: '4px solid #8a8a8a',
                transition: 'all 0.3s ease'
              }}
              onMouseEnter={(e) => e.currentTarget.style.borderLeftColor = '#6b6b6b'}
              onMouseLeave={(e) => e.currentTarget.style.borderLeftColor = '#8a8a8a'}>
                <div style={{display: 'flex', alignItems: 'center', gap: '1rem', marginBottom: '0.5rem'}}>
                  <span style={{fontSize: '0.875rem', fontWeight: '700', color: '#8a8a8a'}}>STAGE 2</span>
                  <span style={{fontSize: '1.125rem', fontWeight: '700', color: '#0a0a0a'}}>Multi-Vertical Ecosystem</span>
                </div>
                <div style={{fontSize: '0.9375rem', color: '#6b6b6b'}}>
                  Live → Create → Share → Shop → Connect → Community
                </div>
                <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginTop: '0.5rem'}}>
                  Customer Lifetime: <strong>2 years</strong> | Retention: <strong>65%</strong>
                </div>
              </div>

              <div style={{
                padding: '1.5rem',
                background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
                borderRadius: '12px',
                borderLeft: '4px solid #ffd700',
                color: 'white'
              }}>
                <div style={{display: 'flex', alignItems: 'center', gap: '1rem', marginBottom: '0.5rem'}}>
                  <span style={{fontSize: '0.875rem', fontWeight: '700', color: '#ffd700'}}>STAGE 3</span>
                  <span style={{fontSize: '1.125rem', fontWeight: '700', color: '#ffffff'}}>Full Ecosystem Dominance</span>
                </div>
                <div style={{fontSize: '0.9375rem', color: '#d0d0d0'}}>
                  Everything → Everywhere → Everyone → Always → Forever
                </div>
                <div style={{fontSize: '0.875rem', color: '#b0b0b0', marginTop: '0.5rem'}}>
                  Customer Lifetime: <strong>∞</strong> | Retention: <strong>95%</strong>
                </div>
              </div>
            </div>
            
            <div style={{
              marginTop: '2rem',
              padding: '1.5rem',
              background: 'linear-gradient(135deg, rgba(10,10,10,0.03) 0%, rgba(10,10,10,0.01) 100%)',
              borderRadius: '12px',
              textAlign: 'center'
            }}>
              <div style={{fontSize: '1.125rem', fontWeight: '700', color: '#0a0a0a', marginBottom: '0.5rem'}}>
                The Winner-Take-All Formula
              </div>
              <div style={{fontSize: '0.9375rem', color: '#6b6b6b', lineHeight: 1.6}}>
                First mover with 9 verticals captures 80% of the market. 
                Network effects compound exponentially. Competition becomes mathematically impossible.
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Pricing for Ecosystem Building - Redesigned */}
      <section className={styles.pricing}>
        <div className={styles.pricingHeader}>
          <span className={styles.badge} style={{
            background: 'linear-gradient(135deg, #0a0a0a 0%, #2a2a2a 100%)',
            color: 'white',
            padding: '0.5rem 1.5rem',
            borderRadius: '100px',
            fontSize: '0.75rem',
            fontWeight: '700',
            letterSpacing: '0.1em',
            textTransform: 'uppercase'
          }}>Investment Structure</span>
          <h2 className={styles.pricingTitle}>
            One-Time Build. Lifetime Ownership.
          </h2>
          <p className={styles.pricingSubtitle}>
            Fixed implementation cost. Minimal revenue share. Maximum control.
          </p>
        </div>

        <div className={styles.pricingGrid}>
          {/* Starter Plan */}
          <div className={styles.pricingCard}>
            <div className={styles.pricingCardHeader}>
              <div className={styles.pricingPlan}>Foundation</div>
              <h3>Market Entry</h3>
              <div className={styles.pricingDescription}>
                Perfect for testing ecosystem strategy
              </div>
            </div>
            
            <div className={styles.price}>
              <span className={styles.priceCurrency}>€</span>
              <span className={styles.priceValue}>75K</span>
              <span className={styles.pricePeriod}>one-time</span>
            </div>
            
            <div className={styles.priceRevenue}>
              Infrastructure: €2.5K/month + 2.5% revenue share
            </div>
            
            <div className={styles.featuresDivider}></div>
            
            <ul className={styles.features}>
              <li>3 core verticals</li>
              <li>100,000 MAU capacity</li>
              <li>Essential AI capabilities</li>
              <li>Standard customization</li>
              <li>Business hours support</li>
              <li>8-week implementation</li>
              <li>Basic analytics dashboard</li>
              <li>Single region deployment</li>
            </ul>
            
            <button className={styles.pricingBtn}>
              Explore Foundation
            </button>
          </div>

          {/* Growth Plan - Featured */}
          <div className={`${styles.pricingCard} ${styles.featured}`}>
            <div className={styles.popularBadge}>RECOMMENDED</div>
            <div className={styles.pricingCardHeader}>
              <div className={styles.pricingPlan}>Professional</div>
              <h3>Market Domination</h3>
              <div className={styles.pricingDescription}>
                Built for serious ecosystem builders
              </div>
            </div>
            
            <div className={styles.price}>
              <span className={styles.priceCurrency}>€</span>
              <span className={styles.priceValue}>150K</span>
              <span className={styles.pricePeriod}>one-time</span>
            </div>
            
            <div className={styles.priceRevenue}>
              Infrastructure: €5K/month + 2.0% revenue share
            </div>
            
            <div className={styles.featuresDivider}></div>
            
            <ul className={styles.features}>
              <li>6 integrated verticals</li>
              <li>1M MAU capacity</li>
              <li>Advanced AI trinity</li>
              <li>Full brand customization</li>
              <li>Priority 4h response support</li>
              <li>6-week fast-track implementation</li>
              <li>Advanced analytics & BI</li>
              <li>Multi-region deployment</li>
              <li>API access & webhooks</li>
              <li>A/B testing framework</li>
            </ul>
            
            <button className={styles.pricingBtnPrimary}>
              Start Building →
            </button>
          </div>

          {/* Enterprise Plan */}
          <div className={styles.pricingCard}>
            <div className={styles.pricingCardHeader}>
              <div className={styles.pricingPlan}>Enterprise</div>
              <h3>Industry Monopoly</h3>
              <div className={styles.pricingDescription}>
                Complete ecosystem ownership
              </div>
            </div>
            
            <div className={styles.price}>
              <span className={styles.priceCurrency}>€</span>
              <span className={styles.priceValue}>300K</span>
              <span className={styles.pricePeriod}>one-time</span>
            </div>
            
            <div className={styles.priceRevenue}>
              Infrastructure: €10K/month + 1.5% revenue share
            </div>
            
            <div className={styles.featuresDivider}></div>
            
            <ul className={styles.features}>
              <li>All 9 verticals unlocked</li>
              <li>Unlimited MAU capacity</li>
              <li>Custom AI model training</li>
              <li>White-label solution</li>
              <li>Dedicated success team</li>
              <li>4-week priority implementation</li>
              <li>Custom analytics platform</li>
              <li>Global deployment</li>
              <li>Source code access option</li>
              <li>Quarterly strategy sessions</li>
              <li>Custom feature development</li>
              <li>On-premise deployment available</li>
            </ul>
            
            <button className={styles.pricingBtn}>
              Contact Sales
            </button>
          </div>
        </div>

        {/* Pricing Comparison */}
        <div style={{
          maxWidth: '1000px',
          margin: '4rem auto 0',
          padding: '2rem',
          background: 'linear-gradient(135deg, rgba(10,10,10,0.03) 0%, rgba(10,10,10,0.01) 100%)',
          borderRadius: '16px',
          textAlign: 'center'
        }}>
          <h3 style={{fontSize: '1.5rem', marginBottom: '1rem', color: '#0a0a0a'}}>
            Compare to Traditional Platforms
          </h3>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(3, 1fr)',
            gap: '2rem',
            marginTop: '2rem'
          }}>
            <div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>
                Amazon/Shopify Fees
              </div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#ff4444'}}>
                15-45% forever
              </div>
            </div>
            <div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>
                Our Revenue Share
              </div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#0a0a0a'}}>
                1.5-2.5% only
              </div>
            </div>
            <div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>
                Your Annual Savings
              </div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#00aa00'}}>
                €100K-€1M+
              </div>
            </div>
          </div>
        </div>

        <div style={{
          textAlign: 'center',
          marginTop: '3rem',
          padding: '2rem',
          background: '#f5f5f7',
          borderRadius: '16px'
        }}>
          <h4>Compare: Building vs Buying</h4>
          <div style={{display: 'flex', justifyContent: 'center', gap: '4rem', flexWrap: 'wrap', marginTop: '1.5rem'}}>
            <div>
              <div style={{fontSize: '0.875rem', color: '#666'}}>Build Your Own TikTok</div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#ff4444'}}>€10M+ & 2 years</div>
            </div>
            <div>
              <div style={{fontSize: '0.875rem', color: '#666'}}>Use Our Platform</div>
              <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#00a86b'}}>€100K & 8 weeks</div>
            </div>
          </div>
        </div>
      </section>

      {/* The Revolution CTA */}
      <section className={styles.ctaSection}>
        <h2>The Platform Wars Have Begun</h2>
        <p>Every industry will have its own TikTok. Will you build it or join someone else's?</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary}>
            Build Your Ecosystem Now →
          </button>
          <button className={styles.ctaSecondary}>
            See Live Demo
          </button>
        </div>
        <p style={{marginTop: '2rem', fontSize: '0.875rem', color: '#666'}}>
          8-week guarantee • Success-based pricing • You own everything
        </p>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          <div className={styles.footerBrand}>
            <h3>Ecosystem OS</h3>
            <p>Don't use platforms. Be the platform.</p>
            <div style={{marginTop: '1rem'}}>
              <p style={{fontSize: '0.875rem', color: '#888'}}>
                40+ Microservices • 9 Verticals • Infinite Possibilities
              </p>
            </div>
          </div>
          <div className={styles.footerLinks}>
            <div>
              <h4>Build Your</h4>
              <a href="#">Own TikTok</a>
              <a href="#">Own Instagram</a>
              <a href="#">Own Facebook</a>
              <a href="#">Own Amazon</a>
            </div>
            <div>
              <h4>Verticals</h4>
              <Link href="/demo/verticals">Products</Link>
              <Link href="/demo/verticals">Services</Link>
              <Link href="/demo/verticals">Properties</Link>
              <Link href="/demo/verticals">Automotive</Link>
            </div>
            <div>
              <h4>Technology</h4>
              <Link href="/demo/infrastructure">40+ Microservices</Link>
              <Link href="/demo/intelligence">AI Trinity</Link>
              <Link href="/demo/social">Social Engine</Link>
              <Link href="/demo/commerce">Commerce Core</Link>
            </div>
            <div>
              <h4>Success Stories</h4>
              <a href="#">CarTok Case Study</a>
              <a href="#">FoodGram Story</a>
              <a href="#">PropertyBook</a>
              <a href="#">Your Industry Next</a>
            </div>
          </div>
        </div>
        <div className={styles.footerBottom}>
          <p>© 2024 Ecosystem OS. The future isn't multi-channel. It's multi-universe.</p>
        </div>
      </footer>

      {/* Ecosystem Builder Modal */}
      {showEcosystemBuilder && (
        <div style={{
          position: 'fixed',
          top: 0,
          left: 0,
          right: 0,
          bottom: 0,
          background: 'rgba(0,0,0,0.8)',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          zIndex: 1000
        }}>
          <div style={{
            background: 'white',
            borderRadius: '20px',
            padding: '3rem',
            maxWidth: '600px',
            width: '90%'
          }}>
            <h2 style={{marginBottom: '1.5rem'}}>Start Building Your Ecosystem</h2>
            <p style={{marginBottom: '2rem', color: '#666'}}>
              Tell us your vision. We'll show you how to build your own TikTok, Instagram, or Facebook 
              specialized for your industry in just 8 weeks.
            </p>
            
            <input
              type="text"
              placeholder="Your name"
              style={{
                width: '100%',
                padding: '1rem',
                marginBottom: '1rem',
                border: '1px solid #e5e5e7',
                borderRadius: '8px'
              }}
            />
            
            <input
              type="email"
              placeholder="Email"
              style={{
                width: '100%',
                padding: '1rem',
                marginBottom: '1rem',
                border: '1px solid #e5e5e7',
                borderRadius: '8px'
              }}
            />
            
            <textarea
              placeholder="Describe your ecosystem vision (e.g., 'TikTok for automotive enthusiasts')"
              style={{
                width: '100%',
                padding: '1rem',
                marginBottom: '1.5rem',
                border: '1px solid #e5e5e7',
                borderRadius: '8px',
                minHeight: '100px'
              }}
            />
            
            <div style={{display: 'flex', gap: '1rem'}}>
              <button 
                className={styles.primaryBtn}
                style={{flex: 1}}
              >
                Get Ecosystem Blueprint →
              </button>
              <button 
                onClick={() => setShowEcosystemBuilder(false)}
                style={{
                  flex: 1,
                  padding: '1rem',
                  border: '1px solid #e5e5e7',
                  borderRadius: '8px',
                  background: 'white',
                  cursor: 'pointer'
                }}
              >
                Close
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}