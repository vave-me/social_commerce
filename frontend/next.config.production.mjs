import createNextIntlPlugin from 'next-intl/plugin';
import withBundleAnalyzer from '@next/bundle-analyzer';

const withNextIntl = createNextIntlPlugin();

/** @type {import('next').NextConfig} */
const nextConfig = {
  // Production optimizations
  reactStrictMode: true,
  poweredByHeader: false,
  compress: true,
  
  // Image optimization
  images: {
    domains: [
      'localhost',
      'premier-goal.com', // Add your production domain
    ],
    formats: ['image/avif', 'image/webp'],
    minimumCacheTTL: 60 * 60 * 24 * 365, // 1 year
  },
  
  // Performance optimizations
  compiler: {
    removeConsole: {
      exclude: ['error', 'warn'],
    },
  },
  
  // Security headers
  async headers() {
    return [
      {
        source: '/:path*',
        headers: [
          {
            key: 'X-DNS-Prefetch-Control',
            value: 'on'
          },
          {
            key: 'X-XSS-Protection',
            value: '1; mode=block'
          },
          {
            key: 'X-Frame-Options',
            value: 'SAMEORIGIN'
          },
          {
            key: 'X-Content-Type-Options',
            value: 'nosniff'
          },
          {
            key: 'Referrer-Policy',
            value: 'origin-when-cross-origin'
          },
          {
            key: 'Permissions-Policy',
            value: 'camera=(), microphone=(), geolocation=()'
          },
          {
            key: 'Strict-Transport-Security',
            value: 'max-age=31536000; includeSubDomains'
          }
        ]
      }
    ];
  },
  
  // Redirects for old routes
  async redirects() {
    return [
      {
        source: '/products/:path*',
        destination: '/marketplace/:path*',
        permanent: true,
      },
      {
        source: '/services/:path*',
        destination: '/games/:path*',
        permanent: true,
      },
    ];
  },
  
  // Environment-specific settings
  env: {
    NEXT_PUBLIC_ENVIRONMENT: 'production',
  },
  
  // Build output
  output: 'standalone',
  
  // Experimental features for production
  experimental: {
    optimizeCss: true,
    optimizePackageImports: [
      'lucide-react',
      'react-icons',
      '@tanstack/react-query',
      'react-hook-form',
    ],
  },
};

// Wrap with bundle analyzer if ANALYZE is set
const config = process.env.ANALYZE === 'true' 
  ? withBundleAnalyzer({ enabled: true })(nextConfig)
  : nextConfig;

// Apply next-intl plugin
export default withNextIntl(config);