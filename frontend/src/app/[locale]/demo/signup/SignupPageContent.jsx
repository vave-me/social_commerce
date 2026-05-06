'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function SignupPageContent() {
  const t = useTranslations('SignupPage');
  const [step, setStep] = useState(1);
  const [formData, setFormData] = useState({
    // Company Information
    companyName: '',
    industry: '',
    companySize: '',
    annualRevenue: '',
    
    // Contact Information
    firstName: '',
    lastName: '',
    email: '',
    phone: '',
    jobTitle: '',
    
    // Platform Requirements
    primaryUseCase: '',
    expectedUsers: '',
    expectedLaunch: '',
    budget: '',
    
    // Technical Requirements
    deploymentType: '',
    hostingPreference: '',
    integrations: [],
    compliance: [],
    
    // Agreement
    agreedToTerms: false,
    agreedToPrivacy: false,
    subscribeUpdates: false
  });

  const industries = [
    'E-commerce & Retail',
    'Fashion & Apparel',
    'Electronics & Technology',
    'Food & Beverage',
    'Health & Beauty',
    'Home & Garden',
    'Sports & Outdoors',
    'Automotive',
    'Real Estate',
    'Services & Consulting',
    'Education & Training',
    'Entertainment & Media',
    'Travel & Hospitality',
    'Manufacturing',
    'Other'
  ];

  const companySizes = [
    '1-10 employees',
    '11-50 employees',
    '51-200 employees',
    '201-500 employees',
    '501-1000 employees',
    '1000+ employees'
  ];

  const useCases = [
    'Build marketplace platform',
    'Launch social commerce',
    'Create B2B portal',
    'Develop industry ecosystem',
    'Replace existing platform',
    'Digital transformation',
    'New business venture'
  ];

  const integrationOptions = [
    'ERP System',
    'CRM Platform',
    'Payment Gateway',
    'Shipping Provider',
    'Analytics Tools',
    'Marketing Automation',
    'Accounting Software',
    'Inventory Management'
  ];

  const complianceOptions = [
    'GDPR',
    'CCPA',
    'PCI DSS',
    'SOC 2',
    'ISO 27001',
    'HIPAA'
  ];

  const handleInputChange = (field, value) => {
    setFormData(prev => ({
      ...prev,
      [field]: value
    }));
  };

  const handleMultiSelect = (field, value) => {
    setFormData(prev => ({
      ...prev,
      [field]: prev[field].includes(value)
        ? prev[field].filter(v => v !== value)
        : [...prev[field], value]
    }));
  };

  const isStepValid = () => {
    switch(step) {
      case 1:
        return formData.companyName && formData.industry && formData.companySize;
      case 2:
        return formData.firstName && formData.lastName && formData.email && formData.phone;
      case 3:
        return formData.primaryUseCase && formData.expectedUsers && formData.expectedLaunch;
      case 4:
        return formData.deploymentType && formData.hostingPreference;
      case 5:
        return formData.agreedToTerms && formData.agreedToPrivacy;
      default:
        return false;
    }
  };

  const nextStep = () => {
    if (isStepValid()) {
      setStep(step + 1);
    }
  };

  const prevStep = () => {
    setStep(step - 1);
  };

  const submitForm = () => {
    console.log('Form submitted:', formData);
    // Handle form submission
  };

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand}>
            Enterprise Onboarding
          </div>
          
          <div className={styles.navLinks}>
            <Link href="/demo">Overview</Link>
            <Link href="/demo/pricing">Pricing</Link>
            <Link href="/demo/security">Security</Link>
            <span style={{color: '#999'}}>Already have an account?</span>
            <button className={styles.navCta} style={{background: 'white', color: '#1a1a1a', border: '2px solid #1a1a1a'}}>
              Sign In
            </button>
          </div>
        </div>
      </nav>

      {/* Progress Bar */}
      <div style={{background: '#fafafa', padding: '2rem 0'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <div style={{display: 'flex', justifyContent: 'space-between', marginBottom: '1rem'}}>
            {[1, 2, 3, 4, 5].map(num => (
              <div key={num} style={{
                flex: 1,
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center'
              }}>
                <div style={{
                  width: '40px',
                  height: '40px',
                  borderRadius: '50%',
                  background: step >= num ? '#1a1a1a' : '#e5e5e7',
                  color: step >= num ? 'white' : '#999',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  fontWeight: '600',
                  marginBottom: '0.5rem'
                }}>
                  {num}
                </div>
                <span style={{
                  fontSize: '0.875rem',
                  color: step >= num ? '#1a1a1a' : '#999',
                  textAlign: 'center'
                }}>
                  {num === 1 && 'Company'}
                  {num === 2 && 'Contact'}
                  {num === 3 && 'Requirements'}
                  {num === 4 && 'Technical'}
                  {num === 5 && 'Review'}
                </span>
              </div>
            ))}
          </div>
          <div style={{
            height: '4px',
            background: '#e5e5e7',
            borderRadius: '2px',
            overflow: 'hidden'
          }}>
            <div style={{
              width: `${(step / 5) * 100}%`,
              height: '100%',
              background: '#1a1a1a',
              transition: 'width 0.3s ease'
            }} />
          </div>
        </div>
      </div>

      {/* Form Content */}
      <section style={{padding: '4rem 0', background: 'white', minHeight: '600px'}}>
        <div style={{maxWidth: '800px', margin: '0 auto', padding: '0 2rem'}}>
          
          {/* Step 1: Company Information */}
          {step === 1 && (
            <div>
              <h2 style={{fontSize: '2rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                Tell Us About Your Company
              </h2>
              <p style={{color: '#666', marginBottom: '3rem'}}>
                Help us understand your business to provide the best ecosystem solution.
              </p>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Company Name *
                </label>
                <input
                  type="text"
                  value={formData.companyName}
                  onChange={(e) => handleInputChange('companyName', e.target.value)}
                  placeholder="Enter your company name"
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem'
                  }}
                />
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Industry *
                </label>
                <select
                  value={formData.industry}
                  onChange={(e) => handleInputChange('industry', e.target.value)}
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem',
                    background: 'white'
                  }}
                >
                  <option value="">Select your industry</option>
                  {industries.map(ind => (
                    <option key={ind} value={ind}>{ind}</option>
                  ))}
                </select>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Company Size *
                </label>
                <div style={{display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '1rem'}}>
                  {companySizes.map(size => (
                    <label key={size} style={{
                      padding: '1rem',
                      border: '2px solid',
                      borderColor: formData.companySize === size ? '#1a1a1a' : '#e5e5e7',
                      borderRadius: '8px',
                      cursor: 'pointer',
                      display: 'flex',
                      alignItems: 'center',
                      background: formData.companySize === size ? '#f5f5f5' : 'white'
                    }}>
                      <input
                        type="radio"
                        name="companySize"
                        value={size}
                        checked={formData.companySize === size}
                        onChange={(e) => handleInputChange('companySize', e.target.value)}
                        style={{marginRight: '0.5rem'}}
                      />
                      {size}
                    </label>
                  ))}
                </div>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Annual Revenue (Optional)
                </label>
                <select
                  value={formData.annualRevenue}
                  onChange={(e) => handleInputChange('annualRevenue', e.target.value)}
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem',
                    background: 'white'
                  }}
                >
                  <option value="">Prefer not to say</option>
                  <option value="0-1M">€0 - €1M</option>
                  <option value="1-10M">€1M - €10M</option>
                  <option value="10-50M">€10M - €50M</option>
                  <option value="50-100M">€50M - €100M</option>
                  <option value="100M+">€100M+</option>
                </select>
              </div>
            </div>
          )}

          {/* Step 2: Contact Information */}
          {step === 2 && (
            <div>
              <h2 style={{fontSize: '2rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                Your Contact Information
              </h2>
              <p style={{color: '#666', marginBottom: '3rem'}}>
                We'll use this to reach out with your personalized ecosystem proposal.
              </p>

              <div style={{display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1rem', marginBottom: '2rem'}}>
                <div>
                  <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                    First Name *
                  </label>
                  <input
                    type="text"
                    value={formData.firstName}
                    onChange={(e) => handleInputChange('firstName', e.target.value)}
                    placeholder="John"
                    style={{
                      width: '100%',
                      padding: '1rem',
                      border: '2px solid #e5e5e7',
                      borderRadius: '8px',
                      fontSize: '1rem'
                    }}
                  />
                </div>
                <div>
                  <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                    Last Name *
                  </label>
                  <input
                    type="text"
                    value={formData.lastName}
                    onChange={(e) => handleInputChange('lastName', e.target.value)}
                    placeholder="Doe"
                    style={{
                      width: '100%',
                      padding: '1rem',
                      border: '2px solid #e5e5e7',
                      borderRadius: '8px',
                      fontSize: '1rem'
                    }}
                  />
                </div>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Business Email *
                </label>
                <input
                  type="email"
                  value={formData.email}
                  onChange={(e) => handleInputChange('email', e.target.value)}
                  placeholder="redacted-email@example.com"
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem'
                  }}
                />
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Phone Number *
                </label>
                <input
                  type="tel"
                  value={formData.phone}
                  onChange={(e) => handleInputChange('phone', e.target.value)}
                  placeholder="+1 (555) 123-4567"
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem'
                  }}
                />
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Job Title
                </label>
                <input
                  type="text"
                  value={formData.jobTitle}
                  onChange={(e) => handleInputChange('jobTitle', e.target.value)}
                  placeholder="CEO, CTO, Head of Digital, etc."
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem'
                  }}
                />
              </div>
            </div>
          )}

          {/* Step 3: Platform Requirements */}
          {step === 3 && (
            <div>
              <h2 style={{fontSize: '2rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                Platform Requirements
              </h2>
              <p style={{color: '#666', marginBottom: '3rem'}}>
                Help us understand your ecosystem goals and timeline.
              </p>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Primary Use Case *
                </label>
                <div style={{display: 'grid', gap: '0.75rem'}}>
                  {useCases.map(useCase => (
                    <label key={useCase} style={{
                      padding: '1rem',
                      border: '2px solid',
                      borderColor: formData.primaryUseCase === useCase ? '#1a1a1a' : '#e5e5e7',
                      borderRadius: '8px',
                      cursor: 'pointer',
                      display: 'flex',
                      alignItems: 'center',
                      background: formData.primaryUseCase === useCase ? '#f5f5f5' : 'white'
                    }}>
                      <input
                        type="radio"
                        name="primaryUseCase"
                        value={useCase}
                        checked={formData.primaryUseCase === useCase}
                        onChange={(e) => handleInputChange('primaryUseCase', e.target.value)}
                        style={{marginRight: '0.5rem'}}
                      />
                      {useCase}
                    </label>
                  ))}
                </div>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Expected Monthly Active Users *
                </label>
                <select
                  value={formData.expectedUsers}
                  onChange={(e) => handleInputChange('expectedUsers', e.target.value)}
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem',
                    background: 'white'
                  }}
                >
                  <option value="">Select expected users</option>
                  <option value="0-10K">0 - 10,000</option>
                  <option value="10-50K">10,000 - 50,000</option>
                  <option value="50-100K">50,000 - 100,000</option>
                  <option value="100-500K">100,000 - 500,000</option>
                  <option value="500K-1M">500,000 - 1M</option>
                  <option value="1M+">1M+</option>
                </select>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Expected Launch Date *
                </label>
                <select
                  value={formData.expectedLaunch}
                  onChange={(e) => handleInputChange('expectedLaunch', e.target.value)}
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem',
                    background: 'white'
                  }}
                >
                  <option value="">Select timeline</option>
                  <option value="immediate">Immediate (&lt; 1 month)</option>
                  <option value="1-3months">1-3 months</option>
                  <option value="3-6months">3-6 months</option>
                  <option value="6-12months">6-12 months</option>
                  <option value="12months+">12+ months</option>
                </select>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Budget Range
                </label>
                <select
                  value={formData.budget}
                  onChange={(e) => handleInputChange('budget', e.target.value)}
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem',
                    background: 'white'
                  }}
                >
                  <option value="">Prefer not to say</option>
                  <option value="50-100K">€50K - €100K</option>
                  <option value="100-250K">€100K - €250K</option>
                  <option value="250-500K">€250K - €500K</option>
                  <option value="500K+">€500K+</option>
                </select>
              </div>
            </div>
          )}

          {/* Step 4: Technical Requirements */}
          {step === 4 && (
            <div>
              <h2 style={{fontSize: '2rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                Technical Requirements
              </h2>
              <p style={{color: '#666', marginBottom: '3rem'}}>
                Specify your technical and compliance needs.
              </p>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Deployment Type *
                </label>
                <div style={{display: 'grid', gap: '1rem'}}>
                  {[
                    { value: 'cloud', label: 'Cloud (SaaS)', desc: 'Fully managed by us' },
                    { value: 'hybrid', label: 'Hybrid', desc: 'Mix of cloud and on-premise' },
                    { value: 'onpremise', label: 'On-Premise', desc: 'Deployed in your infrastructure' }
                  ].map(option => (
                    <label key={option.value} style={{
                      padding: '1.5rem',
                      border: '2px solid',
                      borderColor: formData.deploymentType === option.value ? '#1a1a1a' : '#e5e5e7',
                      borderRadius: '8px',
                      cursor: 'pointer',
                      background: formData.deploymentType === option.value ? '#f5f5f5' : 'white'
                    }}>
                      <input
                        type="radio"
                        name="deploymentType"
                        value={option.value}
                        checked={formData.deploymentType === option.value}
                        onChange={(e) => handleInputChange('deploymentType', e.target.value)}
                        style={{marginRight: '0.5rem'}}
                      />
                      <strong>{option.label}</strong>
                      <span style={{color: '#666', marginLeft: '0.5rem'}}>{option.desc}</span>
                    </label>
                  ))}
                </div>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '0.5rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Hosting Preference *
                </label>
                <select
                  value={formData.hostingPreference}
                  onChange={(e) => handleInputChange('hostingPreference', e.target.value)}
                  style={{
                    width: '100%',
                    padding: '1rem',
                    border: '2px solid #e5e5e7',
                    borderRadius: '8px',
                    fontSize: '1rem',
                    background: 'white'
                  }}
                >
                  <option value="">Select hosting preference</option>
                  <option value="aws">Amazon Web Services (AWS)</option>
                  <option value="gcp">Google Cloud Platform (GCP)</option>
                  <option value="azure">Microsoft Azure</option>
                  <option value="private">Private Cloud</option>
                  <option value="flexible">No preference</option>
                </select>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '1rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Required Integrations
                </label>
                <div style={{display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '0.75rem'}}>
                  {integrationOptions.map(integration => (
                    <label key={integration} style={{
                      padding: '0.75rem',
                      border: '2px solid',
                      borderColor: formData.integrations.includes(integration) ? '#1a1a1a' : '#e5e5e7',
                      borderRadius: '8px',
                      cursor: 'pointer',
                      display: 'flex',
                      alignItems: 'center',
                      background: formData.integrations.includes(integration) ? '#f5f5f5' : 'white'
                    }}>
                      <input
                        type="checkbox"
                        checked={formData.integrations.includes(integration)}
                        onChange={() => handleMultiSelect('integrations', integration)}
                        style={{marginRight: '0.5rem'}}
                      />
                      {integration}
                    </label>
                  ))}
                </div>
              </div>

              <div style={{marginBottom: '2rem'}}>
                <label style={{display: 'block', marginBottom: '1rem', fontWeight: '600', color: '#1a1a1a'}}>
                  Compliance Requirements
                </label>
                <div style={{display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '0.75rem'}}>
                  {complianceOptions.map(compliance => (
                    <label key={compliance} style={{
                      padding: '0.75rem',
                      border: '2px solid',
                      borderColor: formData.compliance.includes(compliance) ? '#1a1a1a' : '#e5e5e7',
                      borderRadius: '8px',
                      cursor: 'pointer',
                      display: 'flex',
                      alignItems: 'center',
                      background: formData.compliance.includes(compliance) ? '#f5f5f5' : 'white'
                    }}>
                      <input
                        type="checkbox"
                        checked={formData.compliance.includes(compliance)}
                        onChange={() => handleMultiSelect('compliance', compliance)}
                        style={{marginRight: '0.5rem'}}
                      />
                      {compliance}
                    </label>
                  ))}
                </div>
              </div>
            </div>
          )}

          {/* Step 5: Review & Submit */}
          {step === 5 && (
            <div>
              <h2 style={{fontSize: '2rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                Review Your Information
              </h2>
              <p style={{color: '#666', marginBottom: '3rem'}}>
                Please review your information before submitting.
              </p>

              <div style={{
                padding: '2rem',
                background: '#f5f5f5',
                borderRadius: '12px',
                marginBottom: '2rem'
              }}>
                <h3 style={{marginBottom: '1.5rem', color: '#1a1a1a'}}>Company Details</h3>
                <div style={{display: 'grid', gap: '1rem'}}>
                  <div><strong>Company:</strong> {formData.companyName}</div>
                  <div><strong>Industry:</strong> {formData.industry}</div>
                  <div><strong>Size:</strong> {formData.companySize}</div>
                  {formData.annualRevenue && <div><strong>Revenue:</strong> {formData.annualRevenue}</div>}
                </div>
              </div>

              <div style={{
                padding: '2rem',
                background: '#f5f5f5',
                borderRadius: '12px',
                marginBottom: '2rem'
              }}>
                <h3 style={{marginBottom: '1.5rem', color: '#1a1a1a'}}>Contact Information</h3>
                <div style={{display: 'grid', gap: '1rem'}}>
                  <div><strong>Name:</strong> {formData.firstName} {formData.lastName}</div>
                  <div><strong>Email:</strong> {formData.email}</div>
                  <div><strong>Phone:</strong> {formData.phone}</div>
                  {formData.jobTitle && <div><strong>Title:</strong> {formData.jobTitle}</div>}
                </div>
              </div>

              <div style={{
                padding: '2rem',
                background: '#f5f5f5',
                borderRadius: '12px',
                marginBottom: '2rem'
              }}>
                <h3 style={{marginBottom: '1.5rem', color: '#1a1a1a'}}>Requirements</h3>
                <div style={{display: 'grid', gap: '1rem'}}>
                  <div><strong>Use Case:</strong> {formData.primaryUseCase}</div>
                  <div><strong>Expected Users:</strong> {formData.expectedUsers}</div>
                  <div><strong>Timeline:</strong> {formData.expectedLaunch}</div>
                  {formData.budget && <div><strong>Budget:</strong> {formData.budget}</div>}
                  <div><strong>Deployment:</strong> {formData.deploymentType}</div>
                  <div><strong>Hosting:</strong> {formData.hostingPreference}</div>
                  {formData.integrations.length > 0 && (
                    <div><strong>Integrations:</strong> {formData.integrations.join(', ')}</div>
                  )}
                  {formData.compliance.length > 0 && (
                    <div><strong>Compliance:</strong> {formData.compliance.join(', ')}</div>
                  )}
                </div>
              </div>

              <div style={{
                padding: '2rem',
                background: '#fff8e1',
                borderRadius: '12px',
                marginBottom: '2rem',
                border: '2px solid #ffeb3b'
              }}>
                <h3 style={{marginBottom: '1rem', color: '#1a1a1a'}}>Legal Agreements</h3>
                <label style={{
                  display: 'flex',
                  alignItems: 'start',
                  marginBottom: '1rem',
                  cursor: 'pointer'
                }}>
                  <input
                    type="checkbox"
                    checked={formData.agreedToTerms}
                    onChange={(e) => handleInputChange('agreedToTerms', e.target.checked)}
                    style={{marginRight: '0.5rem', marginTop: '0.25rem'}}
                  />
                  <span>
                    I agree to the <Link href="/demo/legal" style={{color: '#1a1a1a', textDecoration: 'underline'}}>Terms of Service</Link> and understand that this is a binding agreement for ecosystem implementation services. *
                  </span>
                </label>
                <label style={{
                  display: 'flex',
                  alignItems: 'start',
                  marginBottom: '1rem',
                  cursor: 'pointer'
                }}>
                  <input
                    type="checkbox"
                    checked={formData.agreedToPrivacy}
                    onChange={(e) => handleInputChange('agreedToPrivacy', e.target.checked)}
                    style={{marginRight: '0.5rem', marginTop: '0.25rem'}}
                  />
                  <span>
                    I have read and agree to the <Link href="/demo/legal" style={{color: '#1a1a1a', textDecoration: 'underline'}}>Privacy Policy</Link> and consent to the processing of my personal data. *
                  </span>
                </label>
                <label style={{
                  display: 'flex',
                  alignItems: 'start',
                  cursor: 'pointer'
                }}>
                  <input
                    type="checkbox"
                    checked={formData.subscribeUpdates}
                    onChange={(e) => handleInputChange('subscribeUpdates', e.target.checked)}
                    style={{marginRight: '0.5rem', marginTop: '0.25rem'}}
                  />
                  <span>
                    Send me updates about new features, industry insights, and ecosystem best practices (optional)
                  </span>
                </label>
              </div>
            </div>
          )}

          {/* Navigation Buttons */}
          <div style={{
            display: 'flex',
            justifyContent: 'space-between',
            marginTop: '3rem'
          }}>
            {step > 1 && (
              <button
                onClick={prevStep}
                style={{
                  padding: '1rem 2rem',
                  background: 'white',
                  color: '#1a1a1a',
                  border: '2px solid #1a1a1a',
                  borderRadius: '8px',
                  fontSize: '1rem',
                  fontWeight: '600',
                  cursor: 'pointer'
                }}
              >
                ← Previous
              </button>
            )}
            {step < 5 ? (
              <button
                onClick={nextStep}
                disabled={!isStepValid()}
                style={{
                  padding: '1rem 2rem',
                  background: isStepValid() ? '#1a1a1a' : '#e5e5e7',
                  color: 'white',
                  border: 'none',
                  borderRadius: '8px',
                  fontSize: '1rem',
                  fontWeight: '600',
                  cursor: isStepValid() ? 'pointer' : 'not-allowed',
                  marginLeft: 'auto'
                }}
              >
                Next →
              </button>
            ) : (
              <button
                onClick={submitForm}
                disabled={!isStepValid()}
                style={{
                  padding: '1rem 3rem',
                  background: isStepValid() ? '#1a1a1a' : '#e5e5e7',
                  color: 'white',
                  border: 'none',
                  borderRadius: '8px',
                  fontSize: '1rem',
                  fontWeight: '600',
                  cursor: isStepValid() ? 'pointer' : 'not-allowed',
                  marginLeft: 'auto'
                }}
              >
                Submit Application →
              </button>
            )}
          </div>
        </div>
      </section>

      {/* Value Props */}
      <section style={{padding: '4rem 0', background: '#fafafa'}}>
        <div style={{maxWidth: '1200px', margin: '0 auto', padding: '0 2rem'}}>
          <h2 style={{fontSize: '2rem', marginBottom: '3rem', textAlign: 'center', color: '#1a1a1a'}}>
            What Happens Next?
          </h2>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))',
            gap: '2rem'
          }}>
            <div style={{textAlign: 'center'}}>
              <div style={{
                width: '60px',
                height: '60px',
                background: '#1a1a1a',
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                margin: '0 auto 1rem',
                color: 'white',
                fontSize: '1.5rem',
                fontWeight: '700'
              }}>
                1
              </div>
              <h3 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>Instant Confirmation</h3>
              <p style={{color: '#666'}}>
                Receive immediate email confirmation with your application details
              </p>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{
                width: '60px',
                height: '60px',
                background: '#1a1a1a',
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                margin: '0 auto 1rem',
                color: 'white',
                fontSize: '1.5rem',
                fontWeight: '700'
              }}>
                2
              </div>
              <h3 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>Expert Review</h3>
              <p style={{color: '#666'}}>
                Our solution architects review your requirements within 24 hours
              </p>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{
                width: '60px',
                height: '60px',
                background: '#1a1a1a',
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                margin: '0 auto 1rem',
                color: 'white',
                fontSize: '1.5rem',
                fontWeight: '700'
              }}>
                3
              </div>
              <h3 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>Custom Proposal</h3>
              <p style={{color: '#666'}}>
                Receive a tailored ecosystem blueprint and implementation plan
              </p>
            </div>
            <div style={{textAlign: 'center'}}>
              <div style={{
                width: '60px',
                height: '60px',
                background: '#1a1a1a',
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                margin: '0 auto 1rem',
                color: 'white',
                fontSize: '1.5rem',
                fontWeight: '700'
              }}>
                4
              </div>
              <h3 style={{marginBottom: '0.5rem', color: '#1a1a1a'}}>Strategy Call</h3>
              <p style={{color: '#666'}}>
                Schedule a deep-dive call with our ecosystem experts
              </p>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
