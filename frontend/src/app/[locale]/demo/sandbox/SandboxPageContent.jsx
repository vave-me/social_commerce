'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function SandboxPageContent() {
  const t = useTranslations('SandboxPage');
  const [activeDemo, setActiveDemo] = useState('marketplace');
  const [isPlaying, setIsPlaying] = useState(false);
  const [selectedTemplate, setSelectedTemplate] = useState('');
  const [apiKey, setApiKey] = useState('');
  const [showApiKey, setShowApiKey] = useState(false);

  const demoEnvironments = [
    {
      id: 'marketplace',
      name: 'Multi-Vendor Marketplace',
      description: 'Full-featured marketplace with vendor management, commission system, and analytics',
      features: ['Vendor onboarding', 'Commission management', 'Multi-currency', 'Review system'],
      apiEndpoint: 'https://sandbox-marketplace.ecosystem.io',
      status: 'active'
    },
    {
      id: 'social',
      name: 'Social Commerce Platform',
      description: 'Instagram-style shopping experience with social features and influencer tools',
      features: ['Social feeds', 'Live streaming', 'Influencer dashboard', 'Shoppable posts'],
      apiEndpoint: 'https://sandbox-social.ecosystem.io',
      status: 'active'
    },
    {
      id: 'b2b',
      name: 'B2B Trading Portal',
      description: 'Enterprise procurement platform with quote management and approval workflows',
      features: ['Quote system', 'Bulk ordering', 'Approval workflows', 'Net terms'],
      apiEndpoint: 'https://sandbox-b2b.ecosystem.io',
      status: 'active'
    },
    {
      id: 'services',
      name: 'Service Marketplace',
      description: 'Platform for booking services with calendar integration and provider management',
      features: ['Booking calendar', 'Service providers', 'Payment escrow', 'Reviews'],
      apiEndpoint: 'https://sandbox-services.ecosystem.io',
      status: 'maintenance'
    }
  ];

  const templates = [
    { id: 'fashion', name: 'Fashion & Apparel', icon: '👔' },
    { id: 'electronics', name: 'Electronics', icon: '📱' },
    { id: 'food', name: 'Food & Beverage', icon: '🍔' },
    { id: 'health', name: 'Health & Beauty', icon: '💄' },
    { id: 'home', name: 'Home & Garden', icon: '🏡' },
    { id: 'automotive', name: 'Automotive', icon: '🚗' },
    { id: 'realestate', name: 'Real Estate', icon: '🏢' },
    { id: 'education', name: 'Education', icon: '🎓' }
  ];

  const sampleCode = {
    javascript: `// Initialize Ecosystem SDK
import { EcosystemSDK } from '@ecosystem/sdk';

const ecosystem = new EcosystemSDK({
  apiKey: 'your-api-key',
  environment: 'sandbox'
});

// Create a product
const product = await ecosystem.products.create({
  name: 'Premium Widget',
  price: 99.99,
  currency: 'EUR',
  description: 'High-quality widget',
  category: 'electronics',
  stock: 100
});

// Process an order
const order = await ecosystem.orders.create({
  customer: { email: 'redacted-email@example.com' },
  items: [{ productId: product.id, quantity: 2 }],
  payment: { method: 'card' }
});`,
    python: `# Initialize Ecosystem SDK
from ecosystem_sdk import EcosystemSDK

ecosystem = EcosystemSDK(
    api_key='your-api-key',
    environment='sandbox'
)

# Create a product
product = ecosystem.products.create(
    name='Premium Widget',
    price=99.99,
    currency='EUR',
    description='High-quality widget',
    category='electronics',
    stock=100
)

# Process an order
order = ecosystem.orders.create(
    customer={'email': 'redacted-email@example.com'},
    items=[{'product_id': product.id, 'quantity': 2}],
    payment={'method': 'card'}
)`,
    curl: `# Create a product
curl -X POST https://sandbox-api.ecosystem.io/v1/products \\
  -H "Authorization: Bearer your-api-key" \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "Premium Widget",
    "price": 99.99,
    "currency": "EUR",
    "description": "High-quality widget",
    "category": "electronics",
    "stock": 100
  }'

# Process an order
curl -X POST https://sandbox-api.ecosystem.io/v1/orders \\
  -H "Authorization: Bearer your-api-key" \\
  -H "Content-Type: application/json" \\
  -d '{
    "customer": {"email": "redacted-email@example.com"},
    "items": [{"product_id": "prod_123", "quantity": 2}],
    "payment": {"method": "card"}
  }'`
  };

  const [selectedLanguage, setSelectedLanguage] = useState('javascript');

  const generateApiKey = () => {
    const key = 'sk_sandbox_' + Math.random().toString(36).substring(2, 15) + Math.random().toString(36).substring(2, 15);
    setApiKey(key);
    setShowApiKey(true);
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Ecosystem Sandbox
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/sandbox" style={{color: '#1a1a1a', fontWeight: 700}}>Sandbox</Link>
            <Link href="/demo/docs">API Docs</Link>
            <Link href="/demo/dashboard">Dashboard</Link>
            <button className={styles.navCta} style={{background: '#1a1a1a', color: 'white'}}>
              Get Production Access
            </button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero} style={{background: 'linear-gradient(135deg, #1a1a1a 0%, #2d2d2d 100%)', color: 'white'}}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge} style={{background: 'rgba(255,255,255,0.1)', color: 'white'}}>
            Interactive Demo • Live API • Test Environment
          </div>
          
          <h1 className={styles.heroTitle}>
            <span style={{color: 'white'}}>
              Try Before You Build
            </span>
          </h1>
          
          <p className={styles.heroSubtitle} style={{color: 'rgba(255,255,255,0.8)'}}>
            Explore our ecosystem platform in a risk-free sandbox environment. 
            Test APIs, experiment with configurations, and experience the power 
            of your future platform today.
          </p>

          <div className={styles.heroCta}>
            <button 
              onClick={generateApiKey}
              className={styles.primaryBtn} 
              style={{background: 'white', color: '#1a1a1a'}}
            >
              Generate Sandbox API Key →
            </button>
            <button className={styles.ghostBtn} style={{border: '2px solid white', color: 'white'}}>
              View Documentation
            </button>
          </div>

          {showApiKey && (
            <div style={{
              marginTop: '2rem',
              padding: '1rem',
              background: 'rgba(255,255,255,0.1)',
              borderRadius: '8px',
              border: '1px solid rgba(255,255,255,0.2)'
            }}>
              <div style={{fontSize: '0.875rem', marginBottom: '0.5rem'}}>Your Sandbox API Key:</div>
              <code style={{
                display: 'block',
                padding: '0.75rem',
                background: 'rgba(0,0,0,0.3)',
                borderRadius: '4px',
                fontSize: '0.875rem',
                wordBreak: 'break-all'
              }}>
                {apiKey}
              </code>
              <div style={{fontSize: '0.75rem', marginTop: '0.5rem', opacity: 0.8}}>
                Save this key - it will not be shown again. Valid for 30 days.
              </div>
            </div>
          )}
        </div>
      </section>

      {/* Demo Environments */}
      <section style={{padding: '4rem 0', background: 'white'}}>
        <div style={{maxWidth: '1400px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{fontSize: '2rem', marginBottom: '3rem', textAlign: 'center', color: '#1a1a1a'}}>
            Live Demo Environments
          </h2>

          <div style={{display: 'flex', gap: '2rem'}}>
            {/* Environment Selector */}
            <div style={{width: '300px'}}>
              <div style={{
                background: '#f5f5f5',
                borderRadius: '12px',
                padding: '1rem',
                marginBottom: '2rem'
              }}>
                <h3 style={{fontSize: '1rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                  Select Environment
                </h3>
                {demoEnvironments.map(env => (
                  <button
                    key={env.id}
                    onClick={() => setActiveDemo(env.id)}
                    style={{
                      width: '100%',
                      padding: '1rem',
                      background: activeDemo === env.id ? '#1a1a1a' : 'white',
                      color: activeDemo === env.id ? 'white' : '#1a1a1a',
                      border: '1px solid #e5e5e7',
                      borderRadius: '8px',
                      marginBottom: '0.5rem',
                      cursor: 'pointer',
                      textAlign: 'left',
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'center'
                    }}
                  >
                    <span>{env.name}</span>
                    <div style={{
                      width: '8px',
                      height: '8px',
                      borderRadius: '50%',
                      background: env.status === 'active' ? '#4caf50' : '#ff9800'
                    }} />
                  </button>
                ))}
              </div>

              <div style={{
                background: '#f5f5f5',
                borderRadius: '12px',
                padding: '1rem'
              }}>
                <h3 style={{fontSize: '1rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                  Quick Actions
                </h3>
                <button style={{
                  width: '100%',
                  padding: '0.75rem',
                  background: 'white',
                  border: '1px solid #e5e5e7',
                  borderRadius: '6px',
                  marginBottom: '0.5rem',
                  cursor: 'pointer'
                }}>
                  Reset Environment
                </button>
                <button style={{
                  width: '100%',
                  padding: '0.75rem',
                  background: 'white',
                  border: '1px solid #e5e5e7',
                  borderRadius: '6px',
                  marginBottom: '0.5rem',
                  cursor: 'pointer'
                }}>
                  Load Sample Data
                </button>
                <button style={{
                  width: '100%',
                  padding: '0.75rem',
                  background: 'white',
                  border: '1px solid #e5e5e7',
                  borderRadius: '6px',
                  cursor: 'pointer'
                }}>
                  View Logs
                </button>
              </div>
            </div>

            {/* Demo Display */}
            <div style={{flex: 1}}>
              {demoEnvironments.map(env => (
                activeDemo === env.id && (
                  <div key={env.id}>
                    <div style={{
                      padding: '2rem',
                      background: '#fafafa',
                      borderRadius: '12px',
                      marginBottom: '2rem'
                    }}>
                      <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'start', marginBottom: '1rem'}}>
                        <div>
                          <h3 style={{fontSize: '1.5rem', marginBottom: '0.5rem', color: '#1a1a1a'}}>
                            {env.name}
                          </h3>
                          <p style={{color: '#666', marginBottom: '1rem'}}>
                            {env.description}
                          </p>
                        </div>
                        <button
                          onClick={() => setIsPlaying(!isPlaying)}
                          style={{
                            padding: '0.75rem 1.5rem',
                            background: isPlaying ? '#f44336' : '#4caf50',
                            color: 'white',
                            border: 'none',
                            borderRadius: '8px',
                            cursor: 'pointer',
                            fontWeight: '600'
                          }}
                        >
                          {isPlaying ? 'Stop Demo' : 'Launch Demo'}
                        </button>
                      </div>

                      <div style={{display: 'flex', gap: '1rem', marginBottom: '1rem'}}>
                        {env.features.map((feature, idx) => (
                          <span key={idx} style={{
                            padding: '0.25rem 0.75rem',
                            background: 'white',
                            border: '1px solid #e5e5e7',
                            borderRadius: '20px',
                            fontSize: '0.875rem'
                          }}>
                            {feature}
                          </span>
                        ))}
                      </div>

                      <div style={{
                        padding: '1rem',
                        background: 'white',
                        borderRadius: '8px',
                        border: '1px solid #e5e5e7'
                      }}>
                        <div style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.25rem'}}>
                          API Endpoint:
                        </div>
                        <code style={{fontSize: '0.875rem'}}>
                          {env.apiEndpoint}
                        </code>
                      </div>
                    </div>

                    {/* Interactive Demo Frame */}
                    <div style={{
                      height: '600px',
                      background: '#f5f5f5',
                      borderRadius: '12px',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      border: '2px solid #e5e5e7'
                    }}>
                      {isPlaying ? (
                        <div style={{textAlign: 'center'}}>
                          <div style={{fontSize: '3rem', marginBottom: '1rem'}}>🚀</div>
                          <h3 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>
                            Demo Environment Loading...
                          </h3>
                          <p style={{color: '#666'}}>
                            The interactive demo would load here in production
                          </p>
                        </div>
                      ) : (
                        <div style={{textAlign: 'center'}}>
                          <div style={{fontSize: '3rem', marginBottom: '1rem'}}>💻</div>
                          <h3 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>
                            Ready to Launch
                          </h3>
                          <p style={{color: '#666'}}>
                            Click "Launch Demo" to start the interactive environment
                          </p>
                        </div>
                      )}
                    </div>
                  </div>
                )
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* Code Examples */}
      <section style={{padding: '4rem 0', background: '#fafafa'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{fontSize: '2rem', marginBottom: '3rem', textAlign: 'center', color: '#1a1a1a'}}>
            Quick Start Code
          </h2>

          <div style={{display: 'flex', gap: '1rem', marginBottom: '2rem', justifyContent: 'center'}}>
            {Object.keys(sampleCode).map(lang => (
              <button
                key={lang}
                onClick={() => setSelectedLanguage(lang)}
                style={{
                  padding: '0.75rem 1.5rem',
                  background: selectedLanguage === lang ? '#1a1a1a' : 'white',
                  color: selectedLanguage === lang ? 'white' : '#1a1a1a',
                  border: '2px solid #1a1a1a',
                  borderRadius: '8px',
                  cursor: 'pointer',
                  textTransform: 'capitalize',
                  fontWeight: '600'
                }}
              >
                {lang === 'curl' ? 'cURL' : lang}
              </button>
            ))}
          </div>

          <div style={{
            padding: '2rem',
            background: '#1a1a1a',
            borderRadius: '12px',
            overflow: 'auto'
          }}>
            <pre style={{
              margin: 0,
              color: '#f5f5f5',
              fontSize: '0.875rem',
              lineHeight: '1.6'
            }}>
              <code>{sampleCode[selectedLanguage]}</code>
            </pre>
          </div>

          <div style={{
            display: 'flex',
            justifyContent: 'center',
            gap: '1rem',
            marginTop: '2rem'
          }}>
            <button style={{
              padding: '0.75rem 1.5rem',
              background: '#1a1a1a',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              cursor: 'pointer',
              fontWeight: '600'
            }}>
              View Full Documentation →
            </button>
            <button style={{
              padding: '0.75rem 1.5rem',
              background: 'white',
              color: '#1a1a1a',
              border: '2px solid #1a1a1a',
              borderRadius: '8px',
              cursor: 'pointer',
              fontWeight: '600'
            }}>
              Download SDK
            </button>
          </div>
        </div>
      </section>

      {/* Templates */}
      <section style={{padding: '4rem 0', background: 'white'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{fontSize: '2rem', marginBottom: '1rem', textAlign: 'center', color: '#1a1a1a'}}>
            Industry Templates
          </h2>
          <p style={{textAlign: 'center', color: '#666', marginBottom: '3rem'}}>
            Start with pre-configured templates optimized for your industry
          </p>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
            gap: '1rem'
          }}>
            {templates.map(template => (
              <button
                key={template.id}
                onClick={() => setSelectedTemplate(template.id)}
                style={{
                  padding: '1.5rem',
                  background: selectedTemplate === template.id ? '#1a1a1a' : 'white',
                  color: selectedTemplate === template.id ? 'white' : '#1a1a1a',
                  border: '2px solid',
                  borderColor: selectedTemplate === template.id ? '#1a1a1a' : '#e5e5e7',
                  borderRadius: '12px',
                  cursor: 'pointer',
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  gap: '0.5rem'
                }}
              >
                <div style={{fontSize: '2rem'}}>{template.icon}</div>
                <div style={{fontWeight: '600'}}>{template.name}</div>
              </button>
            ))}
          </div>

          {selectedTemplate && (
            <div style={{
              marginTop: '2rem',
              padding: '1.5rem',
              background: '#f5f5f5',
              borderRadius: '12px',
              textAlign: 'center'
            }}>
              <p style={{marginBottom: '1rem', color: '#666'}}>
                Template selected: <strong>{templates.find(t => t.id === selectedTemplate)?.name}</strong>
              </p>
              <button style={{
                padding: '0.75rem 2rem',
                background: '#1a1a1a',
                color: 'white',
                border: 'none',
                borderRadius: '8px',
                cursor: 'pointer',
                fontWeight: '600'
              }}>
                Load Template in Sandbox →
              </button>
            </div>
          )}
        </div>
      </section>

      {/* CTA Section */}
      <section className={styles.ctaSection} style={{background: '#1a1a1a', color: 'white'}}>
        <h2>Ready for Production?</h2>
        <p style={{opacity: 0.9}}>Take your sandbox experiments to the next level</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary} style={{background: 'white', color: '#1a1a1a'}}>
            Get Production Access →
          </button>
          <button className={styles.ctaSecondary} style={{border: '2px solid white', color: 'white'}}>
            Schedule Demo
          </button>
        </div>
      </section>
    </div>
  );
}