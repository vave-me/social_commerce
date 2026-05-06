'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function CommercePageContent() {
  const t = useTranslations('DemoPage');
  const [activeTab, setActiveTab] = useState('control');
  const [selectedPlatform, setSelectedPlatform] = useState('amazon');

  const platformComparison = {
    amazon: {
      name: 'Amazon Marketplace',
      fees: '8-15% + FBA fees',
      control: 'Algorithm controls visibility',
      data: 'Zero customer data access',
      risk: 'Can copy your products',
      annual: '€1,500,000+',
      problems: [
        'Copies successful products as "Amazon Basics"',
        'Controls Buy Box algorithm - you compete with yourself',
        'Holds payments for 14-21 days',
        'Customer belongs to Amazon, not you',
        'Forces price matching with competitors',
        'Can suspend account without warning'
      ]
    },
    shopify: {
      name: 'Shopify Plus',
      fees: '2.9% + €0.30 + €2,000/mo',
      control: 'Limited customization',
      data: 'Basic customer data only',
      risk: 'Platform dependency',
      annual: '€340,000+',
      problems: [
        'Transaction fees on every sale',
        'Monthly platform fees regardless of sales',
        'App ecosystem costs add up quickly',
        'Limited control over checkout experience',
        'Must use Shopify Payments or pay extra fees',
        'Data portability limitations'
      ]
    },
    instagram: {
      name: 'Instagram Shopping',
      fees: '5% or €0.40 minimum',
      control: 'Algorithm decides reach',
      data: 'No email or phone access',
      risk: 'Account can be banned',
      annual: '€1,100,000+',
      problems: [
        'Algorithm changes destroy organic reach overnight',
        'Must pay for ads to reach your own followers',
        'No customer contact information',
        'Content restrictions and censorship',
        'Platform owns the relationship',
        'Zero control over user experience'
      ]
    },
    tiktok: {
      name: 'TikTok Shop',
      fees: '2-5% + creator fees',
      control: 'Forced payment system',
      data: 'No customer database',
      risk: 'Platform ban risk',
      annual: '€800,000+',
      problems: [
        'Must use TikTok payment system',
        'Creator commission fees (10-20%)',
        'Viral today, invisible tomorrow',
        'No customer data ownership',
        'Geographic restrictions',
        'Regulatory uncertainty'
      ]
    }
  };

  const ecosystemAdvantages = [
    {
      category: 'Financial Control',
      traditional: 'Lose 15-30% to platform fees',
      ecosystem: 'Keep 100% of your revenue',
      impact: '+€1.4M annual savings on €10M GMV'
    },
    {
      category: 'Customer Data',
      traditional: 'Platforms own customer relationships',
      ecosystem: 'Direct access to all customer data',
      impact: '3.2x higher customer lifetime value'
    },
    {
      category: 'Algorithm Control',
      traditional: 'Slave to platform algorithms',
      ecosystem: 'You control visibility and ranking',
      impact: '5x more predictable growth'
    },
    {
      category: 'Innovation Speed',
      traditional: 'Wait for platform features',
      ecosystem: 'Deploy features instantly',
      impact: '10x faster time to market'
    },
    {
      category: 'Business Risk',
      traditional: 'Account suspension = business death',
      ecosystem: 'Complete platform ownership',
      impact: '100% business continuity'
    }
  ];

  const commerceModels = [
    {
      model: 'Multi-Vendor Marketplace',
      description: 'Create the next Amazon or Alibaba',
      features: ['Unlimited vendors', 'Commission engine', 'Automated onboarding', 'Quality control'],
      metrics: { gmv: '€2B+', vendors: '100K+', growth: '300%/year' }
    },
    {
      model: 'D2C Brand Platform',
      description: 'Direct-to-consumer with social features',
      features: ['Brand storytelling', 'Community building', 'Subscription commerce', 'Loyalty programs'],
      metrics: { ltv: '3.2x higher', retention: '85%', margins: '+45%' }
    },
    {
      model: 'B2B Wholesale Hub',
      description: 'Modernize B2B commerce',
      features: ['Bulk ordering', 'Net terms', 'Approval workflows', 'Custom catalogs'],
      metrics: { efficiency: '70% faster', volume: '€450M', savings: '35%' }
    },
    {
      model: 'Social Commerce Network',
      description: 'Where shopping meets social',
      features: ['Shoppable posts', 'Live selling', 'Influencer stores', 'Viral mechanics'],
      metrics: { engagement: '10x', conversion: '3.2x', viral: '8x reach' }
    },
    {
      model: 'Subscription Economy',
      description: 'Recurring revenue machine',
      features: ['Flexible billing', 'Pause/skip options', 'Predictive AI', 'Retention tools'],
      metrics: { mrr: '€5M+', churn: '<2%', ltv: '€2,400' }
    },
    {
      model: 'Local Commerce Ecosystem',
      description: 'City-wide commerce platform',
      features: ['Local delivery', 'Service booking', 'Community events', 'Local currency'],
      metrics: { merchants: '2,400', gmv: '€89M', savings: '30%' }
    }
  ];

  const successStories = [
    {
      company: 'LuxeFashion',
      industry: 'Fashion & Apparel',
      before: 'Losing 60% margin to Instagram ads and marketplace fees',
      after: 'Built fashion ecosystem with €125M GMV in year one',
      results: {
        'Revenue': '€125M',
        'Margin Recovery': '+45%',
        'Active Users': '3.2M',
        'Daily Engagement': '5 hours'
      },
      quote: 'We went from paying Instagram €2M/year to having influencers pay us to access our audience.'
    },
    {
      company: 'AutoParts Pro',
      industry: 'Automotive',
      before: 'Amazon taking 15%, eBay taking 12% of every sale',
      after: 'Created the definitive auto parts ecosystem',
      results: {
        'GMV Processed': '€450M',
        'Fee Savings': '€67M',
        'Vendor Network': '12,000',
        'Cost Reduction': '70%'
      },
      quote: 'We became the Amazon of auto parts, but with a community Amazon could never build.'
    },
    {
      company: 'CityBite',
      industry: 'Food Delivery',
      before: 'Uber Eats 30% commission killing restaurant margins',
      after: 'City-wide food platform owned by restaurants',
      results: {
        'Annual GMV': '€89M',
        'Partner Restaurants': '2,400',
        'Commission Savings': '€26M',
        'User Retention': '85%'
      },
      quote: 'Restaurants save 25%, customers save 15%, and we still make more than Uber Eats would.'
    }
  ];

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav} style={{background: 'white', borderBottom: '1px solid #e5e5e7'}}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand} style={{color: '#0a0a0a', fontWeight: '700'}}>
            Ecosystem Commerce
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo" style={{color: '#6b6b6b'}}>Overview</Link>
            <Link href="/demo/commerce" style={{color: '#0a0a0a', fontWeight: 700}}>Commerce</Link>
            <Link href="/demo/social" style={{color: '#6b6b6b'}}>Social</Link>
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
              Start Building →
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
          top: '20%',
          right: '-10%',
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
              PLATFORM INDEPENDENCE • DATA OWNERSHIP • 100% REVENUE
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
              Stop Feeding the Giants.<br/>
              Become the Giant.
            </span>
          </h1>
          
          <p className={styles.heroSubtitle} style={{
            color: '#b0b0b0',
            fontSize: '1.5rem',
            maxWidth: '900px',
            margin: '0 auto 3rem',
            lineHeight: '1.6'
          }}>
            Amazon takes 15%. Instagram controls your reach. TikTok owns your audience.
            With Ecosystem Commerce, you own everything: the platform, the algorithm, 
            the data, and 100% of the value.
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
              Build Your Commerce Empire →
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
              Calculate Your Savings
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
              {value: '€5B+', label: 'GMV Processed'},
              {value: '0%', label: 'Platform Fees'},
              {value: '100%', label: 'Data Ownership'},
              {value: '3.2x', label: 'Higher Conversion'}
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

      {/* Platform Prison Section */}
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
            }}>THE PLATFORM PRISON</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>You're Paying Them to Control You</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Every platform takes your money while limiting your growth. 
              Here's what they don't want you to know.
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
            {Object.keys(platformComparison).map(platform => (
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
                {platformComparison[platform].name}
              </button>
            ))}
          </div>

          {/* Platform Details */}
          <div style={{
            background: 'linear-gradient(135deg, #fafafa 0%, #f5f5f5 100%)',
            borderRadius: '20px',
            padding: '3rem',
            border: '1px solid #e5e5e7'
          }}>
            <div style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              gap: '3rem',
              marginBottom: '3rem'
            }}>
              <div>
                <h3 style={{
                  fontSize: '1.5rem',
                  marginBottom: '2rem',
                  color: '#0a0a0a',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '1rem'
                }}>
                  <span style={{
                    width: '40px',
                    height: '40px',
                    background: '#0a0a0a',
                    borderRadius: '50%',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    color: 'white',
                    fontSize: '1.5rem'
                  }}>✕</span>
                  Their Platform, Their Rules
                </h3>
                <div style={{space: '1.5rem'}}>
                  {platformComparison[selectedPlatform].problems.map((problem, idx) => (
                    <div key={idx} style={{
                      padding: '1rem',
                      background: 'white',
                      borderRadius: '8px',
                      marginBottom: '1rem',
                      border: '1px solid #ffe0e0',
                      display: 'flex',
                      alignItems: 'start',
                      gap: '0.75rem'
                    }}>
                      <span style={{color: '#0a0a0a', fontSize: '1.25rem', marginTop: '-2px'}}>⚠</span>
                      <span style={{color: '#4a4a4a', lineHeight: '1.6'}}>{problem}</span>
                    </div>
                  ))}
                </div>
              </div>

              <div>
                <h3 style={{
                  fontSize: '1.5rem',
                  marginBottom: '2rem',
                  color: '#0a0a0a',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '1rem'
                }}>
                  <span style={{
                    width: '40px',
                    height: '40px',
                    background: '#0a0a0a',
                    borderRadius: '50%',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    color: 'white',
                    fontSize: '1.5rem'
                  }}>✓</span>
                  Your Platform, Your Empire
                </h3>
                <div style={{
                  padding: '2rem',
                  background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
                  borderRadius: '12px',
                  color: 'white'
                }}>
                  <div style={{marginBottom: '1.5rem'}}>
                    <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>Platform Fees</div>
                    <div style={{fontSize: '1.5rem', fontWeight: '700'}}>Save {platformComparison[selectedPlatform].annual} per year</div>
                  </div>
                  <div style={{marginBottom: '1.5rem'}}>
                    <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>Data Control</div>
                    <div style={{fontSize: '1.125rem', fontWeight: '600'}}>Own 100% of customer data</div>
                  </div>
                  <div style={{marginBottom: '1.5rem'}}>
                    <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>Algorithm Control</div>
                    <div style={{fontSize: '1.125rem', fontWeight: '600'}}>You decide visibility and ranking</div>
                  </div>
                  <div>
                    <div style={{fontSize: '0.875rem', color: '#8a8a8a', marginBottom: '0.5rem'}}>Business Risk</div>
                    <div style={{fontSize: '1.125rem', fontWeight: '600'}}>Zero platform dependency</div>
                  </div>
                </div>
              </div>
            </div>

            <div style={{
              padding: '1.5rem',
              background: '#0a0a0a',
              borderRadius: '12px',
              textAlign: 'center',
              color: 'white'
            }}>
              <p style={{fontSize: '1.25rem', fontWeight: '600'}}>
                The Bottom Line: Using {platformComparison[selectedPlatform].name} costs you {platformComparison[selectedPlatform].annual} annually on €10M GMV
              </p>
              <p style={{fontSize: '1rem', marginTop: '0.5rem', color: '#b0b0b0'}}>
                With Ecosystem Commerce: €100,000 flat fee. You save €1.4M+ every year.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Commerce Models Section */}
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
            }}>COMMERCE MODELS</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>Every Business Model. One Platform.</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Support any commerce model without switching platforms or paying multiple fees
            </p>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
            gap: '2rem'
          }}>
            {commerceModels.map((model, idx) => (
              <div key={idx} style={{
                background: 'white',
                borderRadius: '16px',
                padding: '2rem',
                border: '1px solid #e5e5e7',
                transition: 'all 0.3s ease',
                cursor: 'default'
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.transform = 'translateY(-4px)';
                e.currentTarget.style.boxShadow = '0 12px 24px rgba(0,0,0,0.1)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.transform = 'translateY(0)';
                e.currentTarget.style.boxShadow = 'none';
              }}>
                <h3 style={{
                  fontSize: '1.5rem',
                  marginBottom: '0.5rem',
                  color: '#0a0a0a'
                }}>{model.model}</h3>
                <p style={{
                  color: '#6b6b6b',
                  marginBottom: '1.5rem'
                }}>{model.description}</p>
                
                <div style={{marginBottom: '1.5rem'}}>
                  {model.features.map((feature, i) => (
                    <div key={i} style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: '0.5rem',
                      marginBottom: '0.5rem'
                    }}>
                      <span style={{
                        width: '20px',
                        height: '20px',
                        background: '#f0f0f0',
                        borderRadius: '50%',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        fontSize: '0.75rem'
                      }}>✓</span>
                      <span style={{fontSize: '0.875rem', color: '#4a4a4a'}}>{feature}</span>
                    </div>
                  ))}
                </div>

                <div style={{
                  padding: '1rem',
                  background: '#fafafa',
                  borderRadius: '8px',
                  display: 'grid',
                  gridTemplateColumns: 'repeat(3, 1fr)',
                  gap: '1rem',
                  textAlign: 'center'
                }}>
                  {Object.entries(model.metrics).map(([key, value]) => (
                    <div key={key}>
                      <div style={{
                        fontSize: '1.125rem',
                        fontWeight: '700',
                        color: '#0a0a0a'
                      }}>{value}</div>
                      <div style={{
                        fontSize: '0.75rem',
                        color: '#8a8a8a',
                        textTransform: 'uppercase'
                      }}>{key}</div>
                    </div>
                  ))}
                </div>
              </div>
            ))}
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
            }}>They Escaped the Platform Prison</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#b0b0b0',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Real businesses that took control of their commerce destiny
            </p>
          </div>

          <div style={{space: '2rem'}}>
            {successStories.map((story, idx) => (
              <div key={idx} style={{
                background: 'rgba(255, 255, 255, 0.03)',
                borderRadius: '20px',
                padding: '3rem',
                marginBottom: '2rem',
                border: '1px solid rgba(255, 255, 255, 0.1)',
                backdropFilter: 'blur(10px)'
              }}>
                <div style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'start',
                  marginBottom: '2rem',
                  flexWrap: 'wrap',
                  gap: '1rem'
                }}>
                  <div>
                    <h3 style={{
                      fontSize: '2rem',
                      color: 'white',
                      marginBottom: '0.5rem'
                    }}>{story.company}</h3>
                    <p style={{color: '#8a8a8a'}}>{story.industry}</p>
                  </div>
                  <span style={{
                    padding: '0.5rem 1rem',
                    background: 'rgba(255, 255, 255, 0.1)',
                    color: 'white',
                    borderRadius: '20px',
                    fontSize: '0.875rem',
                    fontWeight: '600',
                    border: '1px solid rgba(255, 255, 255, 0.2)'
                  }}>
                    CASE STUDY
                  </span>
                </div>

                <div style={{
                  display: 'grid',
                  gridTemplateColumns: '1fr 1fr',
                  gap: '2rem',
                  marginBottom: '2rem'
                }}>
                  <div style={{
                    padding: '1.5rem',
                    background: 'rgba(255, 100, 100, 0.1)',
                    borderRadius: '12px',
                    border: '1px solid rgba(255, 100, 100, 0.2)'
                  }}>
                    <h4 style={{color: '#ff6b6b', marginBottom: '0.5rem'}}>Before</h4>
                    <p style={{color: '#e0e0e0'}}>{story.before}</p>
                  </div>
                  <div style={{
                    padding: '1.5rem',
                    background: 'rgba(100, 255, 100, 0.1)',
                    borderRadius: '12px',
                    border: '1px solid rgba(100, 255, 100, 0.2)'
                  }}>
                    <h4 style={{color: '#6bff6b', marginBottom: '0.5rem'}}>After</h4>
                    <p style={{color: '#e0e0e0'}}>{story.after}</p>
                  </div>
                </div>

                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))',
                  gap: '1rem',
                  marginBottom: '2rem'
                }}>
                  {Object.entries(story.results).map(([key, value]) => (
                    <div key={key} style={{
                      textAlign: 'center',
                      padding: '1.5rem',
                      background: 'rgba(255, 255, 255, 0.05)',
                      borderRadius: '12px',
                      border: '1px solid rgba(255, 255, 255, 0.1)'
                    }}>
                      <div style={{
                        fontSize: '1.75rem',
                        fontWeight: '700',
                        color: 'white',
                        marginBottom: '0.5rem'
                      }}>{value}</div>
                      <div style={{
                        fontSize: '0.8125rem',
                        color: '#8a8a8a',
                        textTransform: 'uppercase'
                      }}>{key}</div>
                    </div>
                  ))}
                </div>

                <blockquote style={{
                  margin: 0,
                  padding: '1.5rem',
                  borderLeft: '3px solid #4a4a4a',
                  color: '#b0b0b0',
                  fontStyle: 'italic',
                  fontSize: '1.125rem'
                }}>
                  "{story.quote}"
                  <footer style={{
                    marginTop: '1rem',
                    fontSize: '0.875rem',
                    color: '#8a8a8a'
                  }}>
                    — {story.company} Founder
                  </footer>
                </blockquote>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Commerce Engine */}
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
            }}>COMMERCE ENGINE</span>
            <h2 style={{
              fontSize: '3rem',
              fontWeight: '700',
              color: '#0a0a0a',
              marginBottom: '1rem'
            }}>12,000 Orders/Minute. Zero Platform Fees.</h2>
            <p style={{
              fontSize: '1.25rem',
              color: '#6b6b6b',
              maxWidth: '800px',
              margin: '0 auto'
            }}>
              Built for Black Friday every day. Handle billions in GMV without paying a cent to anyone.
            </p>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
            gap: '2rem'
          }}>
            {[
              {
                title: 'Multi-Vendor Marketplace',
                desc: 'Unlimited sellers, AI catalog management, automated onboarding',
                metric: '100K+ vendors • €0 fees'
              },
              {
                title: 'Social Commerce Native',
                desc: 'Every product is a post. Comments drive sales. Shares create viral growth.',
                metric: '10x engagement rate'
              },
              {
                title: 'Omnichannel Inventory',
                desc: 'Real-time sync across all channels. Sell everywhere, manage once.',
                metric: '<50ms updates • 99.99% accuracy'
              },
              {
                title: 'AI Price Optimization',
                desc: 'Dynamic pricing based on demand, competition, and inventory levels.',
                metric: '35% margin improvement'
              },
              {
                title: 'One-Click Checkout',
                desc: '30+ payment methods, smart fraud detection, instant confirmation.',
                metric: '45% less abandonment'
              },
              {
                title: 'Global Fulfillment',
                desc: 'Multi-warehouse routing, dropship automation, real-time tracking.',
                metric: 'Same-day capable'
              }
            ].map((feature, idx) => (
              <div key={idx} style={{
                padding: '2rem',
                background: '#fafafa',
                borderRadius: '16px',
                border: '1px solid #e5e5e7',
                transition: 'all 0.3s ease'
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.background = 'white';
                e.currentTarget.style.boxShadow = '0 8px 16px rgba(0,0,0,0.08)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.background = '#fafafa';
                e.currentTarget.style.boxShadow = 'none';
              }}>
                <h3 style={{
                  fontSize: '1.25rem',
                  marginBottom: '1rem',
                  color: '#0a0a0a'
                }}>{feature.title}</h3>
                <p style={{
                  color: '#6b6b6b',
                  marginBottom: '1rem',
                  lineHeight: '1.6'
                }}>{feature.desc}</p>
                <div style={{
                  padding: '0.75rem',
                  background: '#0a0a0a',
                  color: 'white',
                  borderRadius: '8px',
                  fontSize: '0.875rem',
                  fontWeight: '600',
                  textAlign: 'center'
                }}>
                  {feature.metric}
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
          }}>Stop Paying Rent. Start Collecting It.</h2>
          <p style={{
            fontSize: '1.25rem',
            color: '#6b6b6b',
            marginBottom: '3rem'
          }}>
            Every day on their platforms costs you money. Every day on yours makes you money.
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
              Build Your Commerce Empire →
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
              Calculate Your Savings
            </button>
          </div>
          
          <p style={{
            marginTop: '2rem',
            fontSize: '1rem',
            color: '#8a8a8a'
          }}>
            Save €1M+/year • Own 100% of data • Control your destiny
          </p>
        </div>
      </section>
    </div>
  );
}