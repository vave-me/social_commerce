'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function UseCasesPageContent() {
  const t = useTranslations('UseCasesPage');
  const [activeUseCase, setActiveUseCase] = useState('influencer');

  const useCases = {
    influencer: {
      title: 'Influencer Commerce Ecosystem',
      subtitle: 'Transform influencers into commerce powerhouses with their own branded ecosystems',
      hero: {
        problem: 'Influencers lose 30-50% of revenue to platform fees and have zero control over their audience',
        solution: 'Give every influencer their own TikTok + Instagram + Amazon combined',
        impact: '10x revenue increase, 100% audience ownership, complete brand control'
      },
      statistics: {
        marketSize: '€16.4B',
        growthRate: '32% YoY',
        averageCommission: '20-30%',
        platformFees: '€4.9B lost'
      },
      implementation: {
        title: 'The Influencer Ecosystem Blueprint',
        phases: [
          {
            phase: 'Discovery',
            duration: 'Week 1',
            activities: [
              'Analyze influencer\'s content strategy and audience demographics',
              'Map current revenue streams and platform dependencies',
              'Design custom ecosystem combining posts, products, streams',
              'Create viral mechanics specific to their niche'
            ]
          },
          {
            phase: 'Platform Build',
            duration: 'Weeks 2-4',
            activities: [
              'Configure verticals: Posts for content, Products for merch, Streams for live shows',
              'Customize UI/UX to match influencer brand identity',
              'Set up AI assistants for fan engagement',
              'Implement monetization: tips, subscriptions, commerce'
            ]
          },
          {
            phase: 'Content Migration',
            duration: 'Weeks 5-6',
            activities: [
              'Import existing content from Instagram/TikTok/YouTube',
              'Set up automated cross-posting workflows',
              'Create exclusive content strategy for platform',
              'Design loyalty programs and fan rewards'
            ]
          },
          {
            phase: 'Launch & Scale',
            duration: 'Weeks 7-8',
            activities: [
              'Soft launch to top 1000 fans with exclusive perks',
              'Viral campaign across existing social channels',
              'Activate referral programs and network effects',
              'Scale infrastructure based on growth metrics'
            ]
          }
        ]
      },
      features: {
        title: 'Influencer-Specific Features',
        list: [
          {
            name: 'Fan Clubs & Tiers',
            description: 'Multi-tier membership with exclusive content, early access, and VIP perks',
            impact: 'Average €50/month per premium member'
          },
          {
            name: 'Virtual Gifts & Tips',
            description: 'Fans send virtual gifts during streams and posts with real monetary value',
            impact: '€10K+ monthly from top 100 fans'
          },
          {
            name: 'Branded Merchandise',
            description: 'Integrated merch store with print-on-demand and dropshipping',
            impact: '40% profit margins, zero inventory risk'
          },
          {
            name: 'Live Commerce Shows',
            description: 'QVC-style live selling with instant checkout and limited editions',
            impact: '€50K average per live show'
          },
          {
            name: 'NFT & Digital Collectibles',
            description: 'Exclusive digital assets, moments, and experiences',
            impact: 'New revenue stream worth €100K+ annually'
          },
          {
            name: 'Collaboration Tools',
            description: 'Co-create with other influencers, brands, and fans',
            impact: 'Expand reach by 300% through network effects'
          }
        ]
      },
      caseStudy: {
        name: 'BeautyVerse by @MakeupMagic',
        background: 'Fashion influencer with 2.3M followers across platforms',
        challenge: 'Losing €30K/month to platform fees, algorithm changes killed reach',
        solution: 'Launched BeautyVerse - her own beauty ecosystem',
        implementation: [
          'Combined Posts (tutorials), Products (cosmetics), Streams (masterclasses)',
          'Migrated top 10% of audience (230K users) in first month',
          'Exclusive content and products only available on BeautyVerse',
          'AI beauty assistant helps fans find perfect products'
        ],
        results: {
          revenue: '€380K/month (up from €50K)',
          margins: '85% (up from 40%)',
          engagement: '5 hours daily average (up from 12 minutes)',
          valuation: '€15M platform value after 12 months'
        },
        quote: 'I went from begging Instagram for reach to owning my entire business. My fans love having everything in one place, and I love keeping 100% of the revenue.'
      },
      roi: {
        investment: '€100K platform + €25K marketing',
        yearOneRevenue: '€4.5M',
        yearTwoProjection: '€12M',
        exitValuation: '€50M+ (10x revenue multiple)'
      }
    },
    community: {
      title: 'Community Marketplace Ecosystem',
      subtitle: 'Transform communities into thriving marketplaces with social commerce at the core',
      hero: {
        problem: 'Communities scattered across Discord, Facebook, and marketplaces with zero monetization',
        solution: 'Unified community platform with integrated marketplace and social features',
        impact: 'Turn passive communities into €1M+ revenue-generating ecosystems'
      },
      statistics: {
        marketSize: '€450B',
        communities: '10M+ active',
        averageSize: '50K members',
        monetization: '<1% monetized'
      },
      implementation: {
        title: 'Community Marketplace Playbook',
        phases: [
          {
            phase: 'Community Analysis',
            duration: 'Week 1',
            activities: [
              'Map community structure, leaders, and engagement patterns',
              'Identify monetization opportunities and pain points',
              'Design marketplace categories based on community needs',
              'Plan social features to enhance community bonds'
            ]
          },
          {
            phase: 'Platform Configuration',
            duration: 'Weeks 2-4',
            activities: [
              'Set up Posts for discussions, Products for marketplace, Services for skills',
              'Create community governance and moderation systems',
              'Design reputation and trust systems',
              'Implement community currency and rewards'
            ]
          },
          {
            phase: 'Community Onboarding',
            duration: 'Weeks 5-6',
            activities: [
              'Migrate community from Discord/Facebook/Slack',
              'Onboard power users as moderators and sellers',
              'Create community guidelines and commerce policies',
              'Launch founding member benefits program'
            ]
          },
          {
            phase: 'Marketplace Activation',
            duration: 'Weeks 7-8',
            activities: [
              'Seed marketplace with initial products/services',
              'Launch peer-to-peer trading and services',
              'Activate community challenges and competitions',
              'Scale based on transaction volume'
            ]
          }
        ]
      },
      features: {
        title: 'Community Commerce Features',
        list: [
          {
            name: 'Peer-to-Peer Marketplace',
            description: 'Members buy, sell, and trade within trusted community',
            impact: '€10K+ monthly transaction volume per 1000 members'
          },
          {
            name: 'Skill Sharing Economy',
            description: 'Members offer services, lessons, and expertise',
            impact: 'Average €500/month per service provider'
          },
          {
            name: 'Group Buying Power',
            description: 'Bulk purchases and exclusive community deals',
            impact: '30% savings for members, 10% platform commission'
          },
          {
            name: 'Community Events & Tickets',
            description: 'Virtual and physical events with integrated ticketing',
            impact: '€5K per event average revenue'
          },
          {
            name: 'Reputation System',
            description: 'Trust scores, verified members, and achievement badges',
            impact: '85% higher transaction completion rate'
          },
          {
            name: 'Community Treasury',
            description: 'Shared funds for community projects and initiatives',
            impact: 'Self-sustaining ecosystem with reinvestment'
          }
        ]
      },
      caseStudy: {
        name: 'CryptoConnect - Web3 Community Marketplace',
        background: '125K member crypto community across Discord and Telegram',
        challenge: 'No monetization, high scam risk, fragmented across platforms',
        solution: 'Unified Web3 ecosystem with verified trading',
        implementation: [
          'Combined Posts (analysis), Services (consulting), Products (courses)',
          'Integrated wallet connections and on-chain verification',
          'Reputation system based on transaction history',
          'Educational content and mentorship programs'
        ],
        results: {
          revenue: '€180K/month platform fees',
          transactions: '€6M monthly volume',
          safety: '99% scam reduction',
          growth: '450K members in 12 months'
        },
        quote: 'We transformed from a chat group into a €2M/year business while actually protecting our members better.'
      },
      roi: {
        investment: '€100K platform + €50K community incentives',
        yearOneRevenue: '€2.2M',
        yearTwoProjection: '€8M',
        communityValue: '€25M+ ecosystem valuation'
      }
    },
    social: {
      title: 'Social Shopping Revolution',
      subtitle: 'Transform traditional e-commerce into viral social shopping experiences',
      hero: {
        problem: 'E-commerce conversion rates stuck at 2-3% with zero viral potential',
        solution: 'Every product becomes shareable content with built-in viral mechanics',
        impact: '10x engagement, 5x conversion rates, exponential organic growth'
      },
      statistics: {
        marketSize: '€5.2T',
        socialCommerce: '€492B',
        growthRate: '28% CAGR',
        conversionLift: '5-10x'
      },
      implementation: {
        title: 'Social Shopping Transformation',
        phases: [
          {
            phase: 'Commerce Analysis',
            duration: 'Week 1',
            activities: [
              'Audit current e-commerce performance and pain points',
              'Identify viral product categories and influencers',
              'Design social shopping user journeys',
              'Plan gamification and reward systems'
            ]
          },
          {
            phase: 'Social Layer Integration',
            duration: 'Weeks 2-4',
            activities: [
              'Transform product pages into social posts',
              'Add comments, likes, shares to every product',
              'Implement user-generated content systems',
              'Create shoppable social feeds'
            ]
          },
          {
            phase: 'Viral Mechanics',
            duration: 'Weeks 5-6',
            activities: [
              'Design referral programs with instant rewards',
              'Create group buying and flash sale mechanics',
              'Implement social proof and FOMO triggers',
              'Launch influencer and affiliate programs'
            ]
          },
          {
            phase: 'Scale & Optimize',
            duration: 'Weeks 7-8',
            activities: [
              'A/B test viral mechanics and optimize',
              'Scale successful campaigns automatically',
              'Activate user-generated content campaigns',
              'Monitor and amplify viral products'
            ]
          }
        ]
      },
      features: {
        title: 'Social Shopping Features',
        list: [
          {
            name: 'Shoppable Posts',
            description: 'Every product is a social post with instant checkout',
            impact: '3.2x higher conversion than traditional listings'
          },
          {
            name: 'Live Shopping Shows',
            description: 'TikTok-style live commerce with real-time purchasing',
            impact: '€50K average revenue per show'
          },
          {
            name: 'Social Proof Engine',
            description: 'Real-time display of purchases, views, and social signals',
            impact: '65% increase in purchase confidence'
          },
          {
            name: 'Group Buying Mechanics',
            description: 'Friends team up for better prices and exclusive deals',
            impact: '8x viral coefficient through sharing'
          },
          {
            name: 'User-Generated Content',
            description: 'Customers create content, reviews, and unboxing videos',
            impact: '10x more content at zero cost'
          },
          {
            name: 'Gamified Shopping',
            description: 'Points, levels, challenges, and exclusive unlocks',
            impact: '85% return rate within 30 days'
          }
        ]
      },
      caseStudy: {
        name: 'FashionFlow - From Store to Social Platform',
        background: 'Traditional fashion retailer with €10M annual revenue',
        challenge: '2% conversion rate, high CAC, zero organic growth',
        solution: 'Transformed into social shopping ecosystem',
        implementation: [
          'Every product became an Instagram-style post',
          'Added live fashion shows 3x per week',
          'Customers became micro-influencers with rewards',
          'AI stylist helps create complete outfits'
        ],
        results: {
          revenue: '€125M annual (12.5x increase)',
          conversion: '11% (up from 2%)',
          cac: '€5 (down from €50)',
          ltv: '€500 (up from €100)'
        },
        quote: 'We stopped thinking like a store and started thinking like TikTok. Now our customers are our best marketers.'
      },
      roi: {
        investment: '€100K platform + €100K initial inventory',
        yearOneRevenue: '€25M',
        yearTwoProjection: '€125M',
        businessValuation: '€500M+ (4x revenue multiple)'
      }
    }
  };

  const comparisonData = {
    traditional: {
      influencer: {
        revenue: '€50K/month',
        fees: '30% platform fees',
        reach: '1-5% organic',
        control: 'Zero',
        data: 'No access',
        risk: 'Platform dependency'
      },
      community: {
        revenue: '€0',
        engagement: 'Scattered',
        monetization: 'None',
        growth: 'Linear',
        value: 'Unmeasurable',
        platform: 'Multiple'
      },
      shopping: {
        conversion: '2-3%',
        acquisition: '€50 CAC',
        retention: '20%',
        viral: 'None',
        content: 'Static',
        growth: 'Paid only'
      }
    },
    ecosystem: {
      influencer: {
        revenue: '€500K/month',
        fees: '0% platform fees',
        reach: '100% guaranteed',
        control: 'Complete',
        data: 'Full ownership',
        risk: 'None'
      },
      community: {
        revenue: '€100K+/month',
        engagement: 'Unified',
        monetization: 'Multiple streams',
        growth: 'Exponential',
        value: '€10M+',
        platform: 'Single ecosystem'
      },
      shopping: {
        conversion: '10-15%',
        acquisition: '€5 CAC',
        retention: '85%',
        viral: '8x coefficient',
        content: 'User-generated',
        growth: 'Organic viral'
      }
    }
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Use Cases
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/features">Features</Link>
            <Link href="/demo/use-cases" style={{color: '#000', fontWeight: 700}}>Use Cases</Link>
            <Link href="/demo/resources">Resources</Link>
            <Link href="/demo/commerce">Commerce</Link>
            <Link href="/demo/social">Social</Link>
            <button className={styles.navCta}>Start Your Ecosystem</button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge}>
            Proven Blueprints • Real Results • Industry Transformation
          </div>
          
          <h1 className={styles.heroTitle}>
            <span className={styles.heroGradient}>
              Ecosystem Blueprints for Every Industry
            </span>
          </h1>
          
          <p className={styles.heroSubtitle}>
            From influencers building media empires to communities creating thriving marketplaces. 
            These aren't just use cases - they're proven blueprints for digital transformation. 
            Each one has generated millions in revenue and created unstoppable network effects.
          </p>

          <div className={styles.heroCta}>
            <button className={styles.primaryBtn}>
              Get Your Industry Blueprint →
            </button>
            <button className={styles.ghostBtn}>
              Calculate Your ROI
            </button>
          </div>
        </div>
      </section>

      {/* Use Case Selector */}
      <section style={{
        background: '#f5f5f7',
        padding: '3rem 0',
        borderBottom: '1px solid #e5e5e7'
      }}>
        <div style={{
          maxWidth: '1200px',
          margin: '0 auto',
          padding: '0 2rem'
        }}>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
            gap: '2rem'
          }}>
            {Object.entries(useCases).map(([key, useCase]) => (
              <button
                key={key}
                onClick={() => setActiveUseCase(key)}
                style={{
                  padding: '2rem',
                  border: `2px solid ${activeUseCase === key ? '#0a0a0a' : '#e5e5e7'}`,
                  borderRadius: '16px',
                  background: activeUseCase === key ? 'linear-gradient(135deg, #0a0a0a10 0%, #0a0a0a05 100%)' : 'white',
                  cursor: 'pointer',
                  textAlign: 'left',
                  transition: 'all 0.3s'
                }}
              >
                <h3 style={{fontSize: '1.5rem', marginBottom: '0.5rem'}}>
                  {key === 'influencer' && 'Influencer Commerce'}
                  {key === 'community' && 'Community Marketplaces'}
                  {key === 'social' && 'Social Shopping'}
                </h3>
                <p style={{color: '#666', marginBottom: '1rem'}}>
                  {useCase.subtitle}
                </p>
                <div style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  fontSize: '0.875rem'
                }}>
                  <span style={{color: '#0a0a0a', fontWeight: '600'}}>
                    {useCase.statistics.marketSize} market
                  </span>
                  <span style={{color: '#666'}}>
                    {useCase.statistics.growthRate} growth
                  </span>
                </div>
              </button>
            ))}
          </div>
        </div>
      </section>

      {/* Active Use Case Detail */}
      <section style={{padding: '4rem 0'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          {/* Hero Problem/Solution */}
          <div style={{
            display: 'grid',
            gridTemplateColumns: '1fr 1fr',
            gap: '2rem',
            marginBottom: '4rem'
          }}>
            <div style={{
              padding: '2rem',
              background: '#fff4f4',
              borderRadius: '16px',
              border: '2px solid #0a0a0a'
            }}>
              <h3 style={{color: '#0a0a0a', marginBottom: '1rem'}}>The Problem</h3>
              <p style={{fontSize: '1.125rem', lineHeight: 1.6}}>
                {useCases[activeUseCase].hero.problem}
              </p>
            </div>
            <div style={{
              padding: '2rem',
              background: '#f0fff4',
              borderRadius: '16px',
              border: '2px solid #0a0a0a'
            }}>
              <h3 style={{color: '#0a0a0a', marginBottom: '1rem'}}>The Solution</h3>
              <p style={{fontSize: '1.125rem', lineHeight: 1.6}}>
                {useCases[activeUseCase].hero.solution}
              </p>
            </div>
          </div>

          {/* Implementation Timeline */}
          <div style={{marginBottom: '4rem'}}>
            <h2 style={{fontSize: '2rem', marginBottom: '2rem'}}>
              {useCases[activeUseCase].implementation.title}
            </h2>
            <div className={styles.timelineContainer}>
              {useCases[activeUseCase].implementation.phases.map((phase, idx) => (
                <div key={idx} className={styles.timelineItem}>
                  <div className={styles.timelinePhase}>{phase.duration}</div>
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
          </div>

          {/* Key Features */}
          <div style={{marginBottom: '4rem'}}>
            <h2 style={{fontSize: '2rem', marginBottom: '2rem'}}>
              {useCases[activeUseCase].features.title}
            </h2>
            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
              gap: '2rem'
            }}>
              {useCases[activeUseCase].features.list.map((feature, idx) => (
                <div key={idx} style={{
                  padding: '1.5rem',
                  background: 'white',
                  borderRadius: '12px',
                  border: '1px solid #e5e5e7'
                }}>
                  <h4 style={{fontSize: '1.25rem', marginBottom: '0.5rem'}}>
                    {feature.name}
                  </h4>
                  <p style={{color: '#666', marginBottom: '1rem'}}>
                    {feature.description}
                  </p>
                  <div style={{
                    padding: '0.75rem',
                    background: 'linear-gradient(135deg, #0a0a0a10 0%, #0a0a0a05 100%)',
                    borderRadius: '8px',
                    fontSize: '0.875rem',
                    fontWeight: '600',
                    color: '#0a0a0a'
                  }}>
                    Impact: {feature.impact}
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* Case Study */}
          <div style={{
            padding: '3rem',
            background: 'linear-gradient(135deg, #f5f5f7 0%, #ffffff 100%)',
            borderRadius: '20px',
            border: '2px solid #e5e5e7',
            marginBottom: '4rem'
          }}>
            <div style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'start',
              marginBottom: '2rem'
            }}>
              <div>
                <span style={{
                  padding: '0.5rem 1rem',
                  background: '#0a0a0a',
                  color: 'white',
                  borderRadius: '20px',
                  fontSize: '0.875rem',
                  fontWeight: '600'
                }}>
                  REAL CASE STUDY
                </span>
                <h3 style={{fontSize: '2rem', marginTop: '1rem'}}>
                  {useCases[activeUseCase].caseStudy.name}
                </h3>
                <p style={{color: '#666', marginTop: '0.5rem'}}>
                  {useCases[activeUseCase].caseStudy.background}
                </p>
              </div>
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
                  {useCases[activeUseCase].caseStudy.challenge}
                </p>
              </div>
              <div>
                <h4 style={{marginBottom: '1rem'}}>Solution</h4>
                <p style={{
                  padding: '1rem',
                  background: '#f0fff4',
                  borderRadius: '8px',
                  border: '1px solid #0a0a0a30'
                }}>
                  {useCases[activeUseCase].caseStudy.solution}
                </p>
              </div>
            </div>

            <div style={{marginBottom: '2rem'}}>
              <h4 style={{marginBottom: '1rem'}}>Implementation</h4>
              <ul style={{
                listStyle: 'none',
                padding: 0,
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
                gap: '1rem'
              }}>
                {useCases[activeUseCase].caseStudy.implementation.map((step, idx) => (
                  <li key={idx} style={{
                    padding: '1rem',
                    background: 'white',
                    borderRadius: '8px',
                    display: 'flex',
                    alignItems: 'start',
                    gap: '0.75rem'
                  }}>
                    <span style={{
                      width: '24px',
                      height: '24px',
                      background: '#0a0a0a',
                      color: 'white',
                      borderRadius: '50%',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      fontSize: '0.75rem',
                      fontWeight: '700',
                      flexShrink: 0
                    }}>
                      {idx + 1}
                    </span>
                    {step}
                  </li>
                ))}
              </ul>
            </div>

            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))',
              gap: '1.5rem',
              marginBottom: '2rem'
            }}>
              {Object.entries(useCases[activeUseCase].caseStudy.results).map(([key, value]) => (
                <div key={key} style={{
                  textAlign: 'center',
                  padding: '1.5rem',
                  background: 'white',
                  borderRadius: '12px'
                }}>
                  <div style={{
                    fontSize: '1.5rem',
                    fontWeight: '700',
                    color: '#0a0a0a',
                    marginBottom: '0.5rem'
                  }}>
                    {value}
                  </div>
                  <div style={{
                    fontSize: '0.75rem',
                    color: '#666',
                    textTransform: 'capitalize'
                  }}>
                    {key}
                  </div>
                </div>
              ))}
            </div>

            <blockquote style={{
              margin: 0,
              padding: '1.5rem',
              background: 'linear-gradient(135deg, #0a0a0a10 0%, #0a0a0a05 100%)',
              borderLeft: '4px solid #0a0a0a',
              borderRadius: '8px',
              fontStyle: 'italic',
              fontSize: '1.125rem'
            }}>
              "{useCases[activeUseCase].caseStudy.quote}"
            </blockquote>
          </div>

          {/* ROI Calculator */}
          <div style={{
            padding: '3rem',
            background: '#1e1e1e',
            borderRadius: '20px',
            color: 'white',
            textAlign: 'center'
          }}>
            <h2 style={{fontSize: '2rem', marginBottom: '3rem'}}>
              Return on Investment Analysis
            </h2>
            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
              gap: '2rem',
              marginBottom: '3rem'
            }}>
              <div>
                <div style={{fontSize: '0.875rem', opacity: 0.8, marginBottom: '0.5rem'}}>
                  Platform Investment
                </div>
                <div style={{fontSize: '2rem', fontWeight: '700'}}>
                  {useCases[activeUseCase].roi.investment}
                </div>
              </div>
              <div>
                <div style={{fontSize: '0.875rem', opacity: 0.8, marginBottom: '0.5rem'}}>
                  Year 1 Revenue
                </div>
                <div style={{fontSize: '2rem', fontWeight: '700', color: '#0a0a0a'}}>
                  {useCases[activeUseCase].roi.yearOneRevenue}
                </div>
              </div>
              <div>
                <div style={{fontSize: '0.875rem', opacity: 0.8, marginBottom: '0.5rem'}}>
                  Year 2 Projection
                </div>
                <div style={{fontSize: '2rem', fontWeight: '700', color: '#0a0a0a'}}>
                  {useCases[activeUseCase].roi.yearTwoProjection}
                </div>
              </div>
              <div>
                <div style={{fontSize: '0.875rem', opacity: 0.8, marginBottom: '0.5rem'}}>
                  Exit Valuation
                </div>
                <div style={{fontSize: '2rem', fontWeight: '700', color: '#FFD700'}}>
                  {useCases[activeUseCase].roi.exitValuation || useCases[activeUseCase].roi.businessValuation || useCases[activeUseCase].roi.communityValue}
                </div>
              </div>
            </div>
            <button style={{
              padding: '1rem 3rem',
              background: '#0a0a0a',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              fontSize: '1.125rem',
              fontWeight: '600',
              cursor: 'pointer'
            }}>
              Calculate Your ROI →
            </button>
          </div>
        </div>
      </section>

      {/* Comparison Table */}
      <section className={styles.comparison}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>The Transformation</span>
          <h2>Traditional vs Ecosystem Approach</h2>
          <p>See the dramatic difference in every metric that matters</p>
        </div>

        <div className={styles.comparisonTable}>
          <table>
            <thead>
              <tr>
                <th>Metric</th>
                <th>Traditional Approach</th>
                <th className={styles.highlight}>Ecosystem Platform</th>
                <th>Improvement</th>
              </tr>
            </thead>
            <tbody>
              {Object.entries(comparisonData.traditional[activeUseCase]).map((metric, idx) => (
                <tr key={idx}>
                  <td style={{textTransform: 'capitalize'}}>{metric[0]}</td>
                  <td>{metric[1]}</td>
                  <td className={styles.highlight}>
                    {comparisonData.ecosystem[activeUseCase][metric[0]]}
                  </td>
                  <td style={{color: '#0a0a0a', fontWeight: '700'}}>
                    {activeUseCase === 'influencer' && idx === 0 && '10x'}
                    {activeUseCase === 'influencer' && idx === 1 && '100% savings'}
                    {activeUseCase === 'influencer' && idx === 2 && '20x better'}
                    {activeUseCase === 'community' && idx === 0 && '∞'}
                    {activeUseCase === 'community' && idx === 3 && 'Exponential'}
                    {activeUseCase === 'social' && idx === 0 && '5x'}
                    {activeUseCase === 'social' && idx === 1 && '90% reduction'}
                    {activeUseCase === 'social' && idx === 3 && 'Viral'}
                    {!(
                      (activeUseCase === 'influencer' && [0,1,2].includes(idx)) ||
                      (activeUseCase === 'community' && [0,3].includes(idx)) ||
                      (activeUseCase === 'social' && [0,1,3].includes(idx))
                    ) && 'Transformative'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      {/* CTA Section */}
      <section className={styles.ctaSection}>
        <h2>Ready to Build Your Ecosystem?</h2>
        <p>Get a custom blueprint for your industry with ROI projections</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary}>
            Get Your Custom Blueprint →
          </button>
          <button className={styles.ctaSecondary}>
            Schedule Strategy Session
          </button>
        </div>
        <p style={{marginTop: '2rem', fontSize: '0.875rem', color: '#666'}}>
          8-week implementation • Success guarantee • Full support included
        </p>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          <div className={styles.footerBrand}>
            <h3>Ecosystem Use Cases</h3>
            <p>Proven blueprints for digital transformation across every industry</p>
          </div>
          <div className={styles.footerLinks}>
            <div>
              <h4>Use Cases</h4>
              <a href="#influencer">Influencer Commerce</a>
              <a href="#community">Community Marketplaces</a>
              <a href="#social">Social Shopping</a>
              <a href="#">B2B Ecosystems</a>
            </div>
            <div>
              <h4>Industries</h4>
              <a href="#">Fashion & Beauty</a>
              <a href="#">Food & Beverage</a>
              <a href="#">Automotive</a>
              <a href="#">Real Estate</a>
            </div>
            <div>
              <h4>Resources</h4>
              <a href="/demo/resources">Integration Guides</a>
              <a href="/demo/resources">Best Practices</a>
              <a href="/demo/resources">Case Studies</a>
              <a href="#">ROI Calculator</a>
            </div>
            <div>
              <h4>Get Started</h4>
              <a href="#">Industry Analysis</a>
              <a href="#">Custom Blueprint</a>
              <a href="#">Implementation Plan</a>
              <a href="#">Book Consultation</a>
            </div>
          </div>
        </div>
        <div className={styles.footerBottom}>
          <p>© 2024 Ecosystem Platform. Transform your industry. Own your future.</p>
        </div>
      </footer>
    </div>
  );
}