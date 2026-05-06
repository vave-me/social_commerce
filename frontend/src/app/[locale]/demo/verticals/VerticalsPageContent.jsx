'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function VerticalsPageContent() {
  const t = useTranslations('DemoPage');
  const [selectedVertical, setSelectedVertical] = useState(null);
  const [activeCategory, setActiveCategory] = useState('all');
  const [showDetailModal, setShowDetailModal] = useState(false);

  // The 9 Core Verticals - Enterprise Ready
  const coreVerticals = [
    {
      id: 'products',
      name: 'Products',
      initial: 'P',
      category: 'commerce',
      tagline: 'Enterprise Marketplace',
      shortDesc: 'Multi-vendor marketplace infrastructure',
      description: 'Transform your business into a marketplace powerhouse. Handle millions of SKUs, thousands of vendors, and billions in transactions.',
      metrics: {
        scale: '50M+ SKUs',
        revenue: '€2.5B GMV',
        growth: '380% ROI'
      },
      color: '#0a0a0a',
      highlight: 'Build Your Own Amazon'
    },
    {
      id: 'posts',
      name: 'Social',
      initial: 'S',
      category: 'social',
      tagline: 'Content Commerce',
      shortDesc: 'Shoppable social network',
      description: 'Every piece of content becomes shoppable, every user becomes a creator, every interaction drives revenue.',
      metrics: {
        scale: '50M Users',
        revenue: '€800M GMV',
        growth: '450% ROI'
      },
      color: '#1a1a1a',
      highlight: 'Build Your Own Instagram'
    },
    {
      id: 'streams',
      name: 'Live',
      initial: 'L',
      category: 'media',
      tagline: 'Live Commerce',
      shortDesc: 'Interactive broadcasting platform',
      description: 'Combine entertainment with instant purchasing, virtual gifts with real products, viewers with buyers.',
      metrics: {
        scale: '100M Views',
        revenue: '€1B GMV',
        growth: '520% ROI'
      },
      color: '#2a2a2a',
      highlight: 'Build Your Own TikTok Live'
    },
    {
      id: 'services',
      name: 'Services',
      initial: 'X',
      category: 'marketplace',
      tagline: 'Service Exchange',
      shortDesc: 'Professional services platform',
      description: 'Connect service providers with customers, manage bookings, handle payments, ensure quality at scale.',
      metrics: {
        scale: '200K Providers',
        revenue: '€500M GMV',
        growth: '340% ROI'
      },
      color: '#0a0a0a',
      highlight: 'Build Your Own Uber'
    },
    {
      id: 'properties',
      name: 'Real Estate',
      initial: 'R',
      category: 'marketplace',
      tagline: 'Property Platform',
      shortDesc: 'Real estate ecosystem',
      description: 'List properties, connect agents, facilitate transactions, revolutionize how real estate is traded.',
      metrics: {
        scale: '5M Listings',
        revenue: '€50B GMV',
        growth: '290% ROI'
      },
      color: '#1a1a1a',
      highlight: 'Build Your Own Zillow'
    },
    {
      id: 'automotive',
      name: 'Automotive',
      initial: 'A',
      category: 'marketplace',
      tagline: 'Vehicle Commerce',
      shortDesc: 'Automotive marketplace',
      description: 'List vehicles, connect dealers, facilitate financing, transform how cars are bought and sold.',
      metrics: {
        scale: '2M Vehicles',
        revenue: '€20B GMV',
        growth: '320% ROI'
      },
      color: '#2a2a2a',
      highlight: 'Build Your Own AutoTrader'
    },
    {
      id: 'deals',
      name: 'Deals',
      initial: 'D',
      category: 'commerce',
      tagline: 'Flash Sales',
      shortDesc: 'Group buying platform',
      description: 'Flash sales, group buying, daily deals, and time-limited offers that drive urgency and volume.',
      metrics: {
        scale: '10K Daily',
        revenue: '€2B Saved',
        growth: '420% ROI'
      },
      color: '#0a0a0a',
      highlight: 'Build Your Own Groupon'
    },
    {
      id: 'tickets',
      name: 'Events',
      initial: 'T',
      category: 'commerce',
      tagline: 'Event Platform',
      shortDesc: 'Ticketing ecosystem',
      description: 'Sell tickets, manage venues, handle seating, create the ultimate event ecosystem.',
      metrics: {
        scale: '100M Tickets',
        revenue: '€5B GMV',
        growth: '380% ROI'
      },
      color: '#1a1a1a',
      highlight: 'Build Your Own Ticketmaster'
    },
    {
      id: 'jobs',
      name: 'Talent',
      initial: 'J',
      category: 'marketplace',
      tagline: 'Recruitment Platform',
      shortDesc: 'Talent marketplace',
      description: 'Connect talent with opportunities, streamline hiring, build the ultimate career platform.',
      metrics: {
        scale: '50M Profiles',
        revenue: '€1B Placed',
        growth: '310% ROI'
      },
      color: '#2a2a2a',
      highlight: 'Build Your Own LinkedIn'
    }
  ];

  const categories = [
    { id: 'all', name: 'All Verticals', count: 9 },
    { id: 'commerce', name: 'Commerce', count: 3 },
    { id: 'social', name: 'Social', count: 1 },
    { id: 'marketplace', name: 'Marketplace', count: 4 },
    { id: 'media', name: 'Media', count: 1 }
  ];

  const filteredVerticals = activeCategory === 'all' 
    ? coreVerticals 
    : coreVerticals.filter(v => v.category === activeCategory);

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav} style={{
        background: 'white',
        borderBottom: '1px solid #e5e5e7'
      }}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand} style={{color: '#0a0a0a', fontWeight: '700'}}>
            Ecosystem OS
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo" style={{color: '#6b6b6b'}}>Overview</Link>
            <Link href="/demo/commerce" style={{color: '#6b6b6b'}}>Commerce</Link>
            <Link href="/demo/social" style={{color: '#6b6b6b'}}>Social</Link>
            <Link href="/demo/infrastructure" style={{color: '#6b6b6b'}}>Infrastructure</Link>
            <Link href="/demo/verticals" style={{color: '#0a0a0a', fontWeight: 700}}>Verticals</Link>
            <Link href="/demo/intelligence" style={{color: '#6b6b6b'}}>Intelligence</Link>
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

      {/* Hero Section - Simplified */}
      <section style={{
        background: 'white',
        padding: '4rem 0',
        borderBottom: '1px solid #e5e5e7'
      }}>
        <div style={{
          maxWidth: '1200px',
          margin: '0 auto',
          padding: '0 2rem',
          textAlign: 'center'
        }}>
          <h1 style={{
            fontSize: '3.5rem',
            fontWeight: '700',
            color: '#0a0a0a',
            marginBottom: '1rem',
            lineHeight: '1.1'
          }}>
            Nine Verticals. One Platform.
          </h1>
          <p style={{
            fontSize: '1.25rem',
            color: '#6b6b6b',
            maxWidth: '700px',
            margin: '0 auto 3rem',
            lineHeight: '1.6'
          }}>
            Each vertical is a complete business platform. Combine them to create 
            network effects that multiply value exponentially.
          </p>

          {/* Network Effect Visual */}
          <div style={{
            display: 'flex',
            justifyContent: 'center',
            gap: '3rem',
            flexWrap: 'wrap'
          }}>
            {[
              { verticals: 1, multiplier: '1x', label: 'Linear' },
              { verticals: 3, multiplier: '9x', label: 'Network' },
              { verticals: 5, multiplier: '25x', label: 'Ecosystem' },
              { verticals: 9, multiplier: '81x', label: 'Dominance' }
            ].map((item, idx) => (
              <div key={idx} style={{textAlign: 'center'}}>
                <div style={{
                  fontSize: '2.5rem',
                  fontWeight: '700',
                  color: '#0a0a0a',
                  marginBottom: '0.25rem'
                }}>{item.multiplier}</div>
                <div style={{
                  fontSize: '0.875rem',
                  color: '#8a8a8a'
                }}>{item.verticals} {item.verticals === 1 ? 'Vertical' : 'Verticals'}</div>
                <div style={{
                  fontSize: '0.75rem',
                  color: '#b0b0b0',
                  marginTop: '0.25rem'
                }}>{item.label}</div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Category Filter - Simplified */}
      <section style={{
        background: '#fafafa',
        padding: '1.5rem 0',
        borderBottom: '1px solid #e5e5e7',
        position: 'sticky',
        top: '73px',
        zIndex: 90
      }}>
        <div style={{
          maxWidth: '1200px',
          margin: '0 auto',
          padding: '0 2rem',
          display: 'flex',
          gap: '0.75rem',
          justifyContent: 'center'
        }}>
          {categories.map(cat => (
            <button
              key={cat.id}
              onClick={() => setActiveCategory(cat.id)}
              style={{
                padding: '0.5rem 1.25rem',
                background: activeCategory === cat.id ? '#0a0a0a' : 'white',
                color: activeCategory === cat.id ? 'white' : '#6b6b6b',
                border: 'none',
                borderRadius: '6px',
                fontWeight: '500',
                cursor: 'pointer',
                transition: 'all 0.2s ease',
                fontSize: '0.9375rem'
              }}
            >
              {cat.name}
              {cat.count > 0 && (
                <span style={{
                  marginLeft: '0.5rem',
                  opacity: 0.7
                }}>({cat.count})</span>
              )}
            </button>
          ))}
        </div>
      </section>

      {/* Verticals Grid - Clean Design */}
      <section style={{padding: '3rem 0', background: 'white'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fill, minmax(360px, 1fr))',
            gap: '1.5rem'
          }}>
            {filteredVerticals.map((vertical) => (
              <div
                key={vertical.id}
                style={{
                  background: 'white',
                  border: '1px solid #e5e5e7',
                  borderRadius: '12px',
                  padding: '1.75rem',
                  cursor: 'pointer',
                  transition: 'all 0.2s ease',
                  position: 'relative'
                }}
                onClick={() => {
                  setSelectedVertical(vertical);
                  setShowDetailModal(true);
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.transform = 'translateY(-2px)';
                  e.currentTarget.style.boxShadow = '0 8px 20px rgba(0,0,0,0.06)';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.transform = 'translateY(0)';
                  e.currentTarget.style.boxShadow = 'none';
                }}
              >
                {/* Header */}
                <div style={{
                  display: 'flex',
                  alignItems: 'flex-start',
                  justifyContent: 'space-between',
                  marginBottom: '1rem'
                }}>
                  <div style={{display: 'flex', alignItems: 'center', gap: '1rem'}}>
                    {/* Clean Initial */}
                    <div style={{
                      width: '48px',
                      height: '48px',
                      background: vertical.color,
                      borderRadius: '10px',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      fontSize: '1.25rem',
                      fontWeight: '600',
                      color: 'white'
                    }}>
                      {vertical.initial}
                    </div>
                    <div>
                      <h3 style={{
                        fontSize: '1.25rem',
                        fontWeight: '600',
                        color: '#0a0a0a',
                        margin: 0
                      }}>{vertical.name}</h3>
                      <p style={{
                        fontSize: '0.8125rem',
                        color: '#8a8a8a',
                        margin: 0
                      }}>{vertical.tagline}</p>
                    </div>
                  </div>
                </div>

                {/* Description */}
                <p style={{
                  fontSize: '0.875rem',
                  color: '#6b6b6b',
                  lineHeight: '1.5',
                  marginBottom: '1.25rem',
                  minHeight: '42px'
                }}>
                  {vertical.shortDesc}
                </p>

                {/* Highlight */}
                <div style={{
                  padding: '0.5rem 0.75rem',
                  background: '#fafafa',
                  borderRadius: '6px',
                  marginBottom: '1.25rem'
                }}>
                  <div style={{
                    fontSize: '0.75rem',
                    color: '#8a8a8a',
                    marginBottom: '0.125rem'
                  }}>BUILD</div>
                  <div style={{
                    fontSize: '0.9375rem',
                    fontWeight: '600',
                    color: '#0a0a0a'
                  }}>{vertical.highlight}</div>
                </div>

                {/* Metrics - Simplified */}
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(3, 1fr)',
                  gap: '0.75rem',
                  paddingTop: '1rem',
                  borderTop: '1px solid #f0f0f0'
                }}>
                  <div>
                    <div style={{
                      fontSize: '0.75rem',
                      color: '#8a8a8a',
                      marginBottom: '0.125rem'
                    }}>Scale</div>
                    <div style={{
                      fontSize: '0.875rem',
                      fontWeight: '600',
                      color: '#0a0a0a'
                    }}>{vertical.metrics.scale}</div>
                  </div>
                  <div>
                    <div style={{
                      fontSize: '0.75rem',
                      color: '#8a8a8a',
                      marginBottom: '0.125rem'
                    }}>Revenue</div>
                    <div style={{
                      fontSize: '0.875rem',
                      fontWeight: '600',
                      color: '#0a0a0a'
                    }}>{vertical.metrics.revenue}</div>
                  </div>
                  <div>
                    <div style={{
                      fontSize: '0.75rem',
                      color: '#8a8a8a',
                      marginBottom: '0.125rem'
                    }}>ROI</div>
                    <div style={{
                      fontSize: '0.875rem',
                      fontWeight: '600',
                      color: '#0a0a0a'
                    }}>{vertical.metrics.growth}</div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Bottom CTA - Clean */}
      <section style={{
        padding: '4rem 0',
        background: '#fafafa',
        borderTop: '1px solid #e5e5e7'
      }}>
        <div style={{
          maxWidth: '800px',
          margin: '0 auto',
          padding: '0 2rem',
          textAlign: 'center'
        }}>
          <h2 style={{
            fontSize: '2.5rem',
            fontWeight: '700',
            color: '#0a0a0a',
            marginBottom: '1rem'
          }}>Start with One. Scale to Nine.</h2>
          <p style={{
            fontSize: '1.125rem',
            color: '#6b6b6b',
            marginBottom: '2rem'
          }}>
            Begin your ecosystem journey today. Launch in 8 weeks.
          </p>
          <div style={{display: 'flex', gap: '1rem', justifyContent: 'center'}}>
            <button style={{
              padding: '0.875rem 2rem',
              background: '#0a0a0a',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              fontSize: '1rem',
              fontWeight: '600',
              cursor: 'pointer'
            }}>
              Configure Platform →
            </button>
            <button style={{
              padding: '0.875rem 2rem',
              background: 'white',
              color: '#0a0a0a',
              border: '1px solid #e5e5e7',
              borderRadius: '8px',
              fontSize: '1rem',
              fontWeight: '600',
              cursor: 'pointer'
            }}>
              View Pricing
            </button>
          </div>
        </div>
      </section>

      {/* Detail Modal - Simplified */}
      {showDetailModal && selectedVertical && (
        <div style={{
          position: 'fixed',
          top: 0,
          left: 0,
          right: 0,
          bottom: 0,
          background: 'rgba(0,0,0,0.5)',
          zIndex: 1000,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          padding: '2rem'
        }}
        onClick={() => setShowDetailModal(false)}>
          <div style={{
            background: 'white',
            borderRadius: '16px',
            maxWidth: '600px',
            width: '100%',
            maxHeight: '80vh',
            overflow: 'auto',
            position: 'relative'
          }}
          onClick={(e) => e.stopPropagation()}>
            {/* Close Button */}
            <button
              onClick={() => setShowDetailModal(false)}
              style={{
                position: 'absolute',
                top: '1.5rem',
                right: '1.5rem',
                width: '32px',
                height: '32px',
                borderRadius: '50%',
                background: '#f0f0f0',
                border: 'none',
                fontSize: '1.25rem',
                cursor: 'pointer',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center'
              }}
            >×</button>

            {/* Modal Content */}
            <div style={{padding: '2.5rem'}}>
              {/* Header */}
              <div style={{
                display: 'flex',
                alignItems: 'center',
                gap: '1rem',
                marginBottom: '1.5rem'
              }}>
                <div style={{
                  width: '56px',
                  height: '56px',
                  background: selectedVertical.color,
                  borderRadius: '12px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontSize: '1.5rem',
                  fontWeight: '600',
                  color: 'white'
                }}>
                  {selectedVertical.initial}
                </div>
                <div>
                  <h2 style={{
                    fontSize: '1.75rem',
                    fontWeight: '700',
                    color: '#0a0a0a',
                    margin: 0
                  }}>{selectedVertical.name}</h2>
                  <p style={{
                    fontSize: '1rem',
                    color: '#6b6b6b',
                    margin: 0
                  }}>{selectedVertical.tagline}</p>
                </div>
              </div>

              {/* Description */}
              <p style={{
                fontSize: '1rem',
                color: '#4a4a4a',
                lineHeight: '1.6',
                marginBottom: '2rem'
              }}>
                {selectedVertical.description}
              </p>

              {/* Key Metrics */}
              <div style={{
                padding: '1.5rem',
                background: '#fafafa',
                borderRadius: '8px',
                marginBottom: '2rem'
              }}>
                <h3 style={{
                  fontSize: '0.875rem',
                  fontWeight: '600',
                  color: '#8a8a8a',
                  marginBottom: '1rem',
                  textTransform: 'uppercase',
                  letterSpacing: '0.5px'
                }}>Platform Metrics</h3>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(3, 1fr)',
                  gap: '1rem'
                }}>
                  <div>
                    <div style={{
                      fontSize: '1.25rem',
                      fontWeight: '700',
                      color: '#0a0a0a'
                    }}>{selectedVertical.metrics.scale}</div>
                    <div style={{
                      fontSize: '0.75rem',
                      color: '#6b6b6b'
                    }}>Scale</div>
                  </div>
                  <div>
                    <div style={{
                      fontSize: '1.25rem',
                      fontWeight: '700',
                      color: '#0a0a0a'
                    }}>{selectedVertical.metrics.revenue}</div>
                    <div style={{
                      fontSize: '0.75rem',
                      color: '#6b6b6b'
                    }}>Revenue</div>
                  </div>
                  <div>
                    <div style={{
                      fontSize: '1.25rem',
                      fontWeight: '700',
                      color: '#0a0a0a'
                    }}>{selectedVertical.metrics.growth}</div>
                    <div style={{
                      fontSize: '0.75rem',
                      color: '#6b6b6b'
                    }}>Year 1 ROI</div>
                  </div>
                </div>
              </div>

              {/* CTA */}
              <button style={{
                width: '100%',
                padding: '0.875rem',
                background: '#0a0a0a',
                color: 'white',
                border: 'none',
                borderRadius: '8px',
                fontSize: '1rem',
                fontWeight: '600',
                cursor: 'pointer'
              }}>
                Configure {selectedVertical.name} Platform →
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}