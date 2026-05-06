'use client';

import React, { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useLocale, useTranslations } from 'next-intl';
import { ticketsApi } from '@/api/client/ticketsApi';
import { streamsApi } from '@/api/client/streamsApi';
import MatchCard from '../matches/MatchCard';
import StreamCard from '../streams/StreamCard';
import styles from './PremierLeagueHome.module.css';

const PremierLeagueHome = () => {
  const t = useTranslations('HomePage');
  const router = useRouter();
  const locale = useLocale();
  
  const [upcomingMatches, setUpcomingMatches] = useState([]);
  const [liveStreams, setLiveStreams] = useState([]);
  const [highlights, setHighlights] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    fetchHomePageData();
  }, []);

  const fetchHomePageData = async () => {
    try {
      setLoading(true);
      
      // Fetch upcoming matches
      const matchesResponse = await ticketsApi.getUpcomingMatches({
        days_ahead: 30,
        page: 1,
        page_size: 6
      });
      setUpcomingMatches(matchesResponse.matches || []);

      // Fetch live streams (sports type)
      const liveResponse = await streamsApi.searchStreams({
        filters: {
          stream_type: 7, // Sports
          access_type: 0  // All types
        }
      });
      setLiveStreams(liveResponse.streams?.slice(0, 4) || []);

      // Fetch highlights/featured videos
      const highlightsResponse = await streamsApi.getCatalog({
        filters: {
          stream_type: 7, // Sports
          sort_by: 'view_count',
          page_size: 8
        }
      });
      setHighlights(highlightsResponse.streams || []);

    } catch (err) {
      console.error('Error fetching homepage data:', err);
      setError('Failed to load content');
    } finally {
      setLoading(false);
    }
  };

  const handleViewAllMatches = () => {
    router.push(`/${locale}/games`);
  };

  const handleViewAllStreams = () => {
    router.push(`/${locale}/streams`);
  };

  if (loading) {
    return (
      <div className={styles.loading}>
        <div className={styles.spinner}></div>
      </div>
    );
  }

  return (
    <div className={styles.homePage}>
      {/* Hero Section */}
      <section className={styles.heroSection}>
        <div className={styles.container}>
          <h1 className={styles.heroTitle}>premier-goal</h1>
          <p className={styles.heroSubtitle}>
            Your Premier Sports Hub - Live Matches, Tickets & Streams
          </p>
          <div className={styles.heroButtons}>
            <button 
              className={styles.primaryButton}
              onClick={handleViewAllMatches}
            >
              View Matches
            </button>
            <button 
              className={styles.secondaryButton}
              onClick={handleViewAllStreams}
            >
              Watch Live
            </button>
          </div>
        </div>
      </section>

      {/* Upcoming Matches Section */}
      {upcomingMatches.length > 0 && (
        <section className={styles.section}>
          <div className={styles.container}>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>Upcoming Matches</h2>
              <button 
                className={styles.viewAllButton}
                onClick={handleViewAllMatches}
              >
                View All
              </button>
            </div>
            <div className={styles.matchGrid}>
              {upcomingMatches.map(match => (
                <MatchCard key={match.id} match={match} />
              ))}
            </div>
          </div>
        </section>
      )}

      {/* Live Streams Section */}
      {liveStreams.length > 0 && (
        <section className={`${styles.section} ${styles.darkSection}`}>
          <div className={styles.container}>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>Live Now</h2>
              <button 
                className={styles.viewAllButton}
                onClick={() => router.push(`/${locale}/streams?type=live`)}
              >
                View All
              </button>
            </div>
            <div className={styles.streamGrid}>
              {liveStreams.map(stream => (
                <StreamCard key={stream.id} stream={stream} />
              ))}
            </div>
          </div>
        </section>
      )}

      {/* Highlights Section */}
      {highlights.length > 0 && (
        <section className={styles.section}>
          <div className={styles.container}>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>Match Highlights</h2>
              <button 
                className={styles.viewAllButton}
                onClick={() => router.push(`/${locale}/streams?category=highlights`)}
              >
                View All
              </button>
            </div>
            <div className={styles.streamGrid}>
              {highlights.map(stream => (
                <StreamCard key={stream.id} stream={stream} />
              ))}
            </div>
          </div>
        </section>
      )}

      {/* Quick Links Section */}
      <section className={styles.quickLinksSection}>
        <div className={styles.container}>
          <div className={styles.quickLinks}>
            <div 
              className={styles.quickLink}
              onClick={() => router.push(`/${locale}/games?competition=premier-league`)}
            >
              <div className={styles.quickLinkIcon}>🏆</div>
              <h3>Premier League</h3>
              <p>View all Premier League matches</p>
            </div>
            <div 
              className={styles.quickLink}
              onClick={() => router.push(`/${locale}/games?competition=champions-league`)}
            >
              <div className={styles.quickLinkIcon}>⚽</div>
              <h3>Champions League</h3>
              <p>European football at its finest</p>
            </div>
            <div 
              className={styles.quickLink}
              onClick={() => router.push(`/${locale}/streams?category=analysis`)}
            >
              <div className={styles.quickLinkIcon}>📊</div>
              <h3>Match Analysis</h3>
              <p>Expert insights and breakdowns</p>
            </div>
            <div 
              className={styles.quickLink}
              onClick={() => router.push(`/${locale}/tickets/season`)}
            >
              <div className={styles.quickLinkIcon}>🎟️</div>
              <h3>Season Tickets</h3>
              <p>Get your season pass today</p>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
};

export default PremierLeagueHome;