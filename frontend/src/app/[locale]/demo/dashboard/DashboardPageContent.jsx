'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from '../EnhancedDemo.module.css';

export default function DashboardPageContent() {
  const t = useTranslations('DashboardPage');
  const [activeView, setActiveView] = useState('overview');
  const [selectedPeriod, setSelectedPeriod] = useState('7d');

  const metrics = {
    revenue: { value: '€2.4M', change: '+12.5%', trend: 'up' },
    users: { value: '145.2K', change: '+8.3%', trend: 'up' },
    orders: { value: '23.4K', change: '+15.7%', trend: 'up' },
    conversion: { value: '3.2%', change: '+0.5%', trend: 'up' },
    aov: { value: '€102', change: '-2.1%', trend: 'down' },
    retention: { value: '68%', change: '+3.2%', trend: 'up' }
  };

  const realtimeData = [
    { time: '12:00', users: 1234, revenue: 45678, orders: 89 },
    { time: '12:15', users: 1456, revenue: 52341, orders: 102 },
    { time: '12:30', users: 1678, revenue: 58976, orders: 115 },
    { time: '12:45', users: 1892, revenue: 65432, orders: 128 },
    { time: '13:00', users: 2104, revenue: 71234, orders: 141 },
    { time: '13:15', users: 2234, revenue: 76543, orders: 152 },
    { time: '13:30', users: 2456, revenue: 82134, orders: 165 }
  ];

  const topProducts = [
    { name: 'Premium Ecosystem Package', sales: 234, revenue: '€234K', growth: '+45%' },
    { name: 'Enterprise Suite', sales: 189, revenue: '€189K', growth: '+32%' },
    { name: 'Growth Platform', sales: 156, revenue: '€156K', growth: '+28%' },
    { name: 'Startup Bundle', sales: 134, revenue: '€67K', growth: '+15%' },
    { name: 'Custom Integration', sales: 89, revenue: '€445K', growth: '+52%' }
  ];

  const recentActivities = [
    { type: 'order', message: 'New enterprise order from TechCorp', time: '2 minutes ago', value: '€150K' },
    { type: 'user', message: '523 new users registered', time: '15 minutes ago', value: '+523' },
    { type: 'milestone', message: 'Monthly revenue target achieved', time: '1 hour ago', value: '100%' },
    { type: 'integration', message: 'Stripe payment gateway connected', time: '2 hours ago', value: 'Active' },
    { type: 'alert', message: 'Server response time optimized', time: '3 hours ago', value: '-45ms' }
  ];

  const systemHealth = [
    { service: 'API Gateway', status: 'operational', uptime: '99.99%', latency: '45ms' },
    { service: 'Database Cluster', status: 'operational', uptime: '99.98%', latency: '12ms' },
    { service: 'CDN Network', status: 'operational', uptime: '100%', latency: '8ms' },
    { service: 'Payment Processing', status: 'operational', uptime: '99.97%', latency: '123ms' },
    { service: 'Search Engine', status: 'maintenance', uptime: '99.95%', latency: '67ms' },
    { service: 'Analytics Pipeline', status: 'operational', uptime: '99.96%', latency: '34ms' }
  ];

  return (
    <div className={styles.container}>
      {/* Navigation */}
      <nav className={styles.nav} style={{background: '#1a1a1a'}}>
        <div className={styles.navContainer}>
          <div className={styles.navBrand} style={{color: 'white'}}>
            Ecosystem Control Center
          </div>
          
          <div className={styles.navLinks}>
            <select 
              value={selectedPeriod}
              onChange={(e) => setSelectedPeriod(e.target.value)}
              style={{
                padding: '0.5rem 1rem',
                background: 'rgba(255,255,255,0.1)',
                border: '1px solid rgba(255,255,255,0.2)',
                borderRadius: '6px',
                color: 'white',
                fontSize: '0.875rem'
              }}
            >
              <option value="24h">Last 24 Hours</option>
              <option value="7d">Last 7 Days</option>
              <option value="30d">Last 30 Days</option>
              <option value="90d">Last 90 Days</option>
            </select>
            <button style={{
              padding: '0.5rem 1rem',
              background: 'white',
              color: '#1a1a1a',
              border: 'none',
              borderRadius: '6px',
              fontSize: '0.875rem',
              fontWeight: '600'
            }}>
              Export Report
            </button>
          </div>
        </div>
      </nav>

      {/* Sidebar Navigation */}
      <div style={{display: 'flex', minHeight: 'calc(100vh - 60px)'}}>
        <aside style={{
          width: '240px',
          background: '#f5f5f5',
          borderRight: '1px solid #e5e5e7',
          padding: '2rem 0'
        }}>
          <div style={{padding: '0 1rem', marginBottom: '2rem'}}>
            <div style={{fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem'}}>MAIN</div>
            {['overview', 'analytics', 'revenue', 'customers', 'products'].map(item => (
              <button
                key={item}
                onClick={() => setActiveView(item)}
                style={{
                  width: '100%',
                  padding: '0.75rem 1rem',
                  background: activeView === item ? '#1a1a1a' : 'transparent',
                  color: activeView === item ? 'white' : '#666',
                  border: 'none',
                  borderRadius: '6px',
                  textAlign: 'left',
                  marginBottom: '0.25rem',
                  cursor: 'pointer',
                  textTransform: 'capitalize',
                  fontSize: '0.875rem',
                  fontWeight: activeView === item ? '600' : '400'
                }}
              >
                {item}
              </button>
            ))}
          </div>
          
          <div style={{padding: '0 1rem', marginBottom: '2rem'}}>
            <div style={{fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem'}}>OPERATIONS</div>
            {['orders', 'inventory', 'shipping', 'support'].map(item => (
              <button
                key={item}
                onClick={() => setActiveView(item)}
                style={{
                  width: '100%',
                  padding: '0.75rem 1rem',
                  background: activeView === item ? '#1a1a1a' : 'transparent',
                  color: activeView === item ? 'white' : '#666',
                  border: 'none',
                  borderRadius: '6px',
                  textAlign: 'left',
                  marginBottom: '0.25rem',
                  cursor: 'pointer',
                  textTransform: 'capitalize',
                  fontSize: '0.875rem',
                  fontWeight: activeView === item ? '600' : '400'
                }}
              >
                {item}
              </button>
            ))}
          </div>
          
          <div style={{padding: '0 1rem'}}>
            <div style={{fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem'}}>SYSTEM</div>
            {['settings', 'integrations', 'security', 'logs'].map(item => (
              <button
                key={item}
                onClick={() => setActiveView(item)}
                style={{
                  width: '100%',
                  padding: '0.75rem 1rem',
                  background: activeView === item ? '#1a1a1a' : 'transparent',
                  color: activeView === item ? 'white' : '#666',
                  border: 'none',
                  borderRadius: '6px',
                  textAlign: 'left',
                  marginBottom: '0.25rem',
                  cursor: 'pointer',
                  textTransform: 'capitalize',
                  fontSize: '0.875rem',
                  fontWeight: activeView === item ? '600' : '400'
                }}
              >
                {item}
              </button>
            ))}
          </div>
        </aside>

        {/* Main Content */}
        <main style={{flex: 1, padding: '2rem', background: 'white'}}>
          {activeView === 'overview' && (
            <>
              {/* KPI Cards */}
              <div style={{marginBottom: '2rem'}}>
                <h1 style={{fontSize: '1.75rem', marginBottom: '1.5rem', color: '#1a1a1a'}}>
                  Performance Overview
                </h1>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
                  gap: '1rem'
                }}>
                  {Object.entries(metrics).map(([key, data]) => (
                    <div key={key} style={{
                      padding: '1.5rem',
                      background: '#fafafa',
                      borderRadius: '12px',
                      border: '1px solid #e5e5e7'
                    }}>
                      <div style={{fontSize: '0.75rem', color: '#666', marginBottom: '0.5rem', textTransform: 'uppercase'}}>
                        {key}
                      </div>
                      <div style={{fontSize: '1.75rem', fontWeight: '700', color: '#1a1a1a', marginBottom: '0.5rem'}}>
                        {data.value}
                      </div>
                      <div style={{
                        fontSize: '0.875rem',
                        color: data.trend === 'up' ? '#4caf50' : '#f44336',
                        display: 'flex',
                        alignItems: 'center',
                        gap: '0.25rem'
                      }}>
                        <span>{data.trend === 'up' ? '↑' : '↓'}</span>
                        {data.change}
                      </div>
                    </div>
                  ))}
                </div>
              </div>

              {/* Real-time Chart */}
              <div style={{
                marginBottom: '2rem',
                padding: '1.5rem',
                background: '#fafafa',
                borderRadius: '12px'
              }}>
                <h2 style={{fontSize: '1.25rem', marginBottom: '1.5rem', color: '#1a1a1a'}}>
                  Real-time Activity
                </h2>
                <div style={{
                  height: '300px',
                  background: 'white',
                  borderRadius: '8px',
                  padding: '1rem',
                  display: 'flex',
                  alignItems: 'flex-end',
                  justifyContent: 'space-around'
                }}>
                  {realtimeData.map((data, idx) => (
                    <div key={idx} style={{
                      display: 'flex',
                      flexDirection: 'column',
                      alignItems: 'center',
                      flex: 1
                    }}>
                      <div style={{
                        width: '100%',
                        maxWidth: '40px',
                        height: `${(data.users / 2500) * 250}px`,
                        background: '#1a1a1a',
                        borderRadius: '4px 4px 0 0',
                        marginBottom: '0.5rem'
                      }} />
                      <span style={{fontSize: '0.75rem', color: '#666'}}>{data.time}</span>
                    </div>
                  ))}
                </div>
              </div>

              {/* Tables Grid */}
              <div style={{
                display: 'grid',
                gridTemplateColumns: '1fr 1fr',
                gap: '2rem'
              }}>
                {/* Top Products */}
                <div style={{
                  padding: '1.5rem',
                  background: '#fafafa',
                  borderRadius: '12px'
                }}>
                  <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                    Top Products
                  </h3>
                  <table style={{width: '100%'}}>
                    <thead>
                      <tr style={{borderBottom: '2px solid #e5e5e7'}}>
                        <th style={{padding: '0.75rem', textAlign: 'left', fontSize: '0.75rem', color: '#666'}}>PRODUCT</th>
                        <th style={{padding: '0.75rem', textAlign: 'right', fontSize: '0.75rem', color: '#666'}}>SALES</th>
                        <th style={{padding: '0.75rem', textAlign: 'right', fontSize: '0.75rem', color: '#666'}}>REVENUE</th>
                        <th style={{padding: '0.75rem', textAlign: 'right', fontSize: '0.75rem', color: '#666'}}>GROWTH</th>
                      </tr>
                    </thead>
                    <tbody>
                      {topProducts.map((product, idx) => (
                        <tr key={idx} style={{borderBottom: '1px solid #e5e5e7'}}>
                          <td style={{padding: '0.75rem', fontSize: '0.875rem'}}>{product.name}</td>
                          <td style={{padding: '0.75rem', textAlign: 'right', fontSize: '0.875rem'}}>{product.sales}</td>
                          <td style={{padding: '0.75rem', textAlign: 'right', fontSize: '0.875rem', fontWeight: '600'}}>{product.revenue}</td>
                          <td style={{padding: '0.75rem', textAlign: 'right', fontSize: '0.875rem', color: '#4caf50'}}>{product.growth}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>

                {/* Recent Activity */}
                <div style={{
                  padding: '1.5rem',
                  background: '#fafafa',
                  borderRadius: '12px'
                }}>
                  <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                    Recent Activity
                  </h3>
                  <div style={{display: 'flex', flexDirection: 'column', gap: '1rem'}}>
                    {recentActivities.map((activity, idx) => (
                      <div key={idx} style={{
                        padding: '0.75rem',
                        background: 'white',
                        borderRadius: '8px',
                        display: 'flex',
                        justifyContent: 'space-between',
                        alignItems: 'center'
                      }}>
                        <div>
                          <div style={{fontSize: '0.875rem', color: '#1a1a1a', marginBottom: '0.25rem'}}>
                            {activity.message}
                          </div>
                          <div style={{fontSize: '0.75rem', color: '#666'}}>
                            {activity.time}
                          </div>
                        </div>
                        <div style={{
                          padding: '0.25rem 0.75rem',
                          background: activity.type === 'alert' ? '#fff3e0' : '#e8f5e9',
                          color: activity.type === 'alert' ? '#f57c00' : '#2e7d32',
                          borderRadius: '20px',
                          fontSize: '0.75rem',
                          fontWeight: '600'
                        }}>
                          {activity.value}
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              </div>

              {/* System Health */}
              <div style={{
                marginTop: '2rem',
                padding: '1.5rem',
                background: '#fafafa',
                borderRadius: '12px'
              }}>
                <h3 style={{fontSize: '1.125rem', marginBottom: '1rem', color: '#1a1a1a'}}>
                  System Health
                </h3>
                <div style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))',
                  gap: '1rem'
                }}>
                  {systemHealth.map((service, idx) => (
                    <div key={idx} style={{
                      padding: '1rem',
                      background: 'white',
                      borderRadius: '8px',
                      border: `2px solid ${service.status === 'operational' ? '#e8f5e9' : '#fff3e0'}`
                    }}>
                      <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '0.75rem'}}>
                        <div style={{fontSize: '0.875rem', fontWeight: '600', color: '#1a1a1a'}}>
                          {service.service}
                        </div>
                        <div style={{
                          width: '8px',
                          height: '8px',
                          borderRadius: '50%',
                          background: service.status === 'operational' ? '#4caf50' : '#ff9800'
                        }} />
                      </div>
                      <div style={{display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: '0.5rem'}}>
                        <div>
                          <div style={{fontSize: '0.75rem', color: '#666'}}>Status</div>
                          <div style={{fontSize: '0.875rem', fontWeight: '600', textTransform: 'capitalize'}}>
                            {service.status}
                          </div>
                        </div>
                        <div>
                          <div style={{fontSize: '0.75rem', color: '#666'}}>Uptime</div>
                          <div style={{fontSize: '0.875rem', fontWeight: '600'}}>
                            {service.uptime}
                          </div>
                        </div>
                        <div>
                          <div style={{fontSize: '0.75rem', color: '#666'}}>Latency</div>
                          <div style={{fontSize: '0.875rem', fontWeight: '600'}}>
                            {service.latency}
                          </div>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </>
          )}

          {/* Other views placeholder */}
          {activeView !== 'overview' && (
            <div style={{
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              minHeight: '400px',
              color: '#666'
            }}>
              <h2 style={{fontSize: '2rem', marginBottom: '1rem', color: '#1a1a1a', textTransform: 'capitalize'}}>
                {activeView}
              </h2>
              <p>This section would contain detailed {activeView} analytics and management tools.</p>
              <button style={{
                marginTop: '2rem',
                padding: '1rem 2rem',
                background: '#1a1a1a',
                color: 'white',
                border: 'none',
                borderRadius: '8px',
                cursor: 'pointer'
              }}>
                Configure {activeView} →
              </button>
            </div>
          )}
        </main>
      </div>
    </div>
  );
}