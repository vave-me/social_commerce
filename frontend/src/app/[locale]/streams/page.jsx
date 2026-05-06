import React from 'react';
import { getTranslations } from 'next-intl/server';
import StreamsPageClient from './StreamsPageClient';
import styles from './page.module.css';

export const revalidate = 60; // ISR every 60 seconds

export async function generateMetadata({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Streams' });
  
  return {
    title: t('title', { default: 'Live Streams & Highlights - premier-goal' }),
    description: t('description', { 
      default: 'Watch live Premier League matches, highlights, analysis, and exclusive content. Never miss a moment of the action.' 
    }),
  };
}

export default async function StreamsPage({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Streams' });
  
  return (
    <div className={styles.pageContainer}>
      <StreamsPageClient locale={locale} />
    </div>
  );
}