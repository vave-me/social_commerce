'use client';

import React, { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { useRouter } from 'next/navigation';
import { useSelector } from 'react-redux';
import { streamsApi, StreamType } from '@/api/client/streamsApi';
import StreamCard from '@/components/streams/StreamCard';
import styles from './StreamsPage.module.css';

const StreamsPageClient = ({ locale }) => {
  const t = useTranslations('Streams');
  const router = useRouter();
  const filters = useSelector(state => state.listingFilters);
  
  const [streams, setStreams] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [page, setPage] = useState(1);
  const [hasMore, setHasMore] = useState(true);
  const [selectedCategory, setSelectedCategory] = useState('all');

  useEffect(() => {
    fetchStreams();
  }, [filters, selectedCategory]);

  const fetchStreams = async (loadMore = false) => {
    try {
      setLoading(true);
      const currentPage = loadMore ? page + 1 : 1;
      
      const streamFilters = {};
      if (selectedCategory === 'live') {
        streamFilters.stream_type = StreamType.LIVE;
      } else if (selectedCategory === 'sports') {
        streamFilters.stream_type = StreamType.SPORTS;
      } else if (selectedCategory !== 'all') {
        streamFilters.genre = selectedCategory;
      }
      
      const response = await streamsApi.getCatalog({
        page: currentPage,
        page_size: 12,
        filters: streamFilters
      });

      if (loadMore) {
        setStreams(prev => [...prev, ...(response.streams || [])]);
      } else {
        setStreams(response.streams || []);
      }
      
      setPage(currentPage);
      setHasMore(response.has_more || false);
    } catch (err) {
      console.error('Error fetching streams:', err);
      setError('Failed to load streams');
    } finally {
      setLoading(false);
    }
  };

  const handleLoadMore = () => {
    if (!loading && hasMore) {
      fetchStreams(true);
    }
  };

  const categoryFilters = [
    { value: 'all', label: 'All Streams' },
    { value: 'live', label: 'Live Now' },
    { value: 'sports', label: 'Sports' },
    { value: 'highlights', label: 'Highlights' },
    { value: 'analysis', label: 'Analysis' },
    { value: 'documentaries', label: 'Documentaries' },
  ];

  return (
    <div className={styles.streamsPage}>
      <div className={styles.heroSection}>
        <div className={styles.container}>
          <h1 className={styles.heroTitle}>Video Streams</h1>
          <p className={styles.heroSubtitle}>
            Watch live matches, highlights, and exclusive content
          </p>
        </div>
      </div>

      <div className={styles.filterSection}>
        <div className={styles.container}>
          <div className={styles.categoryFilters}>
            {categoryFilters.map(filter => (
              <button
                key={filter.value}
                className={`${styles.filterButton} ${
                  selectedCategory === filter.value ? styles.active : ''
                }`}
                onClick={() => setSelectedCategory(filter.value)}
              >
                {filter.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      <div className={styles.mainContent}>
        <div className={styles.container}>
          {loading && streams.length === 0 ? (
            <div className={styles.loading}>
              <div className={styles.spinner}></div>
              <p>Loading streams...</p>
            </div>
          ) : error ? (
            <div className={styles.error}>
              <p>{error}</p>
              <button onClick={() => fetchStreams()}>Try Again</button>
            </div>
          ) : streams.length === 0 ? (
            <div className={styles.empty}>
              <h2>No streams found</h2>
              <p>Check back later for new content</p>
            </div>
          ) : (
            <>
              <div className={styles.streamGrid}>
                {streams.map(stream => (
                  <StreamCard key={stream.id} stream={stream} />
                ))}
              </div>
              
              {hasMore && (
                <div className={styles.loadMore}>
                  <button
                    className={styles.loadMoreButton}
                    onClick={handleLoadMore}
                    disabled={loading}
                  >
                    {loading ? 'Loading...' : 'Load More Streams'}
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

export default StreamsPageClient;