'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function PlatformBuilderContent() {
  const t = useTranslations('PlatformBuilder');
  const [selectedPlatform, setSelectedPlatform] = useState('amazon');
  const [selectedIndustry, setSelectedIndustry] = useState('retail');

  const platforms = {
    amazon: {
      name: 'Your Own Amazon',
      icon: '🛒',
      description: 'Multi-vendor marketplace with logistics',
      original: {
        name: 'Amazon',
        valuation: '$1.7 Trillion',
        commission: '8-45% fees',
        control: 'They control everything'
      },
      yourVersion: {
        name: 'Your Marketplace Empire',
        features: [
          'Multi-vendor marketplace infrastructure',
          'AI-powered product recommendations',
          'Integrated fulfillment network',
          'One-click checkout system',
          'Review and rating engine',
          'Prime-style membership programs',
          'Same-day delivery orchestration',
          'Dynamic pricing algorithms'
        ],
        metrics: {
          vendors: 'Unlimited vendors',
          products: '100M+ products',
          transactions: '1M+ daily',
          commission: 'You set the fees'
        }
      },
      industries: {
        retail: {
          name: 'Retail Marketplace',
          example: 'Fashion, Electronics, Home Goods',
          potential: '€10B+ market in Europe',
          features: ['Product catalog', 'Inventory sync', 'Returns management']
        },
        automotive: {
          name: 'Auto Parts Marketplace',
          example: 'Parts, Accessories, Services',
          potential: '€75B automotive aftermarket',
          features: ['VIN decoder', 'Compatibility matching', 'Garage integration']
        },
        food: {
          name: 'Food & Grocery Platform',
          example: 'Restaurants, Groceries, Meal Kits',
          potential: '€500B food delivery market',
          features: ['Real-time tracking', 'Kitchen management', 'Dietary filters']
        },
        b2b: {
          name: 'B2B Wholesale Platform',
          example: 'Industrial Supplies, Office Equipment',
          potential: '€20T B2B e-commerce',
          features: ['Bulk pricing', 'Net terms', 'Purchase orders']
        }
      }
    },
    netflix: {
      name: 'Your Own Netflix',
      icon: '📺',
      description: 'Streaming platform with live and VOD',
      original: {
        name: 'Netflix',
        valuation: '$240 Billion',
        subscription: '$15.49/month',
        control: 'They decide content'
      },
      yourVersion: {
        name: 'Your Streaming Empire',
        features: [
          'Live streaming infrastructure',
          'Video-on-demand platform',
          'Multi-quality adaptive streaming',
          'Offline download capability',
          'AI content recommendations',
          'Original content production tools',
          'Subscription management system',
          'Multi-profile support'
        ],
        metrics: {
          concurrent: '1M+ viewers',
          content: 'Unlimited content',
          quality: '4K/HDR support',
          monetization: 'Subs + PPV + Ads'
        }
      },
      industries: {
        entertainment: {
          name: 'Entertainment Streaming',
          example: 'Movies, Series, Documentaries',
          potential: '€200B streaming market',
          features: ['Content licensing', 'DRM protection', 'Binge features']
        },
        education: {
          name: 'Educational Platform',
          example: 'Courses, Tutorials, Certifications',
          potential: '€400B EdTech market',
          features: ['Progress tracking', 'Certificates', 'Interactive content']
        },
        fitness: {
          name: 'Fitness Streaming',
          example: 'Workouts, Yoga, Nutrition',
          potential: '€100B fitness industry',
          features: ['Live classes', 'Progress tracking', 'Community challenges']
        },
        gaming: {
          name: 'Gaming Platform',
          example: 'Game streaming, Esports, Tutorials',
          potential: '€180B gaming market',
          features: ['Ultra-low latency', 'Chat integration', 'Tournament system']
        }
      }
    },
    tiktok: {
      name: 'Your Own TikTok',
      icon: '📱',
      description: 'Viral social platform with commerce',
      original: {
        name: 'TikTok',
        valuation: '$225 Billion',
        users: '1.5B users',
        control: 'Algorithm controls you'
      },
      yourVersion: {
        name: 'Your Social Empire',
        features: [
          'Vertical video feed engine',
          'AI-powered For You algorithm',
          'Live streaming with gifts',
          'Duets and collaboration tools',
          'AR filters and effects',
          'Sound library and trends',
          'Creator monetization tools',
          'Integrated e-commerce'
        ],
        metrics: {
          users: '10M+ users',
          videos: '1B+ daily views',
          engagement: '60 min daily',
          viral: '8x coefficient'
        }
      },
      industries: {
        fashion: {
          name: 'Fashion Social Platform',
          example: 'Outfits, Trends, Shopping',
          potential: '€500B fashion industry',
          features: ['Virtual try-on', 'Style matching', 'Influencer collabs']
        },
        food: {
          name: 'Food Social Network',
          example: 'Recipes, Restaurants, Reviews',
          potential: '€8T food industry',
          features: ['Recipe sharing', 'Restaurant booking', 'Food delivery']
        },
        travel: {
          name: 'Travel Social Platform',
          example: 'Destinations, Hotels, Experiences',
          potential: '€1.9T travel industry',
          features: ['Trip planning', 'Booking integration', 'Local guides']
        },
        realestate: {
          name: 'Property Social Network',
          example: 'Homes, Design, Neighborhoods',
          potential: '€30T real estate market',
          features: ['Virtual tours', 'Agent connections', 'Mortgage tools']
        }
      }
    },
    ecosystem: {
      name: 'Complete Ecosystem',
      icon: '🌍',
      description: 'Amazon + Netflix + TikTok Combined',
      original: {
        name: 'Big Tech Combined',
        valuation: '$5+ Trillion',
        control: 'Total monopoly',
        data: 'They own everything'
      },
      yourVersion: {
        name: 'Your Digital Universe',
        features: [
          'Everything from Amazon, Netflix, and TikTok',
          'Unified user experience across all services',
          'Cross-platform data and AI insights',
          'Single sign-on and payment system',
          'Integrated loyalty and rewards',
          'Omnichannel customer journey',
          'Network effects multiplied',
          'Complete digital sovereignty'
        ],
        metrics: {
          services: 'All-in-one',
          scale: 'Unlimited',
          control: '100% yours',
          value: 'Exponential'
        }
      },
      industries: {
        automotive: {
          name: 'Automotive Ecosystem',
          example: 'CarTok + AutoFlix + CarZon',
          potential: '€2.5T automotive market',
          features: ['Car social network', 'Auto streaming', 'Parts marketplace', 'Service booking']
        },
        healthcare: {
          name: 'Healthcare Ecosystem',
          example: 'HealthTok + MedFlix + CareZon',
          potential: '€12T healthcare market',
          features: ['Health social', 'Medical education', 'Pharmacy marketplace', 'Telehealth']
        },
        realestate: {
          name: 'Real Estate Ecosystem',
          example: 'PropTok + HomeFlix + EstateZon',
          potential: '€30T property market',
          features: ['Property social', 'Virtual tours', 'Marketplace', 'Services']
        },
        fashion: {
          name: 'Fashion Ecosystem',
          example: 'StyleTok + FashionFlix + WearZon',
          potential: '€2T fashion market',
          features: ['Fashion social', 'Runway streaming', 'Clothing marketplace', 'Styling services']
        }
      }
    }
  };

  const industries = [
    { id: 'retail', name: 'Retail & E-commerce', size: '€5T' },
    { id: 'automotive', name: 'Automotive', size: '€2.5T' },
    { id: 'food', name: 'Food & Beverage', size: '€8T' },
    { id: 'realestate', name: 'Real Estate', size: '€30T' },
    { id: 'healthcare', name: 'Healthcare', size: '€12T' },
    { id: 'fashion', name: 'Fashion & Beauty', size: '€2T' },
    { id: 'education', name: 'Education', size: '€7T' },
    { id: 'fitness', name: 'Fitness & Wellness', size: '€4.5T' },
    { id: 'entertainment', name: 'Entertainment', size: '€2.3T' },
    { id: 'travel', name: 'Travel & Tourism', size: '€9T' },
    { id: 'gaming', name: 'Gaming', size: '€180B' },
    { id: 'b2b', name: 'B2B Commerce', size: '€20T' }
  ];

  const buildProcess = [
    {
      week: 'Week 1-2',
      phase: 'Discovery & Architecture',
      activities: [
        'Analyze your industry and competition',
        'Map customer journey and pain points',
        'Design platform architecture',
        'Select features and integrations'
      ]
    },
    {
      week: 'Week 3-4',
      phase: 'Platform Configuration',
      activities: [
        'Configure selected microservices',
        'Customize UI/UX for your brand',
        'Set up payment and logistics',
        'Train AI for your industry'
      ]
    },
    {
      week: 'Week 5-6',
      phase: 'Content & Testing',
      activities: [
        'Import initial content/products',
        'Set up vendor onboarding',
        'Configure algorithms',
        'Beta testing with select users'
      ]
    },
    {
      week: 'Week 7-8',
      phase: 'Launch & Scale',
      activities: [
        'Soft launch to early adopters',
        'Marketing campaign activation',
        'Monitor and optimize',
        'Scale infrastructure as needed'
      ]
    }
  ];

  const successStories = [
    {
      name: 'AutoStream',
      type: 'Automotive Netflix',
      description: 'Car reviews, racing, tutorials',
      metrics: {
        subscribers: '2.5M',
        revenue: '€25M ARR',
        content: '50K hours',
        growth: '400% YoY'
      }
    },
    {
      name: 'FashionVerse',
      type: 'Fashion TikTok + Amazon',
      description: 'Social shopping for fashion',
      metrics: {
        users: '5M',
        gmv: '€150M',
        engagement: '45 min/day',
        conversion: '12%'
      }
    },
    {
      name: 'FoodHub',
      type: 'Complete Food Ecosystem',
      description: 'Recipes + Delivery + Streaming',
      metrics: {
        ecosystem: '10M users',
        revenue: '€500M',
        restaurants: '50K',
        growth: '600% YoY'
      }
    }
  ];

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Platform Builder
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/platform-builder" style={{color: '#000', fontWeight: 700}}>Platform Builder</Link>
            <Link href="/demo/features">Features</Link>
            <Link href="/demo/use-cases">Use Cases</Link>
            <Link href="/demo/commerce">Commerce</Link>
            <Link href="/demo/social">Social</Link>
            <button className={styles.navCta}>Build Your Platform</button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge}>
            Build Your Amazon • Create Your Netflix • Launch Your TikTok • Or All Three Combined
          </div>
          
          <h1 className={styles.heroTitle}>
            <span className={styles.heroGradient}>
              Don't Use Their Platforms. Build Your Own.
            </span>
          </h1>
          
          <p className={styles.heroSubtitle}>
            Whether you want to build the Amazon of automotive, the Netflix of education, or the TikTok 
            of real estate - or combine all three into one super-platform - we provide the complete 
            infrastructure. Your industry. Your rules. Your platform. Launch in 8 weeks.
          </p>

          <div className={styles.heroCta}>
            <button className={styles.primaryBtn}>
              Start Building Your Platform →
            </button>
            <button className={styles.ghostBtn}>
              Calculate Platform Value
            </button>
          </div>

          <div className={styles.heroMetrics}>
            <div className={styles.metric}>
              <div className={styles.metricValue}>8 weeks</div>
              <div className={styles.metricLabel}>To Launch</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>40+</div>
              <div className={styles.metricLabel}>Microservices</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>100%</div>
              <div className={styles.metricLabel}>Your Control</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>∞</div>
              <div className={styles.metricLabel}>Scale</div>
            </div>
          </div>
        </div>
      </section>

      {/* Platform Selector */}
      <section style={{background: '#f5f5f7', padding: '4rem 0'}}>
        <div style={{maxWidth: '1400px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{textAlign: 'center', marginBottom: '3rem'}}>
            <h2 style={{fontSize: '2.5rem', marginBottom: '1rem'}}>
              Choose Your Platform Type
            </h2>
            <p style={{fontSize: '1.25rem', color: '#666'}}>
              Build one platform or combine them all into your ecosystem
            </p>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
            gap: '1.5rem',
            marginBottom: '3rem'
          }}>
            {Object.entries(platforms).map(([key, platform]) => (
              <button
                key={key}
                onClick={() => setSelectedPlatform(key)}
                style={{
                  padding: '2rem',
                  border: `3px solid ${selectedPlatform === key ? '#00a86b' : '#e5e5e7'}`,
                  borderRadius: '16px',
                  background: selectedPlatform === key ? 'linear-gradient(135deg, #00a86b10 0%, #00a86b05 100%)' : 'white',
                  cursor: 'pointer',
                  textAlign: 'center',
                  transition: 'all 0.3s'
                }}
              >
                <div style={{fontSize: '3rem', marginBottom: '1rem'}}>
                  {platform.icon}
                </div>
                <h3 style={{fontSize: '1.5rem', marginBottom: '0.5rem'}}>
                  {platform.name}
                </h3>
                <p style={{color: '#666', fontSize: '0.9375rem'}}>
                  {platform.description}
                </p>
                {key === 'ecosystem' && (
                  <div style={{
                    marginTop: '1rem',
                    padding: '0.5rem',
                    background: '#FFD700',
                    borderRadius: '20px',
                    fontSize: '0.75rem',
                    fontWeight: '600',
                    color: '#000'
                  }}>
                    MOST POWERFUL
                  </div>
                )}
              </button>
            ))}
          </div>

          {/* Platform Details */}
          <div style={{
            display: 'grid',
            gridTemplateColumns: '1fr 1fr',
            gap: '2rem',
            marginBottom: '3rem'
          }}>
            {/* Original Platform */}
            <div style={{
              padding: '2rem',
              background: '#fff4f4',
              borderRadius: '16px',
              border: '2px solid #ff4444'
            }}>
              <h3 style={{marginBottom: '1.5rem', display: 'flex', justifyContent: 'space-between'}}>
                {platforms[selectedPlatform].original.name}
                <span style={{
                  fontSize: '0.875rem',
                  padding: '0.25rem 0.75rem',
                  background: '#ff4444',
                  color: 'white',
                  borderRadius: '20px'
                }}>
                  THEIR CONTROL
                </span>
              </h3>
              <div style={{marginBottom: '1rem'}}>
                <strong>Valuation:</strong> {platforms[selectedPlatform].original.valuation}
              </div>
              {platforms[selectedPlatform].original.commission && (
                <div style={{marginBottom: '1rem'}}>
                  <strong>Commission:</strong> {platforms[selectedPlatform].original.commission}
                </div>
              )}
              {platforms[selectedPlatform].original.subscription && (
                <div style={{marginBottom: '1rem'}}>
                  <strong>Cost:</strong> {platforms[selectedPlatform].original.subscription}
                </div>
              )}
              {platforms[selectedPlatform].original.users && (
                <div style={{marginBottom: '1rem'}}>
                  <strong>Users:</strong> {platforms[selectedPlatform].original.users}
                </div>
              )}
              <div style={{
                padding: '1rem',
                background: '#ffeeee',
                borderRadius: '8px',
                marginTop: '1rem'
              }}>
                <strong>Problem:</strong> {platforms[selectedPlatform].original.control}
                {platforms[selectedPlatform].original.data && ` ${platforms[selectedPlatform].original.data}`}
              </div>
            </div>

            {/* Your Platform */}
            <div style={{
              padding: '2rem',
              background: '#f0fff4',
              borderRadius: '16px',
              border: '2px solid #00a86b'
            }}>
              <h3 style={{marginBottom: '1.5rem', display: 'flex', justifyContent: 'space-between'}}>
                {platforms[selectedPlatform].yourVersion.name}
                <span style={{
                  fontSize: '0.875rem',
                  padding: '0.25rem 0.75rem',
                  background: '#00a86b',
                  color: 'white',
                  borderRadius: '20px'
                }}>
                  YOUR CONTROL
                </span>
              </h3>
              <h4 style={{marginBottom: '1rem'}}>Platform Features:</h4>
              <ul style={{listStyle: 'none', padding: 0, marginBottom: '1.5rem'}}>
                {platforms[selectedPlatform].yourVersion.features.slice(0, 5).map((feature, idx) => (
                  <li key={idx} style={{
                    padding: '0.5rem 0',
                    borderBottom: idx < 4 ? '1px solid #e0ffe0' : 'none'
                  }}>
                    ✅ {feature}
                  </li>
                ))}
              </ul>
              <div style={{
                display: 'grid',
                gridTemplateColumns: '1fr 1fr',
                gap: '1rem'
              }}>
                {Object.entries(platforms[selectedPlatform].yourVersion.metrics).map(([key, value]) => (
                  <div key={key} style={{
                    padding: '0.75rem',
                    background: '#e0ffe0',
                    borderRadius: '8px',
                    textAlign: 'center'
                  }}>
                    <div style={{fontSize: '1.125rem', fontWeight: '700', color: '#00a86b'}}>
                      {value}
                    </div>
                    <div style={{fontSize: '0.75rem', color: '#666', textTransform: 'capitalize'}}>
                      {key}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* Industry Selection */}
          <div style={{
            padding: '2rem',
            background: 'white',
            borderRadius: '16px',
            border: '2px solid #e5e5e7'
          }}>
            <h3 style={{marginBottom: '1.5rem'}}>Choose Your Industry</h3>
            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fill, minmax(200px, 1fr))',
              gap: '1rem',
              marginBottom: '2rem'
            }}>
              {industries.map(industry => (
                <button
                  key={industry.id}
                  onClick={() => setSelectedIndustry(industry.id)}
                  style={{
                    padding: '1rem',
                    border: `2px solid ${selectedIndustry === industry.id ? '#00a86b' : '#e5e5e7'}`,
                    borderRadius: '8px',
                    background: selectedIndustry === industry.id ? '#00a86b' : 'white',
                    color: selectedIndustry === industry.id ? 'white' : '#000',
                    cursor: 'pointer',
                    textAlign: 'left'
                  }}
                >
                  <div style={{fontWeight: '600'}}>{industry.name}</div>
                  <div style={{fontSize: '0.875rem', opacity: 0.8}}>
                    Market size: {industry.size}
                  </div>
                </button>
              ))}
            </div>

            {/* Industry-Specific Configuration */}
            {platforms[selectedPlatform].industries[selectedIndustry] && (
              <div style={{
                padding: '1.5rem',
                background: 'linear-gradient(135deg, #00a86b10 0%, #00a86b05 100%)',
                borderRadius: '12px',
                border: '1px solid #00a86b30'
              }}>
                <h4 style={{marginBottom: '1rem'}}>
                  Your Configuration: {platforms[selectedPlatform].industries[selectedIndustry].name}
                </h4>
                <p style={{marginBottom: '1rem', color: '#666'}}>
                  {platforms[selectedPlatform].industries[selectedIndustry].example}
                </p>
                <div style={{marginBottom: '1rem'}}>
                  <strong>Market Potential:</strong> {platforms[selectedPlatform].industries[selectedIndustry].potential}
                </div>
                <div>
                  <strong>Industry-Specific Features:</strong>
                  <ul style={{margin: '0.5rem 0 0', padding: '0 0 0 1.5rem'}}>
                    {platforms[selectedPlatform].industries[selectedIndustry].features.map((feature, idx) => (
                      <li key={idx}>{feature}</li>
                    ))}
                  </ul>
                </div>
              </div>
            )}
          </div>
        </div>
      </section>

      {/* Build Process */}
      <section className={styles.timeline}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>8-Week Journey</span>
          <h2>From Vision to Platform Launch</h2>
          <p>Our proven process for building your platform empire</p>
        </div>

        <div className={styles.timelineContainer}>
          {buildProcess.map((phase, idx) => (
            <div key={idx} className={styles.timelineItem}>
              <div className={styles.timelinePhase}>{phase.week}</div>
              <div className={styles.timelineContent}>
                <h3>{phase.phase}</h3>
                <ul style={{margin: '1rem 0 0', padding: '0 0 0 1.5rem'}}>
                  {phase.activities.map((activity, i) => (
                    <li key={i} style={{marginBottom: '0.5rem'}}>
                      {activity}
                    </li>
                  ))}
                </ul>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Success Stories */}
      <section className={styles.successStories}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>Real Platforms</span>
          <h2>They Built Their Own Amazon, Netflix, and TikTok</h2>
          <p>Industry leaders who escaped platform dependency</p>
        </div>

        <div style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
          gap: '2rem',
          maxWidth: '1200px',
          margin: '3rem auto',
          padding: '0 2rem'
        }}>
          {successStories.map((story, idx) => (
            <div key={idx} className={styles.successCard}>
              <div style={{
                padding: '0.5rem 1rem',
                background: '#00a86b',
                color: 'white',
                borderRadius: '20px',
                display: 'inline-block',
                fontSize: '0.875rem',
                fontWeight: '600',
                marginBottom: '1rem'
              }}>
                {story.type}
              </div>
              
              <h3 style={{fontSize: '1.75rem', marginBottom: '0.5rem'}}>
                {story.name}
              </h3>
              
              <p style={{color: '#666', marginBottom: '1.5rem'}}>
                {story.description}
              </p>
              
              <div style={{
                display: 'grid',
                gridTemplateColumns: '1fr 1fr',
                gap: '1rem'
              }}>
                {Object.entries(story.metrics).map(([key, value]) => (
                  <div key={key} style={{
                    padding: '0.75rem',
                    background: '#f5f5f7',
                    borderRadius: '8px',
                    textAlign: 'center'
                  }}>
                    <div style={{fontSize: '1.25rem', fontWeight: '700', color: '#00a86b'}}>
                      {value}
                    </div>
                    <div style={{fontSize: '0.75rem', color: '#666', textTransform: 'capitalize'}}>
                      {key}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* The Choice */}
      <section style={{
        background: '#1e1e1e',
        color: 'white',
        padding: '6rem 0'
      }}>
        <div style={{maxWidth: '1000px', margin: '0 auto', padding: '0 2rem', textAlign: 'center'}}>
          <h2 style={{fontSize: '3rem', marginBottom: '2rem'}}>
            The Simple Truth
          </h2>
          <div style={{fontSize: '1.5rem', lineHeight: 1.8, marginBottom: '3rem'}}>
            <p style={{marginBottom: '1.5rem'}}>
              Amazon makes <span style={{color: '#FFD700'}}>$469 billion</span> per year.
            </p>
            <p style={{marginBottom: '1.5rem'}}>
              Netflix makes <span style={{color: '#FFD700'}}>$33 billion</span> per year.
            </p>
            <p style={{marginBottom: '1.5rem'}}>
              TikTok makes <span style={{color: '#FFD700'}}>$16 billion</span> per year.
            </p>
            <p style={{fontSize: '2rem', marginTop: '2rem', color: '#00a86b'}}>
              They built platforms. You use them. They get rich.
            </p>
            <p style={{fontSize: '2.5rem', marginTop: '2rem', fontWeight: '700'}}>
              It's time to build your own.
            </p>
          </div>
          
          <button style={{
            padding: '1.5rem 3rem',
            background: '#00a86b',
            color: 'white',
            border: 'none',
            borderRadius: '12px',
            fontSize: '1.25rem',
            fontWeight: '600',
            cursor: 'pointer'
          }}>
            Start Building Your Platform Empire →
          </button>
        </div>
      </section>

      {/* CTA Section */}
      <section className={styles.ctaSection}>
        <h2>Your Platform. Your Rules. Your Empire.</h2>
        <p>Join the platform revolution. Build your Amazon, Netflix, or TikTok in 8 weeks.</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary}>
            Get Your Platform Blueprint →
          </button>
          <button className={styles.ctaSecondary}>
            Calculate Platform Value
          </button>
        </div>
        <p style={{marginTop: '2rem', fontSize: '0.875rem', color: '#666'}}>
          White-label solution • Your branding • Complete ownership • Unlimited scale
        </p>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          <div className={styles.footerBrand}>
            <h3>Platform Builder</h3>
            <p>Stop renting. Start owning. Build your digital empire.</p>
          </div>
          <div className={styles.footerLinks}>
            <div>
              <h4>Build Your Own</h4>
              <a href="#">Amazon Alternative</a>
              <a href="#">Netflix Clone</a>
              <a href="#">TikTok Platform</a>
              <a href="#">Complete Ecosystem</a>
            </div>
            <div>
              <h4>Industries</h4>
              <a href="#">Automotive</a>
              <a href="#">Real Estate</a>
              <a href="#">Healthcare</a>
              <a href="#">Fashion</a>
            </div>
            <div>
              <h4>Resources</h4>
              <a href="/demo/features">Platform Features</a>
              <a href="/demo/use-cases">Use Cases</a>
              <a href="/demo/resources">Documentation</a>
              <a href="#">ROI Calculator</a>
            </div>
            <div>
              <h4>Get Started</h4>
              <a href="#">Platform Assessment</a>
              <a href="#">Custom Blueprint</a>
              <a href="#">Book Strategy Call</a>
              <a href="#">8-Week Launch Plan</a>
            </div>
          </div>
        </div>
        <div className={styles.footerBottom}>
          <p>© 2024 Platform Builder. The future belongs to platform owners, not platform users.</p>
        </div>
      </footer>
    </div>
  );
}