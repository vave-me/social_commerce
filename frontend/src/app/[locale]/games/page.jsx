import React from 'react';
import { getTranslations } from 'next-intl/server';
import GamesPageClient from './GamesPageClient';
import styles from './page.module.css';

export const revalidate = 60; // ISR every 60 seconds

export async function generateMetadata({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Games' });
  
  return {
    title: t('title', { default: 'Premier League Matches & Tickets - premier-goal' }),
    description: t('description', { 
      default: 'Browse upcoming Premier League matches, buy tickets, and never miss a game. Find the best seats at the best prices.' 
    }),
  };
}

export default async function GamesPage({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Games' });
  
  return (
    <div className={styles.pageContainer}>
      <GamesPageClient locale={locale} />
    </div>
  );
}