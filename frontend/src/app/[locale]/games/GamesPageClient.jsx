'use client';

import React, { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { useRouter } from 'next/navigation';
import { useSelector } from 'react-redux';
import { ticketsApi, CompetitionType } from '@/api/client/ticketsApi';
import MatchCard from '@/components/matches/MatchCard';
import styles from './GamesPage.module.css';

const GamesPageClient = ({ locale }) => {
  const t = useTranslations('Games');
  const router = useRouter();
  const filters = useSelector(state => state.listingFilters);
  
  const [matches, setMatches] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [page, setPage] = useState(1);
  const [hasMore, setHasMore] = useState(true);
  const [selectedCompetition, setSelectedCompetition] = useState(null);

  useEffect(() => {
    fetchMatches();
  }, [filters, selectedCompetition]);

  const fetchMatches = async (loadMore = false) => {
    try {
      setLoading(true);
      const currentPage = loadMore ? page + 1 : 1;
      
      const response = await ticketsApi.getUpcomingMatches({
        page: currentPage,
        page_size: 12,
        competition_type: selectedCompetition,
        days_ahead: 90,
      });

      if (loadMore) {
        setMatches(prev => [...prev, ...(response.matches || [])]);
      } else {
        setMatches(response.matches || []);
      }
      
      setPage(currentPage);
      setHasMore(response.matches?.length === 12);
    } catch (err) {
      console.error('Error fetching matches:', err);
      setError('Failed to load matches');
    } finally {
      setLoading(false);
    }
  };

  const handleLoadMore = () => {
    if (!loading && hasMore) {
      fetchMatches(true);
    }
  };

  const competitionFilters = [
    { value: null, label: 'All Competitions' },
    { value: CompetitionType.LEAGUE, label: 'Premier League' },
    { value: CompetitionType.CHAMPIONS_LEAGUE, label: 'Champions League' },
    { value: CompetitionType.CUP, label: 'FA Cup' },
    { value: CompetitionType.EUROPA_LEAGUE, label: 'Europa League' },
    { value: CompetitionType.INTERNATIONAL, label: 'International' },
  ];

  return (
    <div className={styles.gamesPage}>
      <div className={styles.heroSection}>
        <div className={styles.container}>
          <h1 className={styles.heroTitle}>Upcoming Matches</h1>
          <p className={styles.heroSubtitle}>
            Get your tickets for the biggest games in football
          </p>
        </div>
      </div>

      <div className={styles.filterSection}>
        <div className={styles.container}>
          <div className={styles.competitionFilters}>
            {competitionFilters.map(filter => (
              <button
                key={filter.value || 'all'}
                className={`${styles.filterButton} ${
                  selectedCompetition === filter.value ? styles.active : ''
                }`}
                onClick={() => setSelectedCompetition(filter.value)}
              >
                {filter.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      <div className={styles.mainContent}>
        <div className={styles.container}>
          {loading && matches.length === 0 ? (
            <div className={styles.loading}>
              <div className={styles.spinner}></div>
              <p>Loading matches...</p>
            </div>
          ) : error ? (
            <div className={styles.error}>
              <p>{error}</p>
              <button onClick={() => fetchMatches()}>Try Again</button>
            </div>
          ) : matches.length === 0 ? (
            <div className={styles.empty}>
              <h2>No matches found</h2>
              <p>Check back later for upcoming fixtures</p>
            </div>
          ) : (
            <>
              <div className={styles.matchGrid}>
                {matches.map(match => (
                  <MatchCard key={match.id} match={match} />
                ))}
              </div>
              
              {hasMore && (
                <div className={styles.loadMore}>
                  <button
                    className={styles.loadMoreButton}
                    onClick={handleLoadMore}
                    disabled={loading}
                  >
                    {loading ? 'Loading...' : 'Load More Matches'}
                  </button>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  );
};

export default GamesPageClient;