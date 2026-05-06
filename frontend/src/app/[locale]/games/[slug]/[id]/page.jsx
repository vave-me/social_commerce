import React from 'react';
import { getTranslations } from 'next-intl/server';
import MatchDetailClient from './MatchDetailClient';

export const revalidate = 60; // ISR every 60 seconds
export const dynamic = 'force-dynamic';
export const dynamicParams = true;

export async function generateMetadata({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Games' });
  
  return {
    title: t('title', { default: 'Match Details - premier-goal' }),
    description: t('description', { default: 'View match details and buy tickets' })
  };
}

export default async function MatchDetailPage({ params }) {
  const { locale, id } = await params;
  
  return <MatchDetailClient locale={locale} matchId={id} />;
}