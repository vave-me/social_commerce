import React from 'react';
import { getTranslations } from 'next-intl/server';
import StreamStartClient from './StreamStartClient';
import styles from './StreamStart.module.css';

export async function generateMetadata({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Streams' });
  
  return {
    title: t('startStreamTitle', { default: 'Start Live Stream - premier-goal' }),
    description: t('startStreamDescription', { 
      default: 'Go live and share your content with the world. Stream sports, gaming, or any content directly from your browser.' 
    }),
  };
}

export default async function StreamStartPage({ params }) {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'Streams' });
  
  return (
    <div className={styles.container}>
      <StreamStartClient locale={locale} />
    </div>
  );
}