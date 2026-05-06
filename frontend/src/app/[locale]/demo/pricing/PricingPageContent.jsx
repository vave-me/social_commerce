'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function PricingPageContent() {
  const t = useTranslations('PricingPage');
  const [billingCycle, setBillingCycle] = useState('annual');
  const [selectedCurrency, setSelectedCurrency] = useState('EUR');
  const [showCalculator, setShowCalculator] = useState(false);
  
  // Advanced pricing calculator states
  const [monthlyUsers, setMonthlyUsers] = useState(100000);
  const [monthlyTransactions, setMonthlyTransactions] = useState(50000);
  const [storageNeeded, setStorageNeeded] = useState(100);
  const [selectedModules, setSelectedModules] = useState([]);

  const currencies = {
    EUR: { symbol: '€', rate: 1 },
    USD: { symbol: '$', rate: 1.08 },
    GBP: { symbol: '£', rate: 0.86 }
  };

  const formatPrice = (price) => {
    const converted = price * currencies[selectedCurrency].rate;
    return `${currencies[selectedCurrency].symbol}${converted.toLocaleString('en-US', { minimumFractionDigits: 0, maximumFractionDigits: 0 })}`;
  };

  const pricingTiers = [
    {
      name: 'Startup',
      subtitle: 'For emerging businesses',
      basePrice: 75000,
      monthlyInfra: 2500,
      features: [
        'Up to 100K monthly active users',
        'Core ecosystem modules',
        'Standard support (24h response)',
        '99.9% uptime SLA',
        'Basic customization',
        'Single region deployment',
        'Community support access',
        'Monthly analytics reports'
      ],
      limitations: [
        'No custom development',
        'Standard UI themes only',
        'Limited API calls (1M/month)'
      ],
      highlighted: false
    },
    {
      name: 'Growth',
      subtitle: 'For scaling enterprises',
      basePrice: 150000,
      monthlyInfra: 5000,
      features: [
        'Up to 1M monthly active users',
        'All ecosystem modules',
        'Priority support (4h response)',
        '99.95% uptime SLA',
        'Advanced customization',
        'Multi-region deployment',
        'Dedicated success manager',
        'Real-time analytics dashboard',
        'Custom integrations',
        'A/B testing framework'
      ],
      limitations: [
        'Limited custom development (40h/month)',
        'Up to 10M API calls/month'
      ],
      highlighted: true,
      badge: 'MOST POPULAR'
    },
    {
      name: 'Enterprise',
      subtitle: 'For industry leaders',
      basePrice: 300000,
      monthlyInfra: 10000,
      features: [
        'Unlimited users',
        'All modules + custom development',
        'Dedicated support team (1h response)',
        '99.99% uptime SLA',
        'Full white-label customization',
        'Global deployment',
        'Executive business reviews',
        'Custom analytics & BI',
        'Unlimited integrations',
        'Priority feature development',
        'On-premise deployment option',
        'Compliance certifications'
      ],
      limitations: [],
      highlighted: false
    }
  ];

  const additionalModules = [
    { id: 'ai-advanced', name: 'Advanced AI Suite', price: 15000, monthly: 500 },
    { id: 'blockchain', name: 'Blockchain Integration', price: 25000, monthly: 1000 },
    { id: 'ar-vr', name: 'AR/VR Commerce', price: 35000, monthly: 1500 },
    { id: 'iot', name: 'IoT Integration', price: 20000, monthly: 800 },
    { id: 'analytics-pro', name: 'Analytics Pro', price: 10000, monthly: 300 },
    { id: 'marketplace-pro', name: 'Marketplace Pro', price: 15000, monthly: 600 }
  ];

  const calculateCustomPrice = () => {
    let basePrice = 50000;
    let monthlyPrice = 1000;

    // User-based pricing
    if (monthlyUsers > 100000) basePrice += (monthlyUsers - 100000) * 0.1;
    if (monthlyUsers > 1000000) basePrice += (monthlyUsers - 1000000) * 0.05;
    
    // Transaction-based pricing
    if (monthlyTransactions > 50000) monthlyPrice += (monthlyTransactions - 50000) * 0.01;
    
    // Storage-based pricing
    if (storageNeeded > 100) monthlyPrice += (storageNeeded - 100) * 5;
    
    // Module-based pricing
    selectedModules.forEach(moduleId => {
      const module = additionalModules.find(m => m.id === moduleId);
      if (module) {
        basePrice += module.price;
        monthlyPrice += module.monthly;
      }
    });

    return { basePrice, monthlyPrice };
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Ecosystem Pricing
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/pricing" style={{color: '#1a1a1a', fontWeight: 700}}>Pricing</Link>
            <Link href="/demo/features">Features</Link>
            <Link href="/demo/security">Security</Link>
            <Link href="/demo/resources">Resources</Link>
            <button className={styles.navCta} style={{background: '#1a1a1a', color: 'white'}}>
              Schedule Consultation
            </button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero} style={{background: 'linear-gradient(135deg, #fafafa 0%, #f5f5f5 100%)'}}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge} style={{background: '#f0f0f0', color: '#666'}}>
            Transparent Pricing • No Hidden Fees • Success-Based Model
          </div>
          
          <h1 className={styles.heroTitle}>
            <span style={{color: '#1a1a1a'}}>
              Investment That Transforms Your Business
            </span>
          </h1>
          
          <p className={styles.heroSubtitle} style={{color: '#666'}}>
            One-time implementation fee plus predictable monthly infrastructure costs. 
            Our 2.5% revenue share means we only succeed when you succeed. 
            Compare this to 15-30% platform fees elsewhere.
          </p>

          <div style={{display: 'flex', gap: '1rem', justifyContent: 'center', marginTop: '2rem'}}>
            <button 
              onClick={() => setShowCalculator(!showCalculator)}
              style={{
                padding: '1rem 2rem',
                background: '#1a1a1a',
                color: 'white',
                border: 'none',
                borderRadius: '8px',
                fontSize: '1rem',
                fontWeight: '600',
                cursor: 'pointer'
              }}
            >
              Open Price Calculator
            </button>
            <select 
              value={selectedCurrency}
              onChange={(e) => setSelectedCurrency(e.target.value)}
              style={{
                padding: '1rem',
                border: '2px solid #e5e5e7',
                borderRadius: '8px',
                fontSize: '1rem',
                cursor: 'pointer'
              }}
            >
              <option value="EUR">EUR (€)</option>
              <option value="USD">USD ($)</option>
              <option value="GBP">GBP (£)</option>
            </select>
          </div>
        </div>
      </section>

      {/* Value Proposition */}
      <section style={{padding: '4rem 0', background: 'white'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
            gap: '2rem',
            marginBottom: '3rem'
          }}>
            <div style={{textAlign: 'center'}}>
              <div style={{fontSize: '2.5rem', fontWeight: '700', color: '#1a1a1a'}}>
                10x
              </div>
              <div style={{color: '#666', marginTop: '0.5rem'}}>
                Lower fees than traditional platforms
              </div>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{fontSize: '2.5rem', fontWeight: '700', color: '#1a1a1a'}}>
                100%
              </div>
              <div style={{color: '#666', marginTop: '0.5rem'}}>
                Data and customer ownership
              </div>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{fontSize: '2.5rem', fontWeight: '700', color: '#1a1a1a'}}>
                8 weeks
              </div>
              <div style={{color: '#666', marginTop: '0.5rem'}}>
                From contract to launch
              </div>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{fontSize: '2.5rem', fontWeight: '700', color: '#1a1a1a'}}>
                2.5%
              </div>
              <div style={{color: '#666', marginTop: '0.5rem'}}>
                Revenue share only
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Pricing Tiers */}
      <section style={{padding: '4rem 0', background: '#fafafa'}}>
        <div style={{maxWidth: '1400px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{textAlign: 'center', marginBottom: '3rem'}}>
            <h2 style={{fontSize: '2.5rem', marginBottom: '1rem', color: '#1a1a1a'}}>
              Choose Your Growth Path
            </h2>
            <p style={{fontSize: '1.25rem', color: '#666'}}>
              All plans include core platform features. Scale as you grow.
            </p>
          </div>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
            gap: '2rem'
          }}>
            {pricingTiers.map((tier, idx) => (
              <div key={idx} style={{
                padding: '2rem',
                background: 'white',
                borderRadius: '16px',
                border: tier.highlighted ? '2px solid #1a1a1a' : '1px solid #e5e5e7',
                position: 'relative',
                transform: tier.highlighted ? 'scale(1.05)' : 'scale(1)',
                boxShadow: tier.highlighted ? '0 20px 40px rgba(0,0,0,0.1)' : '0 4px 6px rgba(0,0,0,0.05)'
              }}>
                {tier.badge && (
                  <div style={{
                    position: 'absolute',
                    top: '-12px',
                    left: '50%',
                    transform: 'translateX(-50%)',
                    padding: '0.5rem 1.5rem',
                    background: '#1a1a1a',
                    color: 'white',
                    borderRadius: '20px',
                    fontSize: '0.75rem',
                    fontWeight: '600',
                    letterSpacing: '0.05em'
                  }}>
                    {tier.badge}
                  </div>
                )}

                <div style={{textAlign: 'center', marginBottom: '2rem'}}>
                  <h3 style={{fontSize: '1.75rem', marginBottom: '0.5rem', color: '#1a1a1a'}}>
                    {tier.name}
                  </h3>
                  <p style={{color: '#666', fontSize: '0.875rem'}}>
                    {tier.subtitle}
                  </p>
                </div>

                <div style={{marginBottom: '2rem'}}>
                  <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                    Implementation Fee
                  </div>
                  <div style={{fontSize: '2.5rem', fontWeight: '700', color: '#1a1a1a'}}>
                    {formatPrice(tier.basePrice)}
                  </div>
                  <div style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
                    one-time payment
                  </div>
                </div>

                <div style={{
                  padding: '1rem',
                  background: '#f5f5f5',
                  borderRadius: '8px',
                  marginBottom: '2rem'
                }}>
                  <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem'}}>
                    <span style={{color: '#666'}}>Infrastructure:</span>
                    <strong>{formatPrice(tier.monthlyInfra)}/mo</strong>
                  </div>
                  <div style={{display: 'flex', justifyContent: 'space-between'}}>
                    <span style={{color: '#666'}}>Revenue Share:</span>
                    <strong>2.5% of GMV</strong>
                  </div>
                </div>

                <div style={{marginBottom: '2rem'}}>
                  <h4 style={{fontSize: '0.875rem', fontWeight: '600', marginBottom: '1rem', color: '#1a1a1a'}}>
                    INCLUDED FEATURES
                  </h4>
                  <ul style={{margin: 0, padding: 0, listStyle: 'none'}}>
                    {tier.features.map((feature, i) => (
                      <li key={i} style={{
                        padding: '0.5rem 0',
                        borderBottom: i < tier.features.length - 1 ? '1px solid #f0f0f0' : 'none',
                        fontSize: '0.875rem',
                        color: '#666',
                        display: 'flex',
                        alignItems: 'start',
                        gap: '0.5rem'
                      }}>
                        <span style={{color: '#1a1a1a'}}>✓</span>
                        {feature}
                      </li>
                    ))}
                  </ul>
                </div>

                {tier.limitations.length > 0 && (
                  <div style={{marginBottom: '2rem'}}>
                    <h4 style={{fontSize: '0.875rem', fontWeight: '600', marginBottom: '1rem', color: '#666'}}>
                      LIMITATIONS
                    </h4>
                    <ul style={{margin: 0, padding: 0, listStyle: 'none'}}>
                      {tier.limitations.map((limitation, i) => (
                        <li key={i} style={{
                          padding: '0.5rem 0',
                          fontSize: '0.875rem',
                          color: '#999',
                          display: 'flex',
                          alignItems: 'start',
                          gap: '0.5rem'
                        }}>
                          <span>×</span>
                          {limitation}
                        </li>
                      ))}
                    </ul>
                  </div>
                )}

                <button style={{
                  width: '100%',
                  padding: '1rem',
                  background: tier.highlighted ? '#1a1a1a' : 'white',
                  color: tier.highlighted ? 'white' : '#1a1a1a',
                  border: tier.highlighted ? 'none' : '2px solid #1a1a1a',
                  borderRadius: '8px',
                  fontSize: '1rem',
                  fontWeight: '600',
                  cursor: 'pointer'
                }}>
                  Get Started
                </button>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Custom Calculator */}
      {showCalculator && (
        <section style={{padding: '4rem 0', background: 'white'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2rem', marginBottom: '3rem', textAlign: 'center', color: '#1a1a1a'}}>
              Custom Pricing Calculator
            </h2>

            <div style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              gap: '3rem'
            }}>
              <div>
                <h3 style={{marginBottom: '2rem', color: '#1a1a1a'}}>Configure Your Platform</h3>
                
                <div style={{marginBottom: '2rem'}}>
                  <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#666'}}>
                    Monthly Active Users
                  </label>
                  <input
                    type="range"
                    min="10000"
                    max="10000000"
                    step="10000"
                    value={monthlyUsers}
                    onChange={(e) => setMonthlyUsers(parseInt(e.target.value))}
                    style={{width: '100%'}}
                  />
                  <div style={{display: 'flex', justifyContent: 'space-between', marginTop: '0.5rem'}}>
                    <span style={{color: '#666'}}>10K</span>
                    <strong>{monthlyUsers.toLocaleString()}</strong>
                    <span style={{color: '#666'}}>10M</span>
                  </div>
                </div>

                <div style={{marginBottom: '2rem'}}>
                  <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#666'}}>
                    Monthly Transactions
                  </label>
                  <input
                    type="range"
                    min="1000"
                    max="1000000"
                    step="1000"
                    value={monthlyTransactions}
                    onChange={(e) => setMonthlyTransactions(parseInt(e.target.value))}
                    style={{width: '100%'}}
                  />
                  <div style={{display: 'flex', justifyContent: 'space-between', marginTop: '0.5rem'}}>
                    <span style={{color: '#666'}}>1K</span>
                    <strong>{monthlyTransactions.toLocaleString()}</strong>
                    <span style={{color: '#666'}}>1M</span>
                  </div>
                </div>

                <div style={{marginBottom: '2rem'}}>
                  <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#666'}}>
                    Storage (GB)
                  </label>
                  <input
                    type="range"
                    min="10"
                    max="10000"
                    step="10"
                    value={storageNeeded}
                    onChange={(e) => setStorageNeeded(parseInt(e.target.value))}
                    style={{width: '100%'}}
                  />
                  <div style={{display: 'flex', justifyContent: 'space-between', marginTop: '0.5rem'}}>
                    <span style={{color: '#666'}}>10GB</span>
                    <strong>{storageNeeded}GB</strong>
                    <span style={{color: '#666'}}>10TB</span>
                  </div>
                </div>

                <div>
                  <label style={{display: 'block', marginBottom: '1rem', fontWeight: '600', color: '#666'}}>
                    Additional Modules
                  </label>
                  {additionalModules.map(module => (
                    <label key={module.id} style={{
                      display: 'flex',
                      alignItems: 'center',
                      marginBottom: '1rem',
                      cursor: 'pointer'
                    }}>
                      <input
                        type="checkbox"
                        checked={selectedModules.includes(module.id)}
                        onChange={(e) => {
                          if (e.target.checked) {
                            setSelectedModules([...selectedModules, module.id]);
                          } else {
                            setSelectedModules(selectedModules.filter(id => id !== module.id));
                          }
                        }}
                        style={{marginRight: '0.5rem'}}
                      />
                      <span style={{flex: 1}}>{module.name}</span>
                      <span style={{color: '#666'}}>
                        +{formatPrice(module.price)} / +{formatPrice(module.monthly)}/mo
                      </span>
                    </label>
                  ))}
                </div>
              </div>

              <div>
                <div style={{
                  position: 'sticky',
                  top: '2rem',
                  padding: '2rem',
                  background: '#f5f5f5',
                  borderRadius: '16px'
                }}>
                  <h3 style={{marginBottom: '2rem', color: '#1a1a1a'}}>Your Custom Quote</h3>
                  
                  {(() => {
                    const { basePrice, monthlyPrice } = calculateCustomPrice();
                    return (
                      <>
                        <div style={{marginBottom: '2rem'}}>
                          <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                            One-time Implementation
                          </div>
                          <div style={{fontSize: '2.5rem', fontWeight: '700', color: '#1a1a1a'}}>
                            {formatPrice(basePrice)}
                          </div>
                        </div>

                        <div style={{marginBottom: '2rem'}}>
                          <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                            Monthly Infrastructure
                          </div>
                          <div style={{fontSize: '1.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                            {formatPrice(monthlyPrice)}/month
                          </div>
                        </div>

                        <div style={{
                          padding: '1rem',
                          background: 'white',
                          borderRadius: '8px',
                          marginBottom: '2rem'
                        }}>
                          <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                            Plus Revenue Share
                          </div>
                          <div style={{fontSize: '1.25rem', fontWeight: '600'}}>
                            2.5% of GMV
                          </div>
                        </div>

                        <div style={{
                          padding: '1rem',
                          background: '#e8f5e9',
                          borderRadius: '8px',
                          marginBottom: '2rem'
                        }}>
                          <div style={{fontSize: '0.875rem', fontWeight: '600', marginBottom: '0.5rem', color: '#2e7d32'}}>
                            ESTIMATED SAVINGS VS PLATFORMS
                          </div>
                          <div style={{fontSize: '1.5rem', fontWeight: '700', color: '#2e7d32'}}>
                            {formatPrice(monthlyPrice * 10)}/month
                          </div>
                          <div style={{fontSize: '0.75rem', color: '#666', marginTop: '0.5rem'}}>
                            Based on 25% platform fees avoided
                          </div>
                        </div>

                        <button style={{
                          width: '100%',
                          padding: '1rem',
                          background: '#1a1a1a',
                          color: 'white',
                          border: 'none',
                          borderRadius: '8px',
                          fontSize: '1rem',
                          fontWeight: '600',
                          cursor: 'pointer'
                        }}>
                          Get This Quote →
                        </button>
                      </>
                    );
                  })()}
                </div>
              </div>
            </div>
          </div>
        </section>
      )}

      {/* ROI Section */}
      <section style={{padding: '4rem 0', background: '#1a1a1a', color: 'white'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{fontSize: '2.5rem', marginBottom: '3rem', textAlign: 'center'}}>
            Return on Investment
          </h2>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
            gap: '3rem'
          }}>
            <div>
              <h3 style={{fontSize: '1.5rem', marginBottom: '1rem'}}>Year 1</h3>
              <div style={{fontSize: '2rem', fontWeight: '700', marginBottom: '0.5rem'}}>
                Break Even
              </div>
              <p style={{opacity: 0.8}}>
                Most clients recover their investment within 12 months through reduced platform fees and increased conversion rates.
              </p>
            </div>
            <div>
              <h3 style={{fontSize: '1.5rem', marginBottom: '1rem'}}>Year 2</h3>
              <div style={{fontSize: '2rem', fontWeight: '700', marginBottom: '0.5rem'}}>
                3-5x ROI
              </div>
              <p style={{opacity: 0.8}}>
                With full control over your ecosystem, expect exponential growth in customer lifetime value and retention.
              </p>
            </div>
            <div>
              <h3 style={{fontSize: '1.5rem', marginBottom: '1rem'}}>Year 3+</h3>
              <div style={{fontSize: '2rem', fontWeight: '700', marginBottom: '0.5rem'}}>
                10x+ ROI
              </div>
              <p style={{opacity: 0.8}}>
                Network effects compound. Your platform becomes a valuable asset, not just a cost center.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* FAQ */}
      <section style={{padding: '4rem 0', background: 'white'}}>
        <div style={{maxWidth: '800px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{fontSize: '2rem', marginBottom: '3rem', textAlign: 'center', color: '#1a1a1a'}}>
            Frequently Asked Questions
          </h2>

          {[
            {
              q: 'What is included in the implementation fee?',
              a: 'The implementation fee covers platform configuration, customization, integration with your existing systems, team training, and launch support. It\'s a one-time investment in your digital infrastructure.'
            },
            {
              q: 'How does the revenue share model work?',
              a: 'We charge 2.5% of your gross merchandise value (GMV). This aligns our incentives - we only succeed when you succeed. Compare this to 15-30% fees on traditional platforms.'
            },
            {
              q: 'Can I change plans later?',
              a: 'Yes, you can upgrade at any time. The platform is designed to scale with your business. Downgrading requires a 90-day notice period.'
            },
            {
              q: 'What about data ownership?',
              a: 'You own 100% of your data. We provide tools for complete data export at any time. No vendor lock-in.'
            },
            {
              q: 'Is there a trial period?',
              a: 'We offer a 30-day proof of concept for Enterprise clients, allowing you to validate the platform with your specific requirements.'
            }
          ].map((faq, idx) => (
            <div key={idx} style={{
              marginBottom: '2rem',
              padding: '1.5rem',
              background: '#f5f5f5',
              borderRadius: '12px'
            }}>
              <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                {faq.q}
              </h3>
              <p style={{color: '#666', margin: 0}}>
                {faq.a}
              </p>
            </div>
          ))}
        </div>
      </section>

      {/* CTA Section */}
      <section className={styles.ctaSection} style={{background: '#f5f5f5'}}>
        <h2 style={{color: '#1a1a1a'}}>Ready to Transform Your Business?</h2>
        <p style={{color: '#666'}}>Schedule a consultation to get your custom quote</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary} style={{background: '#1a1a1a', color: 'white'}}>
            Schedule Consultation →
          </button>
          <button className={styles.ctaSecondary} style={{border: '2px solid #1a1a1a', color: '#1a1a1a'}}>
            Download Pricing Guide
          </button>
        </div>
      </section>
    </div>
  );
}