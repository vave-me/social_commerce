"use client";

import React, { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import {
  ArrowLeft,
  BarChart3,
  TrendingUp,
  ShoppingBag,
  Users,
  Eye,
  MousePointer,
  Package,
  DollarSign,
  Calendar,
  Download,
  RefreshCw,
  Filter,
  ChevronDown
} from 'lucide-react';
import { useAuth } from '@/context/AuthContext';
import { useUserRole } from '@/hooks/useUserRole';
import ErrorBoundary from '@/components/Utils/ErrorBoundary';
import styles from './MerchantAnalytics.module.css';

const MerchantAnalytics = () => {
  let t;
  try {
    t = useTranslations('MerchantAnalytics');
  } catch (e) {
    t = (key, options) => options?.defaultValue || key;
  }

  const router = useRouter();
  const { user } = useAuth();
  const { isAdmin } = useUserRole();
  const [dateRange, setDateRange] = useState('7d');
  const [loading, setLoading] = useState(false);

  // Mock analytics data
  const analyticsData = {
    overview: {
      impressions: 125420,
      clicks: 8965,
      ctr: 7.14,
      conversions: 342,
      conversionRate: 3.82,
      revenue: 45678.90,
      avgOrderValue: 133.56,
      products: 1247
    },
    trends: {
      impressions: '+12.5%',
      clicks: '+8.3%',
      conversions: '+15.7%',
      revenue: '+21.2%'
    }
  };

  if (!isAdmin) {
    return (
      <div className={styles.container}>
        <div className={styles.errorState}>
          <h2>{t('accessDenied', { defaultValue: 'Access Denied' })}</h2>
          <p>{t('adminRequired', { defaultValue: 'You need admin privileges to access merchant analytics.' })}</p>
        </div>
      </div>
    );
  }

  const handleRefresh = () => {
    setLoading(true);
    setTimeout(() => setLoading(false), 1500);
  };

  const handleExport = () => {
    console.log('Exporting analytics data...');
  };

  return (
    <ErrorBoundary>
      <div className={styles.container}>
        <div className={styles.header}>
          <div className={styles.headerLeft}>
            <button 
              className={styles.backButton}
              onClick={() => router.push('/admin/merchant')}
            >
              <ArrowLeft size={16} />
              {t('backToMerchant', { defaultValue: 'Back to Merchant Center' })}
            </button>
            <div>
              <h1 className={styles.title}>
                <BarChart3 size={28} />
                {t('title', { defaultValue: 'Merchant Analytics' })}
              </h1>
              <p className={styles.subtitle}>
                {t('subtitle', { defaultValue: 'Google Merchant Center performance insights and metrics' })}
              </p>
            </div>
          </div>
          
          <div className={styles.headerActions}>
            <select 
              className={styles.dateRangeSelect}
              value={dateRange}
              onChange={(e) => setDateRange(e.target.value)}
            >
              <option value="7d">Last 7 days</option>
              <option value="30d">Last 30 days</option>
              <option value="90d">Last 90 days</option>
              <option value="custom">Custom range</option>
            </select>
            
            <button className={styles.actionButton} onClick={handleRefresh}>
              <RefreshCw size={18} className={loading ? styles.spinning : ''} />
              {t('refresh', { defaultValue: 'Refresh' })}
            </button>
            
            <button className={styles.primaryButton} onClick={handleExport}>
              <Download size={18} />
              {t('export', { defaultValue: 'Export Report' })}
            </button>
          </div>
        </div>

        {/* Key Metrics Grid */}
        <div className={styles.metricsGrid}>
          <div className={styles.metricCard}>
            <div className={styles.metricHeader}>
              <Eye size={20} className={styles.metricIcon} />
              <span className={styles.metricLabel}>Impressions</span>
            </div>
            <div className={styles.metricValue}>
              {analyticsData.overview.impressions.toLocaleString()}
            </div>
            <div className={styles.metricTrend}>
              <TrendingUp size={16} />
              <span>{analyticsData.trends.impressions}</span>
            </div>
          </div>

          <div className={styles.metricCard}>
            <div className={styles.metricHeader}>
              <MousePointer size={20} className={styles.metricIcon} />
              <span className={styles.metricLabel}>Clicks</span>
            </div>
            <div className={styles.metricValue}>
              {analyticsData.overview.clicks.toLocaleString()}
            </div>
            <div className={styles.metricTrend}>
              <TrendingUp size={16} />
              <span>{analyticsData.trends.clicks}</span>
            </div>
          </div>

          <div className={styles.metricCard}>
            <div className={styles.metricHeader}>
              <ShoppingBag size={20} className={styles.metricIcon} />
              <span className={styles.metricLabel}>Conversions</span>
            </div>
            <div className={styles.metricValue}>
              {analyticsData.overview.conversions.toLocaleString()}
            </div>
            <div className={styles.metricTrend}>
              <TrendingUp size={16} />
              <span>{analyticsData.trends.conversions}</span>
            </div>
          </div>

          <div className={styles.metricCard}>
            <div className={styles.metricHeader}>
              <DollarSign size={20} className={styles.metricIcon} />
              <span className={styles.metricLabel}>Revenue</span>
            </div>
            <div className={styles.metricValue}>
              ${analyticsData.overview.revenue.toLocaleString()}
            </div>
            <div className={styles.metricTrend}>
              <TrendingUp size={16} />
              <span>{analyticsData.trends.revenue}</span>
            </div>
          </div>
        </div>

        {/* Performance Metrics */}
        <div className={styles.performanceSection}>
          <h2 className={styles.sectionTitle}>Performance Metrics</h2>
          <div className={styles.performanceGrid}>
            <div className={styles.performanceCard}>
              <div className={styles.performanceLabel}>Click-Through Rate</div>
              <div className={styles.performanceValue}>{analyticsData.overview.ctr}%</div>
              <div className={styles.performanceBar}>
                <div 
                  className={styles.performanceBarFill} 
                  style={{ width: `${analyticsData.overview.ctr * 10}%` }}
                />
              </div>
            </div>

            <div className={styles.performanceCard}>
              <div className={styles.performanceLabel}>Conversion Rate</div>
              <div className={styles.performanceValue}>{analyticsData.overview.conversionRate}%</div>
              <div className={styles.performanceBar}>
                <div 
                  className={styles.performanceBarFill} 
                  style={{ width: `${analyticsData.overview.conversionRate * 20}%` }}
                />
              </div>
            </div>

            <div className={styles.performanceCard}>
              <div className={styles.performanceLabel}>Avg. Order Value</div>
              <div className={styles.performanceValue}>${analyticsData.overview.avgOrderValue}</div>
            </div>

            <div className={styles.performanceCard}>
              <div className={styles.performanceLabel}>Active Products</div>
              <div className={styles.performanceValue}>{analyticsData.overview.products}</div>
            </div>
          </div>
        </div>

        {/* Charts Placeholder */}
        <div className={styles.chartsSection}>
          <div className={styles.chartCard}>
            <h3 className={styles.chartTitle}>Traffic Trends</h3>
            <div className={styles.chartPlaceholder}>
              <BarChart3 size={48} />
              <p>Chart visualization coming soon</p>
            </div>
          </div>

          <div className={styles.chartCard}>
            <h3 className={styles.chartTitle}>Top Products</h3>
            <div className={styles.chartPlaceholder}>
              <Package size={48} />
              <p>Product performance data coming soon</p>
            </div>
          </div>
        </div>
      </div>
    </ErrorBoundary>
  );
};

export default MerchantAnalytics;