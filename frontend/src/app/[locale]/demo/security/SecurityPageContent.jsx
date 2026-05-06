'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function SecurityPageContent() {
  const t = useTranslations('SecurityPage');
  const [activeTab, setActiveTab] = useState('compliance');

  const complianceItems = [
    {
      name: 'GDPR',
      status: 'Compliant',
      description: 'General Data Protection Regulation (EU)',
      features: [
        'Right to erasure implementation',
        'Data portability tools',
        'Consent management system',
        'Privacy by design architecture'
      ]
    },
    {
      name: 'CCPA',
      status: 'Compliant',
      description: 'California Consumer Privacy Act',
      features: [
        'Consumer rights management',
        'Opt-out mechanisms',
        'Data sale prevention',
        'Privacy policy compliance'
      ]
    },
    {
      name: 'PCI DSS',
      status: 'Level 1',
      description: 'Payment Card Industry Data Security Standard',
      features: [
        'Secure payment processing',
        'Tokenization of card data',
        'Regular security audits',
        'Encrypted transmission'
      ]
    },
    {
      name: 'SOC 2 Type II',
      status: 'Certified',
      description: 'Service Organization Control 2',
      features: [
        'Security controls audit',
        'Availability monitoring',
        'Processing integrity',
        'Confidentiality measures'
      ]
    },
    {
      name: 'ISO 27001',
      status: 'Certified',
      description: 'Information Security Management',
      features: [
        'Risk management framework',
        'Security controls',
        'Continuous improvement',
        'Third-party validation'
      ]
    },
    {
      name: 'HIPAA',
      status: 'Available',
      description: 'Health Insurance Portability and Accountability Act',
      features: [
        'PHI protection',
        'Access controls',
        'Audit logging',
        'Business Associate Agreement'
      ]
    }
  ];

  const securityFeatures = [
    {
      category: 'Data Protection',
      icon: '🔐',
      features: [
        {
          name: 'Encryption at Rest',
          description: 'AES-256 encryption for all stored data',
          details: 'Industry-standard encryption with regular key rotation'
        },
        {
          name: 'Encryption in Transit',
          description: 'TLS 1.3 for all data transmission',
          details: 'End-to-end encryption with perfect forward secrecy'
        },
        {
          name: 'Field-Level Encryption',
          description: 'Additional encryption for sensitive fields',
          details: 'PII and payment data receive extra protection layers'
        },
        {
          name: 'Data Residency',
          description: 'Choose where your data is stored',
          details: 'Regional data centers in EU, US, APAC'
        }
      ]
    },
    {
      category: 'Access Control',
      icon: '👤',
      features: [
        {
          name: 'Multi-Factor Authentication',
          description: 'Required for all administrative access',
          details: 'Support for TOTP, SMS, and hardware keys'
        },
        {
          name: 'Role-Based Access Control',
          description: 'Granular permission management',
          details: 'Custom roles with least-privilege principle'
        },
        {
          name: 'Single Sign-On',
          description: 'Enterprise SSO integration',
          details: 'SAML 2.0, OAuth 2.0, OpenID Connect'
        },
        {
          name: 'Session Management',
          description: 'Secure session handling',
          details: 'Automatic timeout, concurrent session limits'
        }
      ]
    },
    {
      category: 'Infrastructure Security',
      icon: '🏗️',
      features: [
        {
          name: 'DDoS Protection',
          description: 'Multi-layer DDoS mitigation',
          details: 'Cloudflare Enterprise with automatic scaling'
        },
        {
          name: 'Web Application Firewall',
          description: 'Advanced threat protection',
          details: 'OWASP Top 10 protection, custom rules'
        },
        {
          name: 'Network Isolation',
          description: 'Micro-segmentation architecture',
          details: 'VPC isolation, private subnets, security groups'
        },
        {
          name: 'Container Security',
          description: 'Hardened container images',
          details: 'Regular vulnerability scanning, minimal attack surface'
        }
      ]
    },
    {
      category: 'Monitoring & Compliance',
      icon: '📊',
      features: [
        {
          name: 'Security Monitoring',
          description: '24/7 threat detection',
          details: 'SIEM integration, anomaly detection, alerting'
        },
        {
          name: 'Audit Logging',
          description: 'Comprehensive activity logs',
          details: 'Immutable logs, long-term retention, search capabilities'
        },
        {
          name: 'Vulnerability Management',
          description: 'Continuous security scanning',
          details: 'Automated patching, dependency updates, pen testing'
        },
        {
          name: 'Incident Response',
          description: 'Defined response procedures',
          details: '1-hour response time, dedicated security team'
        }
      ]
    }
  ];

  const dataPrivacy = {
    principles: [
      {
        title: 'Data Minimization',
        description: 'We collect only the data necessary for platform operation'
      },
      {
        title: 'Purpose Limitation',
        description: 'Data is used only for stated purposes with explicit consent'
      },
      {
        title: 'Transparency',
        description: 'Clear documentation of all data processing activities'
      },
      {
        title: 'User Control',
        description: 'Complete control over personal data with export/delete options'
      }
    ],
    rights: [
      'Right to access your data',
      'Right to rectification',
      'Right to erasure (Right to be forgotten)',
      'Right to data portability',
      'Right to object to processing',
      'Right to restrict processing',
      'Rights related to automated decision-making'
    ]
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Security & Compliance
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/security" style={{color: '#1a1a1a', fontWeight: 700}}>Security</Link>
            <Link href="/demo/pricing">Pricing</Link>
            <Link href="/demo/features">Features</Link>
            <Link href="/demo/resources">Resources</Link>
            <button className={styles.navCta} style={{background: '#1a1a1a', color: 'white'}}>
              Request Security Audit
            </button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero} style={{background: 'linear-gradient(135deg, #fafafa 0%, #f5f5f5 100%)'}}>
        <div className={styles.heroContent}>
          <div className={styles.heroBadge} style={{background: '#f0f0f0', color: '#666'}}>
            Enterprise-Grade Security • Global Compliance • Zero Trust Architecture
          </div>
          
          <h1 className={styles.heroTitle}>
            <span style={{color: '#1a1a1a'}}>
              Security Is Not a Feature. It's Our Foundation.
            </span>
          </h1>
          
          <p className={styles.heroSubtitle} style={{color: '#666'}}>
            Built from the ground up with security-first principles. 
            Compliant with global regulations. Trusted by enterprises handling 
            billions in transactions. Your data, your control, our responsibility.
          </p>

          <div className={styles.heroCta}>
            <button className={styles.primaryBtn} style={{background: '#1a1a1a', color: 'white'}}>
              Download Security Whitepaper →
            </button>
            <button className={styles.ghostBtn} style={{border: '2px solid #1a1a1a', color: '#1a1a1a'}}>
              View Certifications
            </button>
          </div>
        </div>
      </section>

      {/* Trust Indicators */}
      <section style={{padding: '3rem 0', background: 'white', borderBottom: '1px solid #e5e5e7'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
            gap: '2rem',
            textAlign: 'center'
          }}>
            <div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#1a1a1a'}}>99.99%</div>
              <div style={{color: '#666', fontSize: '0.875rem'}}>Uptime SLA</div>
            </div>
            <div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#1a1a1a'}}>SOC 2</div>
              <div style={{color: '#666', fontSize: '0.875rem'}}>Type II Certified</div>
            </div>
            <div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#1a1a1a'}}>ISO 27001</div>
              <div style={{color: '#666', fontSize: '0.875rem'}}>Certified</div>
            </div>
            <div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#1a1a1a'}}>24/7</div>
              <div style={{color: '#666', fontSize: '0.875rem'}}>Security Monitoring</div>
            </div>
            <div>
              <div style={{fontSize: '2rem', fontWeight: '700', color: '#1a1a1a'}}>Zero</div>
              <div style={{color: '#666', fontSize: '0.875rem'}}>Data Breaches</div>
            </div>
          </div>
        </div>
      </section>

      {/* Tab Navigation */}
      <section style={{padding: '2rem 0', background: '#fafafa'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{display: 'flex', gap: '2rem', borderBottom: '2px solid #e5e5e7'}}>
            {['compliance', 'security', 'privacy', 'architecture'].map(tab => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                style={{
                  padding: '1rem 2rem',
                  background: 'none',
                  border: 'none',
                  borderBottom: activeTab === tab ? '2px solid #1a1a1a' : '2px solid transparent',
                  marginBottom: '-2px',
                  fontSize: '1rem',
                  fontWeight: activeTab === tab ? '600' : '400',
                  color: activeTab === tab ? '#1a1a1a' : '#666',
                  cursor: 'pointer',
                  textTransform: 'capitalize'
                }}
              >
                {tab}
              </button>
            ))}
          </div>
        </div>
      </section>

      {/* Compliance Tab */}
      {activeTab === 'compliance' && (
        <section style={{padding: '4rem 0', background: 'white'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2rem', marginBottom: '3rem', color: '#1a1a1a'}}>
              Global Compliance Standards
            </h2>

            <div style={{
              display: 'grid',
              gridTemplateColumns: 'repeat(auto-fit, minmax(350px, 1fr))',
              gap: '2rem'
            }}>
              {complianceItems.map((item, idx) => (
                <div key={idx} style={{
                  padding: '2rem',
                  background: '#fafafa',
                  borderRadius: '12px',
                  border: '1px solid #e5e5e7'
                }}>
                  <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '1rem'}}>
                    <h3 style={{fontSize: '1.5rem', color: '#1a1a1a'}}>{item.name}</h3>
                    <span style={{
                      padding: '0.25rem 0.75rem',
                      background: '#e8f5e9',
                      color: '#2e7d32',
                      borderRadius: '20px',
                      fontSize: '0.75rem',
                      fontWeight: '600'
                    }}>
                      {item.status}
                    </span>
                  </div>
                  <p style={{color: '#666', marginBottom: '1.5rem'}}>
                    {item.description}
                  </p>
                  <ul style={{margin: 0, padding: '0 0 0 1.25rem'}}>
                    {item.features.map((feature, i) => (
                      <li key={i} style={{
                        marginBottom: '0.5rem',
                        color: '#666',
                        fontSize: '0.875rem'
                      }}>
                        {feature}
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
            </div>
          </div>
        </section>
      )}

      {/* Security Tab */}
      {activeTab === 'security' && (
        <section style={{padding: '4rem 0', background: 'white'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2rem', marginBottom: '3rem', color: '#1a1a1a'}}>
              Security Features
            </h2>

            {securityFeatures.map((category, idx) => (
              <div key={idx} style={{marginBottom: '3rem'}}>
                <h3 style={{
                  fontSize: '1.5rem',
                  marginBottom: '2rem',
                  color: '#1a1a1a',
                  display: 'flex',
                  alignItems: 'center',
                  gap: '1rem'
                }}>
                  <span style={{fontSize: '2rem'}}>{category.icon}</span>
                  {category.category}
                </h3>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
                  gap: '1.5rem'
                }}>
                  {category.features.map((feature, i) => (
                    <div key={i} style={{
                      padding: '1.5rem',
                      background: '#f5f5f5',
                      borderRadius: '8px'
                    }}>
                      <h4 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>
                        {feature.name}
                      </h4>
                      <p style={{fontSize: '0.875rem', color: '#666', marginBottom: '0.5rem'}}>
                        {feature.description}
                      </p>
                      <p style={{fontSize: '0.8125rem', color: '#999'}}>
                        {feature.details}
                      </p>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </section>
      )}

      {/* Privacy Tab */}
      {activeTab === 'privacy' && (
        <section style={{padding: '4rem 0', background: 'white'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2rem', marginBottom: '3rem', color: '#1a1a1a'}}>
              Data Privacy & Protection
            </h2>

            <div style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              gap: '3rem'
            }}>
              <div>
                <h3 style={{marginBottom: '2rem', color: '#1a1a1a'}}>Privacy Principles</h3>
                {dataPrivacy.principles.map((principle, idx) => (
                  <div key={idx} style={{
                    marginBottom: '1.5rem',
                    padding: '1.5rem',
                    background: '#f5f5f5',
                    borderRadius: '8px'
                  }}>
                    <h4 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>
                      {principle.title}
                    </h4>
                    <p style={{color: '#666', margin: 0, fontSize: '0.875rem'}}>
                      {principle.description}
                    </p>
                  </div>
                ))}
              </div>

              <div>
                <h3 style={{marginBottom: '2rem', color: '#1a1a1a'}}>Your Rights</h3>
                <div style={{
                  padding: '1.5rem',
                  background: '#f5f5f5',
                  borderRadius: '8px'
                }}>
                  <ul style={{margin: 0, padding: '0 0 0 1.25rem'}}>
                    {dataPrivacy.rights.map((right, idx) => (
                      <li key={idx} style={{
                        marginBottom: '1rem',
                        color: '#666'
                      }}>
                        {right}
                      </li>
                    ))}
                  </ul>
                </div>

                <div style={{
                  marginTop: '2rem',
                  padding: '1.5rem',
                  background: '#e8f5e9',
                  borderRadius: '8px'
                }}>
                  <h4 style={{marginBottom: '1rem', color: '#2e7d32'}}>
                    Data Ownership Guarantee
                  </h4>
                  <p style={{color: '#666', margin: 0, fontSize: '0.875rem'}}>
                    You own 100% of your data. We are merely processors acting on your behalf. 
                    Full data export available at any time. No vendor lock-in.
                  </p>
                </div>
              </div>
            </div>
          </div>
        </section>
      )}

      {/* Architecture Tab */}
      {activeTab === 'architecture' && (
        <section style={{padding: '4rem 0', background: 'white'}}>
          <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
            <h2 style={{fontSize: '2rem', marginBottom: '3rem', color: '#1a1a1a'}}>
              Security Architecture
            </h2>

            <div style={{
              padding: '2rem',
              background: '#f5f5f5',
              borderRadius: '12px',
              marginBottom: '3rem'
            }}>
              <h3 style={{marginBottom: '1.5rem', color: '#1a1a1a'}}>Zero Trust Model</h3>
              <p style={{color: '#666', marginBottom: '2rem'}}>
                Our platform implements a comprehensive zero-trust security model where no user, 
                device, or network is trusted by default, regardless of location.
              </p>

              <div style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
                gap: '1.5rem'
              }}>
                {[
                  { layer: 'Network Layer', description: 'Micro-segmentation, encrypted tunnels' },
                  { layer: 'Identity Layer', description: 'MFA, continuous verification' },
                  { layer: 'Device Layer', description: 'Device trust scores, compliance checks' },
                  { layer: 'Application Layer', description: 'Least privilege, just-in-time access' },
                  { layer: 'Data Layer', description: 'Classification, encryption, DLP' },
                  { layer: 'Visibility Layer', description: 'Continuous monitoring, SIEM integration' }
                ].map((item, idx) => (
                  <div key={idx} style={{
                    padding: '1rem',
                    background: 'white',
                    borderRadius: '8px'
                  }}>
                    <strong style={{color: '#1a1a1a'}}>{item.layer}</strong>
                    <p style={{fontSize: '0.875rem', color: '#666', margin: '0.5rem 0 0'}}>
                      {item.description}
                    </p>
                  </div>
                ))}
              </div>
            </div>

            <div style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              gap: '2rem'
            }}>
              <div style={{
                padding: '2rem',
                background: '#f5f5f5',
                borderRadius: '12px'
              }}>
                <h3 style={{marginBottom: '1.5rem', color: '#1a1a1a'}}>Defense in Depth</h3>
                <ul style={{margin: 0, padding: '0 0 0 1.25rem'}}>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Perimeter security with WAF and DDoS protection
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Network segmentation and isolation
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Application security with SAST/DAST
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Data security with encryption and DLP
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Endpoint protection and EDR
                  </li>
                  <li style={{color: '#666'}}>
                    Security operations center (SOC)
                  </li>
                </ul>
              </div>

              <div style={{
                padding: '2rem',
                background: '#f5f5f5',
                borderRadius: '12px'
              }}>
                <h3 style={{marginBottom: '1.5rem', color: '#1a1a1a'}}>Incident Response</h3>
                <ul style={{margin: 0, padding: '0 0 0 1.25rem'}}>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    24/7 security operations center
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    1-hour response time for critical incidents
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Automated threat containment
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Forensic analysis capabilities
                  </li>
                  <li style={{marginBottom: '0.75rem', color: '#666'}}>
                    Regular incident response drills
                  </li>
                  <li style={{color: '#666'}}>
                    Transparent incident communication
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </section>
      )}

      {/* Audit Reports */}
      <section style={{padding: '4rem 0', background: '#fafafa'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{fontSize: '2rem', marginBottom: '3rem', textAlign: 'center', color: '#1a1a1a'}}>
            Security Audits & Reports
          </h2>

          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
            gap: '2rem'
          }}>
            {[
              { type: 'Penetration Testing', frequency: 'Quarterly', lastCompleted: 'October 2024' },
              { type: 'Vulnerability Assessment', frequency: 'Monthly', lastCompleted: 'November 2024' },
              { type: 'SOC 2 Audit', frequency: 'Annual', lastCompleted: 'September 2024' },
              { type: 'ISO 27001 Audit', frequency: 'Annual', lastCompleted: 'August 2024' },
              { type: 'PCI DSS Assessment', frequency: 'Annual', lastCompleted: 'July 2024' },
              { type: 'Code Security Review', frequency: 'Continuous', lastCompleted: 'Daily' }
            ].map((audit, idx) => (
              <div key={idx} style={{
                padding: '1.5rem',
                background: 'white',
                borderRadius: '8px',
                border: '1px solid #e5e5e7'
              }}>
                <h4 style={{marginBottom: '1rem', color: '#1a1a1a'}}>{audit.type}</h4>
                <div style={{marginBottom: '0.5rem', fontSize: '0.875rem'}}>
                  <span style={{color: '#666'}}>Frequency:</span>{' '}
                  <strong>{audit.frequency}</strong>
                </div>
                <div style={{fontSize: '0.875rem'}}>
                  <span style={{color: '#666'}}>Last Completed:</span>{' '}
                  <strong>{audit.lastCompleted}</strong>
                </div>
              </div>
            ))}
          </div>

          <div style={{textAlign: 'center', marginTop: '3rem'}}>
            <button style={{
              padding: '1rem 2rem',
              background: '#1a1a1a',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              fontSize: '1rem',
              fontWeight: '600',
              cursor: 'pointer'
            }}>
              Request Full Audit Reports →
            </button>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className={styles.ctaSection} style={{background: '#1a1a1a', color: 'white'}}>
        <h2>Security Questions?</h2>
        <p style={{opacity: 0.9}}>Our security team is ready to discuss your specific requirements</p>
        <div className={styles.ctaButtons}>
          <button className={styles.ctaPrimary} style={{background: 'white', color: '#1a1a1a'}}>
            Schedule Security Review →
          </button>
          <button className={styles.ctaSecondary} style={{border: '2px solid white', color: 'white'}}>
            Download Security Docs
          </button>
        </div>
      </section>
    </div>
  );
}