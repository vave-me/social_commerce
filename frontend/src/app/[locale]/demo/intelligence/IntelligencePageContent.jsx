'use client';

import React from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function IntelligencePageContent() {
  const t = useTranslations('DemoPage');

  const aiTrilogy = [
    {
      title: "AI Assistant",
      tagline: "Your marketplace co-pilot",
      description: "Natural language interface for complex marketplace operations",
      metrics: { value: "10x", label: "Productivity boost" },
      capabilities: [
        "Execute marketplace commands via chat",
        "Multi-language support (50+ languages)",
        "Context-aware suggestions",
        "Role-based access control"
      ],
      useCases: [
        "Create bulk product listings from images",
        "Manage vendor relationships",
        "Analyze sales patterns",
        "Generate marketing content"
      ]
    },
    {
      title: "AI Scheduler",
      tagline: "24/7 autonomous task execution",
      description: "Set it and forget it - AI that works while you sleep",
      metrics: { value: "24/7", label: "Autonomous operation" },
      capabilities: [
        "Cron-like scheduling with natural language",
        "Complex workflow automation",
        "Conditional execution based on metrics",
        "Multi-step task orchestration"
      ],
      useCases: [
        "Weekly sales analysis and reporting",
        "Automated inventory optimization",
        "Dynamic pricing adjustments",
        "Campaign performance monitoring"
      ]
    },
    {
      title: "AI Manager",
      tagline: "Self-healing, self-optimizing platform",
      description: "Autonomous system that responds to events and optimizes operations",
      metrics: { value: "90%", label: "Issue auto-resolution" },
      capabilities: [
        "Event-driven autonomous actions",
        "Predictive issue prevention",
        "Resource optimization",
        "Pattern detection and response"
      ],
      useCases: [
        "Fraud detection and prevention",
        "Traffic spike management",
        "Quality control automation",
        "Customer service escalation"
      ]
    }
  ];

  const aiCapabilities = [
    {
      feature: "Image to Listing",
      impact: "1000x faster",
      description: "Upload images, get complete product listings with SEO-optimized descriptions"
    },
    {
      feature: "Voice Commerce",
      impact: "35% AOV increase",
      description: "Natural voice ordering and customer service"
    },
    {
      feature: "Predictive Analytics",
      impact: "25% revenue boost",
      description: "Demand forecasting and inventory optimization"
    },
    {
      feature: "Personalization Engine",
      impact: "3x conversion rate",
      description: "Individual user experiences at scale"
    }
  ];

  const aiProviders = [
    { name: "OpenAI GPT-4", purpose: "Complex reasoning and content generation" },
    { name: "Anthropic Claude", purpose: "Safe, helpful task execution" },
    { name: "DeepSeek", purpose: "Cost-effective bulk operations" },
    { name: "Custom Models", purpose: "Domain-specific optimizations" }
  ];

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            NextGen Platform
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/commerce">Commerce</Link>
            <Link href="/demo/social">Social</Link>
            <Link href="/demo/infrastructure">Infrastructure</Link>
            <Link href="/demo/intelligence" style={{color: '#000', fontWeight: 700}}>AI</Link>
            <Link href="/demo/verticals">Verticals</Link>
            <button className={styles.navCta}>Get Started</button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge}>
            AI Intelligence Suite
          </div>
          
          <h1 className={styles.heroTitle}>
            <span className={styles.heroGradient}>
              The AI Trilogy: Assistant, Scheduler, Manager
            </span>
          </h1>
          
          <p className={styles.heroSubtitle}>
            Three AI agents working in harmony. Natural language control, 24/7 automation, 
            and self-optimizing operations. This is the future of marketplace management.
          </p>

          <div className={styles.heroCta}>
            <button className={styles.primaryBtn}>
              Activate AI Suite →
            </button>
            <button className={styles.ghostBtn}>
              Watch Demo
            </button>
          </div>

          <div className={styles.heroMetrics}>
            <div className={styles.metric}>
              <div className={styles.metricValue}>10x</div>
              <div className={styles.metricLabel}>Productivity</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>24/7</div>
              <div className={styles.metricLabel}>Automation</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>90%</div>
              <div className={styles.metricLabel}>Auto-resolution</div>
            </div>
            <div className={styles.metric}>
              <div className={styles.metricValue}>35%</div>
              <div className={styles.metricLabel}>Revenue Increase</div>
            </div>
          </div>
        </div>
      </section>

      {/* AI Trilogy Detailed */}
      <section className={styles.capabilities}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>The AI Trilogy</span>
          <h2>Three Agents, Infinite Possibilities</h2>
          <p>Each agent specializes in different aspects of platform intelligence</p>
        </div>

        <div style={{
          display: 'grid',
          gap: '3rem',
          maxWidth: '1440px',
          margin: '3rem auto 0',
          padding: '0 3rem'
        }}>
          {aiTrilogy.map((agent, index) => (
            <div key={index} style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              gap: '3rem',
              padding: '3rem',
              background: index === 1 ? 'linear-gradient(135deg, #fafafa 0%, #f5f5f5 100%)' : '#fff',
              borderRadius: '24px',
              border: '2px solid #f0f0f0'
            }}>
              <div>
                <h3 style={{fontSize: '2rem', marginBottom: '0.5rem'}}>{agent.title}</h3>
                <p style={{
                  fontSize: '1.25rem',
                  color: '#000',
                  fontWeight: '600',
                  marginBottom: '1rem'
                }}>{agent.tagline}</p>
                <p style={{color: '#666', marginBottom: '2rem'}}>{agent.description}</p>
                
                <div style={{marginBottom: '2rem'}}>
                  <span style={{
                    fontSize: '2.5rem',
                    fontWeight: '800',
                    background: 'linear-gradient(135deg, #000 0%, #444 100%)',
                    WebkitBackgroundClip: 'text',
                    WebkitTextFillColor: 'transparent',
                    backgroundClip: 'text'
                  }}>{agent.metrics.value}</span>
                  <span style={{
                    display: 'block',
                    fontSize: '0.875rem',
                    color: '#666',
                    marginTop: '0.25rem'
                  }}>{agent.metrics.label}</span>
                </div>

                <h4 style={{fontSize: '1.125rem', marginBottom: '1rem'}}>Core Capabilities</h4>
                <ul style={{listStyle: 'none', padding: 0}}>
                  {agent.capabilities.map((cap, idx) => (
                    <li key={idx} style={{
                      padding: '0.5rem 0',
                      color: '#444',
                      display: 'flex',
                      alignItems: 'flex-start'
                    }}>
                      <span style={{marginRight: '0.75rem', color: '#000'}}>✓</span>
                      {cap}
                    </li>
                  ))}
                </ul>
              </div>

              <div>
                <h4 style={{fontSize: '1.125rem', marginBottom: '1.5rem'}}>Real-World Use Cases</h4>
                <div style={{display: 'grid', gap: '1rem'}}>
                  {agent.useCases.map((useCase, idx) => (
                    <div key={idx} style={{
                      padding: '1rem',
                      background: '#f8f8f8',
                      borderRadius: '8px',
                      borderLeft: '3px solid #000'
                    }}>
                      <p style={{fontSize: '0.9375rem', color: '#333'}}>{useCase}</p>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* AI Features Grid */}
      <section className={styles.machSection}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>AI Capabilities</span>
          <h2>Transformative AI Features</h2>
          <p>Practical AI that delivers measurable business impact</p>
        </div>
        
        <div className={styles.machGrid}>
          {aiCapabilities.map((cap, index) => (
            <div key={index} className={styles.machCard}>
              <h3 style={{fontSize: '1.25rem', marginBottom: '0.5rem'}}>{cap.feature}</h3>
              <div className={styles.machMetric}>{cap.impact}</div>
              <p style={{
                marginTop: '1rem',
                fontSize: '0.9375rem',
                color: '#666',
                lineHeight: '1.5'
              }}>{cap.description}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Integration & Providers */}
      <section className={styles.aiSection}>
        <div className={styles.aiContent}>
          <div className={styles.aiText}>
            <h2>Multi-Provider AI Infrastructure</h2>
            <p>Best-in-class AI models with automatic fallback and cost optimization</p>
            <button className={styles.aiCta}>Configure AI Providers</button>
          </div>

          <div className={styles.aiFeatures}>
            {aiProviders.map((provider, index) => (
              <div key={index} className={styles.aiFeature}>
                <h4>{provider.name}</h4>
                <p>{provider.purpose}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Real Examples */}
      <section className={styles.comparison}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>Real Examples</span>
          <h2>AI in Action</h2>
          <p>See how our AI trilogy transforms daily operations</p>
        </div>

        <div className={styles.comparisonTable}>
          <table>
            <thead>
              <tr>
                <th>Scenario</th>
                <th className={styles.highlight}>AI Solution</th>
                <th>Business Impact</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td>"Upload 1000 products from Excel"</td>
                <td className={styles.highlight}>Assistant parses, validates, and creates listings</td>
                <td>8 hours → 5 minutes</td>
              </tr>
              <tr>
                <td>"Every Friday, analyze top sellers"</td>
                <td className={styles.highlight}>Scheduler runs weekly analysis automatically</td>
                <td>Manual task eliminated</td>
              </tr>
              <tr>
                <td>"Traffic spike detected"</td>
                <td className={styles.highlight}>Manager auto-scales infrastructure</td>
                <td>Zero downtime</td>
              </tr>
              <tr>
                <td>"Create campaign for slow movers"</td>
                <td className={styles.highlight}>Assistant generates targeted promotions</td>
                <td>25% inventory reduction</td>
              </tr>
              <tr>
                <td>"Monitor competitor prices"</td>
                <td className={styles.highlight}>Scheduler checks and adjusts daily</td>
                <td>Stay competitive 24/7</td>
              </tr>
              <tr>
                <td>"Fraud pattern detected"</td>
                <td className={styles.highlight}>Manager blocks and alerts immediately</td>
                <td>99% fraud prevention</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      {/* ROI Section */}
      <section className={styles.roiSection}>
        <div className={styles.sectionHeader}>
          <span className={styles.badge}>ROI Calculator</span>
          <h2>AI Investment Returns</h2>
          <p>Calculate your potential savings and revenue increase</p>
        </div>

        <div style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
          gap: '2rem',
          maxWidth: '1200px',
          margin: '3rem auto 0'
        }}>
          <div style={{
            background: '#fff',
            padding: '2rem',
            borderRadius: '12px',
            textAlign: 'center',
            boxShadow: '0 2px 12px rgba(0, 0, 0, 0.06)'
          }}>
            <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#666'}}>Time Saved</h3>
            <div style={{
              fontSize: '3rem',
              fontWeight: '800',
              background: 'linear-gradient(135deg, #000 0%, #444 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              backgroundClip: 'text'
            }}>40hrs/week</div>
            <p style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
              Per team member
            </p>
          </div>

          <div style={{
            background: '#fff',
            padding: '2rem',
            borderRadius: '12px',
            textAlign: 'center',
            boxShadow: '0 2px 12px rgba(0, 0, 0, 0.06)'
          }}>
            <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#666'}}>Revenue Increase</h3>
            <div style={{
              fontSize: '3rem',
              fontWeight: '800',
              background: 'linear-gradient(135deg, #000 0%, #444 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              backgroundClip: 'text'
            }}>+35%</div>
            <p style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
              Through optimization
            </p>
          </div>

          <div style={{
            background: '#fff',
            padding: '2rem',
            borderRadius: '12px',
            textAlign: 'center',
            boxShadow: '0 2px 12px rgba(0, 0, 0, 0.06)'
          }}>
            <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#666'}}>Cost Reduction</h3>
            <div style={{
              fontSize: '3rem',
              fontWeight: '800',
              background: 'linear-gradient(135deg, #000 0%, #444 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              backgroundClip: 'text'
            }}>-60%</div>
            <p style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
              Operational costs
            </p>
          </div>

          <div style={{
            background: '#fff',
            padding: '2rem',
            borderRadius: '12px',
            textAlign: 'center',
            boxShadow: '0 2px 12px rgba(0, 0, 0, 0.06)'
          }}>
            <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#666'}}>ROI Period</h3>
            <div style={{
              fontSize: '3rem',
              fontWeight: '800',
              background: 'linear-gradient(135deg, #000 0%, #444 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              backgroundClip: 'text'
            }}>3 months</div>
            <p style={{fontSize: '0.875rem', color: '#666', marginTop: '0.5rem'}}>
              Full payback
            </p>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className={styles.ctaSection}>
        <h2>Ready for AI-Powered Commerce?</h2>
        <p>Join the AI revolution with our intelligent trilogy</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary}>
            Start AI Trial →
          </button>
          <button className={styles.ctaSecondary}>
            Book AI Workshop
          </button>
        </div>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <div className={styles.footerContent}>
          <div className={styles.footerBrand}>
            <h3>AI Intelligence Suite</h3>
            <p>Three AI agents working together to transform your marketplace operations</p>
          </div>
          <div className={styles.footerLinks}>
            <div>
              <h4>AI Agents</h4>
              <a href="#">Assistant API</a>
              <a href="#">Scheduler Docs</a>
              <a href="#">Manager Config</a>
            </div>
            <div>
              <h4>Resources</h4>
              <a href="#">Use Case Library</a>
              <a href="#">Best Practices</a>
              <a href="#">ROI Calculator</a>
            </div>
            <div>
              <h4>Support</h4>
              <a href="#">AI Training</a>
              <a href="#">Implementation</a>
              <a href="#">Custom Models</a>
            </div>
          </div>
        </div>
        <div className={styles.footerBottom}>
          <p>© 2024 NextGen Platform. AI that works while you sleep.</p>
        </div>
      </footer>
    </div>
  );
}