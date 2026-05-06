'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function SocialPageContent() {
  const t = useTranslations('DemoPage');
  const [selectedPlatform, setSelectedPlatform] = useState('tiktok');
  const [activeFeature, setActiveFeature] = useState('algorithm');

  const socialPlatforms = {
    tiktok: {
      name: 'TikTok',
      users: '1.5B users',
      valuation: '$225B valuation',
      problems: [
        { issue: 'Algorithm Control', detail: 'Changes daily, shadowbans without warning or explanation' },
        { issue: 'Revenue Share', detail: 'Creator fund pays $0.02-0.04 per 1000 views (99.96% kept by TikTok)' },
        { issue: 'Data Access', detail: 'Zero access to follower data, viewing patterns, or contact info' },
        { issue: 'Content Rights', detail: 'Can delete, ban, or demonetize without appeal process' },
        { issue: 'Platform Risk', detail: 'Regulatory bans, overnight algorithm changes destroy reach' }
      ],
      yourPlatform: {
        control: 'You own the algorithm, set the rules, control visibility',
        revenue: 'Keep 100% of ad revenue, sponsorships, and sales',
        data: 'Complete access to all user data, behaviors, and patterns',
        content: 'Your content, your rules, your monetization strategy',
        risk: 'Zero platform dependency, complete business continuity'
      }
    },
    instagram: {
      name: 'Instagram',
      users: '2.4B users',
      valuation: '$100B+ valuation',
      problems: [
        { issue: 'Organic Reach', detail: 'Dropped from 100% to <10% to force ad spending' },
        { issue: 'Shopping Fees', detail: '5% commission on sales + payment processing fees' },
        { issue: 'Algorithm Games', detail: 'Must post Reels, Stories, Posts daily to maintain visibility' },
        { issue: 'Data Ownership', detail: 'No access to emails, phones, or customer purchase data' },
        { issue: 'Competition', detail: 'Shows competitor content to your followers constantly' }
      ],
      yourPlatform: {
        control: '100% organic reach to all followers, always',
        revenue: 'Zero fees on sales, keep all revenue',
        data: 'Own every interaction, contact, and transaction',
        content: 'Your aesthetic, your brand, your rules',
        risk: 'No competition shown, exclusive audience access'
      }
    },
    youtube: {
      name: 'YouTube',
      users: '2.7B users',
      valuation: '$180B valuation',
      problems: [
        { issue: 'Revenue Split', detail: 'Takes 45% of all ad revenue generated' },
        { issue: 'Demonetization', detail: 'Can demonetize or delete channel without warning' },
        { issue: 'Algorithm Control', detail: 'Recommends competitors, controls all discovery' },
        { issue: 'Content ID', detail: 'False claims can destroy revenue instantly' },
        { issue: 'Premium Walls', detail: 'Features locked behind YouTube Premium subscriptions' }
      ],
      yourPlatform: {
        control: 'Keep 100% of revenue from ads, subscriptions, tips',
        revenue: 'Direct monetization without platform cuts',
        data: 'Full analytics on every view, click, and conversion',
        content: 'No content ID issues, no false claims',
        risk: 'Build direct subscriber relationships'
      }
    },
    twitter: {
      name: 'X (Twitter)',
      users: '550M users',
      valuation: '$15B valuation',
      problems: [
        { issue: 'Pay to Play', detail: 'Must pay $8/month for basic visibility' },
        { issue: 'API Costs', detail: '$42,000/month for enterprise API access' },
        { issue: 'Zero Monetization', detail: 'No built-in monetization except Blue revenue share' },
        { issue: 'Toxic Environment', detail: 'Bots, trolls, and harassment drive users away' },
        { issue: 'Unstable Platform', detail: 'Daily changes, features removed, constant chaos' }
      ],
      yourPlatform: {
        control: 'Free visibility for all, no pay-to-play mechanics',
        revenue: 'Built-in monetization from day one',
        data: 'Complete conversation and engagement data',
        content: 'Healthy community with your moderation rules',
        risk: 'Stable platform with consistent features'
      }
    }
  };

  const platformFeatures = {
    algorithm: {
      title: 'Algorithm Control',
      description: 'You decide what content gets promoted and how discovery works',
      features: [
        'Set your own ranking factors',
        'Promote quality over engagement bait',
        'No shadowbanning or hidden penalties',
        'Transparent recommendation system',
        'Custom feeds for different user segments'
      ],
      impact: '5x higher engagement rates'
    },
    monetization: {
      title: 'Revenue Streams',
      description: 'Multiple monetization options built into the platform core',
      features: [
        'Direct creator payments (tips, subscriptions)',
        'Integrated commerce on every post',
        'Ad revenue sharing (you set the split)',
        'Paid content and exclusive access',
        'Virtual gifts and live commerce'
      ],
      impact: '40x higher creator earnings'
    },
    creation: {
      title: 'Content Tools',
      description: 'Professional creation suite that rivals any major platform',
      features: [
        'AI-powered editing and effects',
        'Licensed music library included',
        'Collaboration and duet features',
        'Templates and trending formats',
        'Multi-format support (video, photo, text, audio)'
      ],
      impact: '3x faster content creation'
    },
    analytics: {
      title: 'Data Intelligence',
      description: 'Complete visibility into every metric that matters',
      features: [
        'Real-time performance tracking',
        'Audience demographics and psychographics',
        'Content performance predictions',
        'Revenue attribution modeling',
        'Competitor and trend analysis'
      ],
      impact: '10x better decision making'
    },
    community: {
      title: 'Community Building',
      description: 'Foster genuine connections and loyal communities',
      features: [
        'Groups and subcommittees',
        'Events and live experiences',
        'Challenges and competitions',
        'Direct messaging and video calls',
        'Moderation tools you control'
      ],
      impact: '85% monthly retention'
    },
    infrastructure: {
      title: 'Technical Power',
      description: 'Enterprise-grade infrastructure that scales infinitely',
      features: [
        'Global CDN for instant loading',
        'Live streaming with <2s latency',
        '4K video support standard',
        '99.99% uptime guarantee',
        'API access for integrations'
      ],
      impact: '12M concurrent users supported'
    }
  };

  const successMetrics = [
    {
      metric: '€2.4B',
      label: 'Platform GMV Generated',
      description: 'Total commerce volume across client platforms'
    },
    {
      metric: '45M+',
      label: 'Active Users',
      description: 'Across all deployed social platforms'
    },
    {
      metric: '340%',
      label: 'Average ROI',
      description: 'First year return on platform investment'
    },
    {
      metric: '8 weeks',
      label: 'Launch Time',
      description: 'From concept to live platform'
    }
  ];

  const caseStudies = [
    {
      name: 'FashionVerse',
      type: 'Fashion Industry Social Platform',
      stats: {
        users: '2.3M active users',
        revenue: '€48M annual revenue',
        growth: '340% year-over-year'
      },
      story: 'Built their own fashion-focused social platform combining TikTok-style videos with instant shopping. Creators earn 10x more than on Instagram.',
      results: [
        'Average creator income: €4,200/month',
        'User session time: 84 minutes daily',
        'Commerce conversion: 12.4%',
        'Platform valuation: €450M'
      ]
    },
    {
      name: 'FitnessFlix',
      type: 'Fitness Video Platform',
      stats: {
        users: '890K subscribers',
        revenue: '€31M annual revenue',
        growth: '520% year-over-year'
      },
      story: 'Replaced YouTube with their own fitness streaming platform. Trainers keep 100% of subscription revenue instead of 55% from YouTube.',
      results: [
        'Average trainer income: €18,500/month',
        'Subscriber retention: 89%',
        'Content library: 45,000 videos',
        'Platform valuation: €280M'
      ]
    },
    {
      name: 'CryptoSocial',
      type: 'Web3 Community Platform',
      stats: {
        users: '450K verified users',
        revenue: '€22M annual revenue',
        growth: '720% year-over-year'
      },
      story: 'Created alternative to Crypto Twitter with built-in wallets, trading, and verified accounts only. Zero bots, zero scams.',
      results: [
        'Trading volume: €890M annually',
        'Engagement rate: 34%',
        'Bot accounts: 0%',
        'Platform valuation: €195M'
      ]
    }
  ];

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav} style={{background: 'white', borderBottom: '1px solid #e5e5e7'}}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand} style={{color: '#0a0a0a', fontWeight: '700'}}>
            Social Platform OS
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo" style={{color: '#6b6b6b'}}>Overview</Link>
            <Link href="/demo/commerce" style={{color: '#6b6b6b'}}>Commerce</Link>
            <Link href="/demo/social" style={{color: '#0a0a0a', fontWeight: 700}}>Social</Link>
            <Link href="/demo/infrastructure" style={{color: '#6b6b6b'}}>Infrastructure</Link>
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
              Build Your Platform →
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
          top: '-20%',
          left: '-10%',
          width: '500px',
          height: '500px',
          background: 'radial-gradient(circle, rgba(255,255,255,0.03) 0%, transparent 70%)',
          borderRadius: '50%'
        }} />
        <div style={{
          position: 'absolute',
          bottom: '-30%',
          right: '-5%',
          width: '600px',
          height: '600px',
          background: 'radial-gradient(circle, rgba(255,255,255,0.02) 0%, transparent 70%)',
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
              OWN THE ALGORITHM • KEEP THE REVENUE • CONTROL THE PLATFORM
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
              Build Your Industry's<br/>
              TikTok, Instagram, or YouTube
            </span>
          </h1>
          
          <p className={styles.heroSubtitle} style={{
            color: '#b0b0b0',
            fontSize: '1.5rem',
            maxWidth: '900px',
            margin: '0 auto 3rem',
            lineHeight: '1.6'
          }}>
            Stop fighting algorithms that work against you. Build your own social platform 
            where you control discovery, own the data, and keep 100% of the revenue.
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
              Create Your Social Empire →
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
              See Platform Comparison
            </button>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(4, 1fr)',
            gap: '2rem',
            maxWidth: '1000px',
            margin: '0 auto'
          }}>
            {successMetrics.map((metric, idx) => (
              <div key={idx} style={{textAlign: 'center'}}>
                <div style={{
                  fontSize: '2.5rem',
                  fontWeight: '700',
                  color: 'white',
                  marginBottom: '0.5rem'
                }}>{metric.metric}</div>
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

      {/* Platform Comparison */}
      <section style={{padding: '5rem 0', background: 'white'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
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
            }}>PLATFORM COMPARISON</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>They Control Everything. You Control Nothing.</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Every major platform extracts value while limiting your growth. 
              See exactly what you're giving up.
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
            {Object.keys(socialPlatforms).map(platform => (
              <button
                key={platform}
                onClick={() => setSelectedPlatform(platform)}
                style={{
                  padding: '0.75rem 1.5rem',
                  background: selectedPlatform === platform ? '#0a0a0a' : 'white',
                  color: selectedPlatform === platform ? 'white' : '#0a0a0a',
                  border: selectedPlatform === platform ? 'none' : '2px solid #e5e5e7',
                  borderRadius: '8px',
                  fontWeight: '600',
                  cursor: 'pointer',
                  transition: 'all 0.3s ease'
                }}
              >
                {socialPlatforms[platform].name}
              </button>
            ))}
          </div>

          {/* Platform Analysis */}
          <div style={{
            background: 'linear-gradient(135deg, #fafafa 0%, #f5f5f5 100%)',
            borderRadius: '20px',
            padding: '3rem',
            border: '1px solid #e5e5e7'
          }}>
            <div style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              marginBottom: '3rem',
              paddingBottom: '2rem',
              borderBottom: '2px solid #e5e5e7'
            }}>
              <div>
                <h3 style={{fontSize: '2rem', color: '#0a0a0a', marginBottom: '0.5rem'}}>
                  {socialPlatforms[selectedPlatform].name}
                </h3>
                <div style={{display: 'flex', gap: '2rem'}}>
                  <span style={{color: '#6b6b6b'}}>{socialPlatforms[selectedPlatform].users}</span>
                  <span style={{color: '#6b6b6b'}}>{socialPlatforms[selectedPlatform].valuation}</span>
                </div>
              </div>
              <div style={{
                padding: '0.5rem 1rem',
                background: '#0a0a0a',
                color: 'white',
                borderRadius: '20px',
                fontSize: '0.875rem',
                fontWeight: '600'
              }}>
                PLATFORM PRISON
              </div>
            </div>

            <div style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              gap: '3rem'
            }}>
              {/* Problems */}
              <div>
                <h4 style={{
                  fontSize: '1.25rem',
                  marginBottom: '1.5rem',
                  color: '#0a0a0a',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '0.5rem'
                }}>
                  <span style={{
                    width: '8px',
                    height: '8px',
                    background: '#0a0a0a',
                    borderRadius: '50%'
                  }} />
                  What They Control
                </h4>
                {socialPlatforms[selectedPlatform].problems.map((problem, idx) => (
                  <div key={idx} style={{
                    padding: '1rem',
                    background: 'white',
                    borderRadius: '8px',
                    marginBottom: '1rem',
                    borderLeft: '3px solid #0a0a0a'
                  }}>
                    <div style={{fontWeight: '600', color: '#0a0a0a', marginBottom: '0.25rem'}}>
                      {problem.issue}
                    </div>
                    <div style={{fontSize: '0.875rem', color: '#6b6b6b'}}>
                      {problem.detail}
                    </div>
                  </div>
                ))}
              </div>

              {/* Your Platform */}
              <div>
                <h4 style={{
                  fontSize: '1.25rem',
                  marginBottom: '1.5rem',
                  color: '#0a0a0a',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '0.5rem'
                }}>
                  <span style={{
                    width: '8px',
                    height: '8px',
                    background: '#0a0a0a',
                    borderRadius: '50%'
                  }} />
                  What You Control
                </h4>
                <div style={{
                  padding: '2rem',
                  background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
                  borderRadius: '12px',
                  color: 'white'
                }}>
                  {Object.entries(socialPlatforms[selectedPlatform].yourPlatform).map(([key, value], idx) => (
                    <div key={key} style={{
                      marginBottom: idx < Object.keys(socialPlatforms[selectedPlatform].yourPlatform).length - 1 ? '1.5rem' : 0,
                      paddingBottom: idx < Object.keys(socialPlatforms[selectedPlatform].yourPlatform).length - 1 ? '1.5rem' : 0,
                      borderBottom: idx < Object.keys(socialPlatforms[selectedPlatform].yourPlatform).length - 1 ? '1px solid rgba(255,255,255,0.1)' : 'none'
                    }}>
                      <div style={{
                        fontSize: '0.75rem',
                        color: '#8a8a8a',
                        textTransform: 'uppercase',
                        marginBottom: '0.5rem'
                      }}>{key}</div>
                      <div style={{fontSize: '1rem', lineHeight: '1.6'}}>
                        {value}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Platform Features */}
      <section style={{padding: '5rem 0', background: '#fafafa'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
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
            }}>PLATFORM CAPABILITIES</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>Everything They Have. Plus Everything They Don't.</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Build a platform with all the features users expect, plus the monetization 
              and control that benefits you.
            </p>
          </div>

          {/* Feature Tabs */}
          <div style={{
            display: 'flex',
            gap: '0.5rem',
            marginBottom: '3rem',
            overflowX: 'auto',
            justifyContent: 'center'
          }}>
            {Object.keys(platformFeatures).map(feature => (
              <button
                key={feature}
                onClick={() => setActiveFeature(feature)}
                style={{
                  padding: '0.75rem 1.5rem',
                  background: activeFeature === feature ? '#0a0a0a' : 'white',
                  color: activeFeature === feature ? 'white' : '#0a0a0a',
                  border: 'none',
                  borderRadius: '8px',
                  fontWeight: '600',
                  cursor: 'pointer',
                  transition: 'all 0.3s ease',
                  whiteSpace: 'nowrap'
                }}
              >
                {platformFeatures[feature].title}
              </button>
            ))}
          </div>

          {/* Active Feature Display */}
          <div style={{
            background: 'white',
            borderRadius: '20px',
            padding: '3rem',
            border: '1px solid #e5e5e7'
          }}>
            <div style={{
              display: 'grid',
              gridTemplateColumns: '1fr 2fr',
              gap: '3rem',
              alignItems: 'center'
            }}>
              <div>
                <h3 style={{
                  fontSize: '2rem',
                  marginBottom: '1rem',
                  color: '#0a0a0a'
                }}>{platformFeatures[activeFeature].title}</h3>
                <p style={{
                  fontSize: '1.125rem',
                  color: '#6b6b6b',
                  marginBottom: '2rem',
                  lineHeight: '1.6'
                }}>
                  {platformFeatures[activeFeature].description}
                </p>
                <div style={{
                  padding: '1rem',
                  background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
                  borderRadius: '12px',
                  color: 'white'
                }}>
                  <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>
                    IMPACT
                  </div>
                  <div style={{fontSize: '1.5rem', fontWeight: '700'}}>
                    {platformFeatures[activeFeature].impact}
                  </div>
                </div>
              </div>
              
              <div>
                {platformFeatures[activeFeature].features.map((feature, idx) => (
                  <div key={idx} style={{
                    padding: '1rem',
                    background: '#fafafa',
                    borderRadius: '8px',
                    marginBottom: '1rem',
                    display: 'flex',
                    alignItems: 'center',
                    gap: '1rem',
                    transition: 'all 0.3s ease'
                  }}
                  onMouseEnter={(e) => {
                    e.currentTarget.style.background = '#f0f0f0';
                    e.currentTarget.style.transform = 'translateX(8px)';
                  }}
                  onMouseLeave={(e) => {
                    e.currentTarget.style.background = '#fafafa';
                    e.currentTarget.style.transform = 'translateX(0)';
                  }}>
                    <span style={{
                      width: '32px',
                      height: '32px',
                      background: '#0a0a0a',
                      borderRadius: '50%',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      color: 'white',
                      fontSize: '1rem',
                      flexShrink: 0
                    }}>✓</span>
                    <span style={{color: '#4a4a4a'}}>{feature}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Success Stories */}
      <section style={{padding: '5rem 0', background: 'linear-gradient(180deg, #0a0a0a 0%, #1a1a1a 100%)'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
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
            }}>SUCCESS STORIES</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              background: 'linear-gradient(135deg, #ffffff 0%, #e0e0e0 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              marginBottom: '1rem'
            }}>They Built Their Own Social Empires</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#b0b0b0',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Real platforms generating real revenue with complete control
            </p>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
            gap: '2rem'
          }}>
            {caseStudies.map((study, idx) => (
              <div key={idx} style={{
                background: 'rgba(255, 255, 255, 0.03)',
                borderRadius: '20px',
                padding: '2rem',
                border: '1px solid rgba(255, 255, 255, 0.1)',
                backdropFilter: 'blur(10px)',
                transition: 'all 0.3s ease'
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.background = 'rgba(255, 255, 255, 0.05)';
                e.currentTarget.style.transform = 'translateY(-4px)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.background = 'rgba(255, 255, 255, 0.03)';
                e.currentTarget.style.transform = 'translateY(0)';
              }}>
                <div style={{marginBottom: '1.5rem'}}>
                  <h3 style={{
                    fontSize: '1.5rem',
                    color: 'white',
                    marginBottom: '0.5rem'
                  }}>{study.name}</h3>
                  <p style={{color: '#8a8a8a', fontSize: '0.875rem'}}>{study.type}</p>
                </div>

                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(3, 1fr)',
                  gap: '1rem',
                  marginBottom: '1.5rem',
                  padding: '1rem',
                  background: 'rgba(255, 255, 255, 0.05)',
                  borderRadius: '12px'
                }}>
                  {Object.entries(study.stats).map(([key, value]) => (
                    <div key={key} style={{textAlign: 'center'}}>
                      <div style={{
                        fontSize: '1.125rem',
                        fontWeight: '700',
                        color: 'white'
                      }}>{value.split(' ')[0]}</div>
                      <div style={{
                        fontSize: '0.75rem',
                        color: '#8a8a8a'
                      }}>{value.split(' ').slice(1).join(' ')}</div>
                    </div>
                  ))}
                </div>

                <p style={{
                  color: '#b0b0b0',
                  marginBottom: '1.5rem',
                  lineHeight: '1.6'
                }}>{study.story}</p>

                <div style={{space: '0.5rem'}}>
                  {study.results.map((result, i) => (
                    <div key={i} style={{
                      padding: '0.5rem',
                      borderLeft: '2px solid #4a4a4a',
                      marginBottom: '0.5rem'
                    }}>
                      <span style={{color: '#e0e0e0', fontSize: '0.875rem'}}>{result}</span>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Viral Growth Mechanics */}
      <section style={{padding: '5rem 0', background: 'white'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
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
            }}>GROWTH ENGINEERING</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>The Science of Viral Growth</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Engineer viral mechanics directly into your platform's DNA
            </p>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: '1fr 1fr',
            gap: '3rem',
            alignItems: 'center'
          }}>
            <div>
              <h3 style={{fontSize: '2rem', marginBottom: '2rem', color: '#0a0a0a'}}>
                Growth Flywheel Effect
              </h3>
              <div style={{space: '1.5rem'}}>
                {[
                  { phase: 'Week 1-2', title: 'Seed Content', desc: 'Launch with 1000+ pieces of AI-generated content' },
                  { phase: 'Week 3-4', title: 'Creator Magnet', desc: 'Top creators join for guaranteed reach' },
                  { phase: 'Month 2', title: 'Audience Migration', desc: 'Creators bring their audiences' },
                  { phase: 'Month 3', title: 'Network Effects', desc: 'Users become creators, content explodes' },
                  { phase: 'Month 6', title: 'Market Leader', desc: 'Become the default platform for your niche' }
                ].map((phase, idx) => (
                  <div key={idx} style={{
                    display: 'flex',
                    gap: '1.5rem',
                    marginBottom: '2rem',
                    alignItems: 'start'
                  }}>
                    <div style={{
                      width: '80px',
                      flexShrink: 0,
                      padding: '0.25rem 0.75rem',
                      background: '#0a0a0a',
                      color: 'white',
                      borderRadius: '20px',
                      fontSize: '0.75rem',
                      fontWeight: '600',
                      textAlign: 'center'
                    }}>{phase.phase}</div>
                    <div>
                      <div style={{fontWeight: '600', marginBottom: '0.25rem', color: '#0a0a0a'}}>
                        {phase.title}
                      </div>
                      <div style={{fontSize: '0.875rem', color: '#6b6b6b'}}>
                        {phase.desc}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <div style={{
              padding: '2rem',
              background: 'linear-gradient(135deg, #fafafa 0%, #f0f0f0 100%)',
              borderRadius: '20px',
              border: '1px solid #e5e5e7'
            }}>
              <h4 style={{marginBottom: '1.5rem', color: '#0a0a0a'}}>Viral Coefficient Metrics</h4>
              <div style={{space: '1rem'}}>
                {[
                  { metric: 'Invitation Rate', value: '3.2x', desc: 'Users invite 3.2 others on average' },
                  { metric: 'Acceptance Rate', value: '67%', desc: 'Of invites that convert' },
                  { metric: 'Time to Invite', value: '4 days', desc: 'Average time to first invite' },
                  { metric: 'Viral Coefficient', value: '2.14', desc: 'Each user brings 2.14 more' },
                  { metric: 'Growth Rate', value: '340%', desc: 'Monthly compound growth' }
                ].map((item, idx) => (
                  <div key={idx} style={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    padding: '1rem',
                    background: 'white',
                    borderRadius: '8px',
                    marginBottom: '1rem'
                  }}>
                    <div>
                      <div style={{fontWeight: '600', color: '#0a0a0a'}}>{item.metric}</div>
                      <div style={{fontSize: '0.75rem', color: '#8a8a8a'}}>{item.desc}</div>
                    </div>
                    <div style={{
                      fontSize: '1.5rem',
                      fontWeight: '700',
                      color: '#0a0a0a'
                    }}>{item.value}</div>
                  </div>
                ))}
              </div>
            </div>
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
          }}>Every Industry Needs Its Own TikTok</h2>
          <p style={{
            fontSize: '1.25rem',
            color: '#6b6b6b',
            marginBottom: '3rem'
          }}>
            The question isn't if, but who will build it first. Will it be you or your competitor?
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
              Build Your Social Platform →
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
              See Platform Demo
            </button>
          </div>
          
          <p style={{
            marginTop: '2rem',
            fontSize: '1rem',
            color: '#8a8a8a'
          }}>
            8-week launch • 100% ownership • Zero platform fees
          </p>
        </div>
      </section>
    </div>
  );
}