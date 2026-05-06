'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function LegalPageContent() {
  const t = useTranslations('LegalPage');
  const [activeSection, setActiveSection] = useState('terms');

  const sections = [
    { id: 'terms', name: 'Terms of Service', updated: 'January 15, 2025' },
    { id: 'privacy', name: 'Privacy Policy', updated: 'January 10, 2025' },
    { id: 'dpa', name: 'Data Processing Agreement', updated: 'December 20, 2024' },
    { id: 'sla', name: 'Service Level Agreement', updated: 'January 1, 2025' },
    { id: 'acceptable', name: 'Acceptable Use Policy', updated: 'November 15, 2024' },
    { id: 'cookies', name: 'Cookie Policy', updated: 'January 5, 2025' }
  ];

  const termsContent = {
    introduction: `These Terms of Service ("Terms") govern your use of the Ecosystem Platform services provided by Ecosystem Inc. ("we," "our," or "us"). By accessing or using our services, you agree to be bound by these Terms.`,
    sections: [
      {
        title: '1. Services Description',
        content: `We provide a comprehensive ecosystem platform that enables businesses to create and manage digital commerce experiences. Our services include platform implementation, hosting, maintenance, and ongoing support.`
      },
      {
        title: '2. Account Registration',
        content: `To access our services, you must create an account and provide accurate, complete, and current information. You are responsible for maintaining the confidentiality of your account credentials and for all activities under your account.`
      },
      {
        title: '3. Acceptable Use',
        content: `You agree to use our services only for lawful purposes and in accordance with these Terms. You shall not use our platform to engage in any activity that violates applicable laws, infringes on intellectual property rights, or harms others.`
      },
      {
        title: '4. Payment Terms',
        content: `Services are provided based on the pricing structure outlined in your service agreement. Implementation fees are due upon contract signing. Infrastructure costs are billed monthly. Revenue share of 2.5% is calculated and invoiced monthly based on gross merchandise value.`
      },
      {
        title: '5. Intellectual Property',
        content: `You retain all rights to your content and data. We retain all rights to our platform, technology, and any improvements or modifications. Neither party may use the other's intellectual property without express written consent.`
      },
      {
        title: '6. Data Ownership',
        content: `You own all data you input into the platform. We act solely as a data processor. You have the right to export your data at any time and to request deletion of your data upon termination of services.`
      },
      {
        title: '7. Warranties and Disclaimers',
        content: `We provide our services "as is" and make no warranties, express or implied, regarding the services' fitness for a particular purpose. We do not guarantee uninterrupted or error-free service.`
      },
      {
        title: '8. Limitation of Liability',
        content: `Our total liability for any claims arising from these Terms or your use of the services shall not exceed the amount you paid us in the twelve months preceding the claim.`
      },
      {
        title: '9. Termination',
        content: `Either party may terminate these Terms with 90 days written notice. Upon termination, we will provide you with a complete export of your data and a reasonable transition period.`
      },
      {
        title: '10. Governing Law',
        content: `These Terms are governed by the laws of the European Union and the Netherlands. Any disputes shall be resolved through binding arbitration in Amsterdam.`
      }
    ]
  };

  const privacyContent = {
    introduction: `This Privacy Policy explains how we collect, use, disclose, and safeguard your information when you use our Ecosystem Platform services.`,
    sections: [
      {
        title: 'Information We Collect',
        content: `We collect information you provide directly (account details, payment information), automatically collected information (usage data, device information), and information from third parties (payment processors, analytics providers).`
      },
      {
        title: 'How We Use Information',
        content: `We use collected information to provide and improve our services, process transactions, communicate with you, ensure security, comply with legal obligations, and analyze platform performance.`
      },
      {
        title: 'Data Sharing',
        content: `We do not sell your personal data. We share information only with service providers necessary for platform operation, when required by law, or with your explicit consent.`
      },
      {
        title: 'Data Security',
        content: `We implement industry-standard security measures including encryption, access controls, regular security audits, and compliance with ISO 27001 and SOC 2 Type II standards.`
      },
      {
        title: 'Your Rights',
        content: `Under GDPR, you have the right to access, rectify, erase, restrict processing, data portability, object to processing, and withdraw consent. Contact our Data Protection Officer to exercise these rights.`
      },
      {
        title: 'Data Retention',
        content: `We retain personal data only as long as necessary for the purposes outlined in this policy or as required by law. Account data is retained for the duration of your service agreement plus 7 years for tax purposes.`
      },
      {
        title: 'International Transfers',
        content: `Your data may be transferred to and processed in countries outside your residence. We ensure appropriate safeguards through Standard Contractual Clauses and adequacy decisions.`
      },
      {
        title: 'Contact Information',
        content: `For privacy-related questions, contact our Data Protection Officer at redacted-email@example.com or write to: Ecosystem Inc., Data Protection Office, Amsterdam, Netherlands.`
      }
    ]
  };

  const dpaContent = {
    introduction: `This Data Processing Agreement ("DPA") forms part of the Terms of Service between Ecosystem Inc. ("Processor") and the Customer ("Controller") and applies to the processing of personal data.`,
    sections: [
      {
        title: 'Processing of Personal Data',
        content: `We process personal data solely on your documented instructions, in compliance with applicable data protection laws, and only for the purpose of providing the agreed services.`
      },
      {
        title: 'Security Measures',
        content: `We implement appropriate technical and organizational measures to ensure a level of security appropriate to the risk, including encryption, pseudonymization, and regular testing of security measures.`
      },
      {
        title: 'Sub-processors',
        content: `We may engage sub-processors to assist in providing services. We maintain a list of approved sub-processors and will notify you of any changes, giving you the opportunity to object.`
      },
      {
        title: 'Data Subject Rights',
        content: `We will assist you in fulfilling your obligations to respond to data subject requests, including access, rectification, erasure, and portability requests.`
      },
      {
        title: 'Breach Notification',
        content: `We will notify you without undue delay, and no later than 72 hours, after becoming aware of a personal data breach affecting your data.`
      },
      {
        title: 'Audit Rights',
        content: `You have the right to audit our compliance with this DPA, either directly or through a third-party auditor, with reasonable notice and at your expense.`
      }
    ]
  };

  const slaContent = {
    introduction: `This Service Level Agreement ("SLA") defines the service levels we commit to providing for the Ecosystem Platform.`,
    sections: [
      {
        title: 'Uptime Commitment',
        content: `We guarantee 99.9% uptime for Production environments, measured monthly. Uptime excludes scheduled maintenance windows and force majeure events.`
      },
      {
        title: 'Support Response Times',
        content: `Critical issues (P1): 1 hour response, 4 hour resolution target. High priority (P2): 4 hour response, 24 hour resolution. Medium priority (P3): 24 hour response, 72 hour resolution. Low priority (P4): 48 hour response, best effort resolution.`
      },
      {
        title: 'Performance Guarantees',
        content: `API response time: 95% of requests under 200ms. Page load time: 95% of pages under 2 seconds. Database query performance: 99% of queries under 100ms.`
      },
      {
        title: 'Service Credits',
        content: `If we fail to meet the uptime commitment: 99.0-99.9%: 10% credit, 95.0-99.0%: 25% credit, Below 95.0%: 50% credit. Credits apply to the following month's infrastructure costs.`
      },
      {
        title: 'Maintenance Windows',
        content: `Scheduled maintenance: Monthly, 4-hour window, 7 days advance notice. Emergency maintenance: As needed, with maximum effort to provide advance notice.`
      }
    ]
  };

  const renderContent = () => {
    let content;
    switch(activeSection) {
      case 'terms':
        content = termsContent;
        break;
      case 'privacy':
        content = privacyContent;
        break;
      case 'dpa':
        content = dpaContent;
        break;
      case 'sla':
        content = slaContent;
        break;
      default:
        content = termsContent;
    }

    return (
      <div>
        <div style={{
          padding: '2.5rem',
          background: 'linear-gradient(135deg, #fafafa 0%, #f5f5f5 100%)',
          borderRadius: '16px',
          marginBottom: '3rem',
          border: '1px solid #e0e0e0',
          position: 'relative',
          overflow: 'hidden'
        }}>
          <div style={{
            position: 'absolute',
            top: 0,
            left: 0,
            right: 0,
            height: '4px',
            background: 'linear-gradient(90deg, #1a1a1a 0%, #4a4a4a 50%, #1a1a1a 100%)'
          }} />
          <p style={{fontSize: '1.25rem', lineHeight: '1.9', color: '#2a2a2a', fontWeight: '500'}}>
            {content.introduction}
          </p>
        </div>

        {content.sections.map((section, idx) => (
          <div key={idx} style={{
            marginBottom: '2.5rem',
            padding: '2rem',
            background: 'white',
            borderRadius: '12px',
            border: '1px solid #e5e5e7',
            transition: 'all 0.3s ease',
            cursor: 'default'
          }}
          onMouseEnter={(e) => {
            e.currentTarget.style.boxShadow = '0 8px 24px rgba(0,0,0,0.08)';
            e.currentTarget.style.transform = 'translateY(-2px)';
          }}
          onMouseLeave={(e) => {
            e.currentTarget.style.boxShadow = 'none';
            e.currentTarget.style.transform = 'translateY(0)';
          }}>
            <h3 style={{
              fontSize: '1.5rem',
              marginBottom: '1.25rem',
              color: '#0a0a0a',
              fontWeight: '700',
              display: 'flex',
              alignItems: 'center',
              gap: '1rem'
            }}>
              <span style={{
                width: '4px',
                height: '24px',
                background: '#1a1a1a',
                borderRadius: '2px'
              }} />
              {section.title}
            </h3>
            <p style={{
              lineHeight: '1.9',
              color: '#4a4a4a',
              fontSize: '1.0625rem'
            }}>
              {section.content}
            </p>
          </div>
        ))}
      </div>
    );
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Legal Center
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/legal" style={{color: '#1a1a1a', fontWeight: 700}}>Legal</Link>
            <Link href="/demo/security">Security</Link>
            <Link href="/demo/support">Support</Link>
            <button className={styles.navCta} style={{background: '#1a1a1a', color: 'white'}}>
              Contact Legal Team
            </button>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <section className={styles.hero} style={{background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)', padding: '5rem 0'}}>
        <div className={styles.heroContent}>
          <div style={{
            display: 'inline-block',
            padding: '0.5rem 1rem',
            background: 'rgba(255, 255, 255, 0.1)',
            borderRadius: '20px',
            marginBottom: '1.5rem',
            border: '1px solid rgba(255, 255, 255, 0.2)'
          }}>
            <span style={{color: 'white', fontSize: '0.875rem', fontWeight: '600'}}>LEGAL CENTER</span>
          </div>
          
          <h1 className={styles.heroTitle} style={{fontSize: '3.5rem', marginBottom: '1.5rem'}}>
            <span style={{
              background: 'linear-gradient(135deg, #ffffff 0%, #e0e0e0 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              fontWeight: '700'
            }}>
              Enterprise Legal Framework
            </span>
          </h1>
          
          <p className={styles.heroSubtitle} style={{
            color: '#b0b0b0',
            maxWidth: '800px',
            margin: '0 auto 2rem',
            fontSize: '1.25rem',
            lineHeight: '1.8'
          }}>
            Comprehensive legal documentation designed for transparency and compliance.
            Every agreement crafted with enterprise security and scalability in mind.
          </p>
          
          <div style={{
            display: 'flex',
            gap: '3rem',
            justifyContent: 'center',
            marginTop: '3rem'
          }}>
            <div style={{textAlign: 'center'}}>
              <div style={{fontSize: '2rem', fontWeight: '700', color: 'white'}}>GDPR</div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a'}}>Compliant</div>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{fontSize: '2rem', fontWeight: '700', color: 'white'}}>ISO 27001</div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a'}}>Certified</div>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{fontSize: '2rem', fontWeight: '700', color: 'white'}}>SOC 2</div>
              <div style={{fontSize: '0.875rem', color: '#8a8a8a'}}>Type II</div>
            </div>
          </div>
        </div>
      </section>

      {/* Main Content */}
      <section style={{padding: '4rem 0', background: 'white'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{display: 'flex', gap: '3rem'}}>
            {/* Sidebar */}
            <aside style={{width: '300px'}}>
              <div style={{
                position: 'sticky',
                top: '2rem'
              }}>
                <h3 style={{fontSize: '1rem', marginBottom: '1rem', color: '#666', textTransform: 'uppercase'}}>
                  Documents
                </h3>
                {sections.map(section => (
                  <button
                    key={section.id}
                    onClick={() => setActiveSection(section.id)}
                    style={{
                      width: '100%',
                      padding: '1rem',
                      background: activeSection === section.id ? '#1a1a1a' : 'white',
                      color: activeSection === section.id ? 'white' : '#1a1a1a',
                      border: activeSection === section.id ? 'none' : '1px solid #e5e5e7',
                      borderRadius: '8px',
                      marginBottom: '0.5rem',
                      cursor: 'pointer',
                      textAlign: 'left',
                      display: 'flex',
                      flexDirection: 'column',
                      gap: '0.25rem'
                    }}
                  >
                    <div style={{fontWeight: '600'}}>{section.name}</div>
                    <div style={{
                      fontSize: '0.75rem',
                      opacity: 0.8
                    }}>
                      Updated: {section.updated}
                    </div>
                  </button>
                ))}

                <div style={{
                  marginTop: '2rem',
                  padding: '1.5rem',
                  background: 'linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%)',
                  borderRadius: '12px',
                  border: '1px solid #2a2a2a'
                }}>
                  <h4 style={{fontSize: '1rem', marginBottom: '0.75rem', color: 'white', fontWeight: '600'}}>
                    Legal Support
                  </h4>
                  <p style={{fontSize: '0.875rem', color: '#b0b0b0', marginBottom: '1.25rem', lineHeight: '1.6'}}>
                    Our legal team is available 24/7 to answer your questions
                  </p>
                  <button style={{
                    width: '100%',
                    padding: '0.75rem',
                    background: 'white',
                    color: '#0a0a0a',
                    border: 'none',
                    borderRadius: '8px',
                    fontSize: '0.875rem',
                    fontWeight: '600',
                    cursor: 'pointer',
                    transition: 'all 0.3s ease'
                  }}
                  onMouseEnter={(e) => {
                    e.currentTarget.style.background = '#f0f0f0';
                  }}
                  onMouseLeave={(e) => {
                    e.currentTarget.style.background = 'white';
                  }}>
                    Contact Legal Team
                  </button>
                </div>
              </div>
            </aside>

            {/* Content */}
            <div style={{flex: 1}}>
              <div style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                marginBottom: '2rem',
                paddingBottom: '1rem',
                borderBottom: '2px solid #e5e5e7'
              }}>
                <h2 style={{fontSize: '2rem', color: '#1a1a1a'}}>
                  {sections.find(s => s.id === activeSection)?.name}
                </h2>
                <div style={{display: 'flex', gap: '1rem'}}>
                  <button style={{
                    padding: '0.5rem 1rem',
                    background: 'white',
                    color: '#1a1a1a',
                    border: '1px solid #e5e5e7',
                    borderRadius: '6px',
                    cursor: 'pointer'
                  }}>
                    Download PDF
                  </button>
                  <button style={{
                    padding: '0.5rem 1rem',
                    background: 'white',
                    color: '#1a1a1a',
                    border: '1px solid #e5e5e7',
                    borderRadius: '6px',
                    cursor: 'pointer'
                  }}>
                    Print
                  </button>
                </div>
              </div>

              <div style={{
                padding: '1.5rem',
                background: 'linear-gradient(135deg, #1a1a1a 0%, #2a2a2a 100%)',
                borderRadius: '12px',
                marginBottom: '2rem',
                border: '1px solid #3a3a3a'
              }}>
                <div style={{display: 'flex', alignItems: 'center', gap: '1rem'}}>
                  <div style={{
                    width: '48px',
                    height: '48px',
                    background: 'rgba(255, 255, 255, 0.1)',
                    borderRadius: '50%',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontSize: '1.5rem',
                    border: '1px solid rgba(255, 255, 255, 0.2)'
                  }}>⚖️</div>
                  <div>
                    <div style={{fontWeight: '600', color: 'white', fontSize: '1.125rem'}}>
                      Last Updated: {sections.find(s => s.id === activeSection)?.updated}
                    </div>
                    <div style={{fontSize: '0.875rem', color: '#b0b0b0'}}>
                      Effective immediately for all new agreements
                    </div>
                  </div>
                </div>
              </div>

              {renderContent()}

              {/* Additional Actions */}
              <div style={{
                marginTop: '4rem',
                padding: '3rem',
                background: 'linear-gradient(135deg, #fafafa 0%, #f0f0f0 100%)',
                borderRadius: '20px',
                textAlign: 'center',
                border: '2px solid #e0e0e0',
                position: 'relative',
                overflow: 'hidden'
              }}>
                <div style={{
                  position: 'absolute',
                  top: '-50%',
                  right: '-10%',
                  width: '300px',
                  height: '300px',
                  background: 'radial-gradient(circle, rgba(26,26,26,0.05) 0%, transparent 70%)',
                  borderRadius: '50%'
                }} />
                
                <h3 style={{
                  marginBottom: '1rem',
                  color: '#0a0a0a',
                  fontSize: '1.75rem',
                  fontWeight: '700'
                }}>
                  Need Legal Clarification?
                </h3>
                <p style={{
                  color: '#4a4a4a',
                  marginBottom: '2rem',
                  fontSize: '1.125rem',
                  maxWidth: '500px',
                  margin: '0 auto 2rem'
                }}>
                  Our legal experts are available to discuss any terms, conditions, or compliance requirements
                </p>
                <div style={{display: 'flex', gap: '1rem', justifyContent: 'center', flexWrap: 'wrap'}}>
                  <button style={{
                    padding: '1rem 2rem',
                    background: '#0a0a0a',
                    color: 'white',
                    border: 'none',
                    borderRadius: '10px',
                    cursor: 'pointer',
                    fontWeight: '600',
                    fontSize: '1rem',
                    transition: 'all 0.3s ease',
                    boxShadow: '0 4px 12px rgba(0,0,0,0.15)'
                  }}
                  onMouseEnter={(e) => {
                    e.currentTarget.style.background = '#1a1a1a';
                    e.currentTarget.style.transform = 'translateY(-2px)';
                    e.currentTarget.style.boxShadow = '0 6px 20px rgba(0,0,0,0.2)';
                  }}
                  onMouseLeave={(e) => {
                    e.currentTarget.style.background = '#0a0a0a';
                    e.currentTarget.style.transform = 'translateY(0)';
                    e.currentTarget.style.boxShadow = '0 4px 12px rgba(0,0,0,0.15)';
                  }}>
                    Schedule Legal Consultation
                  </button>
                  <button style={{
                    padding: '1rem 2rem',
                    background: 'white',
                    color: '#0a0a0a',
                    border: '2px solid #0a0a0a',
                    borderRadius: '10px',
                    cursor: 'pointer',
                    fontWeight: '600',
                    fontSize: '1rem',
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
                    Email Legal Team
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Compliance Badges */}
      <section style={{padding: '5rem 0', background: 'linear-gradient(180deg, #0a0a0a 0%, #1a1a1a 100%)'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <h3 style={{
            fontSize: '2rem',
            marginBottom: '1rem',
            textAlign: 'center',
            background: 'linear-gradient(135deg, #ffffff 0%, #e0e0e0 100%)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
            fontWeight: '700'
          }}>
            Enterprise Compliance Standards
          </h3>
          <p style={{
            textAlign: 'center',
            color: '#8a8a8a',
            marginBottom: '3rem',
            fontSize: '1.125rem'
          }}>
            Meeting and exceeding global regulatory requirements
          </p>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
            gap: '2rem',
            textAlign: 'center'
          }}>
            {[
              {name: 'GDPR', desc: 'EU Data Protection'},
              {name: 'CCPA', desc: 'California Privacy'},
              {name: 'ISO 27001', desc: 'Security Management'},
              {name: 'SOC 2', desc: 'Type II Certified'},
              {name: 'PCI DSS', desc: 'Payment Security'},
              {name: 'HIPAA', desc: 'Healthcare Ready'}
            ].map(badge => (
              <div key={badge.name} style={{
                padding: '2rem 1.5rem',
                background: 'rgba(255, 255, 255, 0.03)',
                borderRadius: '16px',
                border: '1px solid rgba(255, 255, 255, 0.1)',
                backdropFilter: 'blur(10px)',
                transition: 'all 0.3s ease',
                cursor: 'default',
                position: 'relative',
                overflow: 'hidden'
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.background = 'rgba(255, 255, 255, 0.08)';
                e.currentTarget.style.border = '1px solid rgba(255, 255, 255, 0.2)';
                e.currentTarget.style.transform = 'translateY(-4px)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.background = 'rgba(255, 255, 255, 0.03)';
                e.currentTarget.style.border = '1px solid rgba(255, 255, 255, 0.1)';
                e.currentTarget.style.transform = 'translateY(0)';
              }}>
                <div style={{
                  position: 'absolute',
                  top: 0,
                  left: 0,
                  right: 0,
                  height: '2px',
                  background: 'linear-gradient(90deg, transparent, rgba(255,255,255,0.5), transparent)',
                  animation: 'shimmer 3s infinite'
                }} />
                <div style={{
                  fontSize: '2.5rem',
                  marginBottom: '1rem',
                  color: '#4a4a4a',
                  fontWeight: '300'
                }}>✓</div>
                <div style={{fontWeight: '700', color: 'white', fontSize: '1.125rem', marginBottom: '0.5rem'}}>
                  {badge.name}
                </div>
                <div style={{fontSize: '0.8125rem', color: '#8a8a8a'}}>
                  {badge.desc}
                </div>
              </div>
            ))}
          </div>
        </div>
        
        <style jsx>{`
          @keyframes shimmer {
            0% { transform: translateX(-100%); }
            100% { transform: translateX(100%); }
          }
        `}</style>
      </section>
    </div>
  );
}