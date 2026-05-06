import React from 'react';
import { getTranslations } from 'next-intl/server';
import StreamDetailClient from './StreamDetailClient';

export const revalidate = 60; // ISR every 60 seconds
export const dynamic = 'force-dynamic';
export const dynamicParams = true;

export async function generateMetadata({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Streams' });
  
  return {
    title: t('title', { default: 'Stream Details - premier-goal' }),
    description: t('description', { default: 'Watch live sports and highlights' })
  };
}

export default async function StreamDetailPage({ params }) {
  const { locale, id } = await params;
  
  return <StreamDetailClient locale={locale} streamId={id} />;
}