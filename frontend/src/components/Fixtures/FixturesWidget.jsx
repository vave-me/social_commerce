'use client';

import React, { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { ticketsApi } from '@/api/client/ticketsApi';
import styles from './FixturesWidget.module.css';

const FixturesWidget = ({ limit = 5, showDate = true }) => {
  const t = useTranslations('Fixtures');
  const [fixtures, setFixtures] = useState([]);
  const [loading, setLoading] = useState(true);
  const [selectedDate, setSelectedDate] = useState('today');

  useEffect(() => {
    fetchFixtures();
  }, [selectedDate]);

  const fetchFixtures = async () => {
    try {
      setLoading(true);
      const daysAhead = selectedDate === 'today' ? 1 : selectedDate === 'tomorrow' ? 2 : 7;
      
      const response = await ticketsApi.getUpcomingMatches({
        days_ahead: daysAhead,
        page: 1,
        page_size: limit
      });
      
      setFixtures(response.matches || []);
    } catch (error) {
      console.error('Error fetching fixtures:', error);
      setFixtures([]);
    } finally {
      setLoading(false);
    }
  };

  const formatTime = (dateString) => {
    const date = new Date(dateString);
    return date.toLocaleTimeString('en-GB', { 
      hour: '2-digit', 
      minute: '2-digit',
      hour12: false 
    });
  };

  const formatDate = (dateString) => {
    const date = new Date(dateString);
    const today = new Date();
    const tomorrow = new Date(today);
    tomorrow.setDate(tomorrow.getDate() + 1);
    
    if (date.toDateString() === today.toDateString()) {
      return 'Today';
    } else if (date.toDateString() === tomorrow.toDateString()) {
      return 'Tomorrow';
    } else {
      return date.toLocaleDateString('en-GB', { 
        weekday: 'short',
        day: 'numeric',
        month: 'short'
      });
    }
  };

  const getMatchStatus = (match) => {
    const now = new Date();
    const matchDate = new Date(match.match_date);
    
    if (match.status === 4) { // IN_PROGRESS
      return { text: 'LIVE', className: styles.live };
    } else if (match.status === 5) { // COMPLETED
      return { text: 'FT', className: styles.finished };
    } else if (matchDate < now) {
      return { text: formatTime(match.match_date), className: styles.time };
    } else {
      return { text: formatTime(match.match_date), className: styles.time };
    }
  };

  if (loading) {
    return (
      <div className={styles.fixturesWidget}>
        <div className={styles.loading}>
          <div className={styles.spinner}></div>
        </div>
      </div>
    );
  }

  return (
    <div className={styles.fixturesWidget}>
      <div className={styles.header}>
        <h3 className={styles.title}>Fixtures</h3>
        {showDate && (
          <div className={styles.dateSelector}>
            <button 
              className={selectedDate === 'today' ? styles.active : ''}
              onClick={() => setSelectedDate('today')}
            >
              Today
            </button>
            <button 
              className={selectedDate === 'tomorrow' ? styles.active : ''}
              onClick={() => setSelectedDate('tomorrow')}
            >
              Tomorrow
            </button>
            <button 
              className={selectedDate === 'week' ? styles.active : ''}
              onClick={() => setSelectedDate('week')}
            >
              This Week
            </button>
          </div>
        )}
      </div>

      <div className={styles.fixturesList}>
        {fixtures.length === 0 ? (
          <div className={styles.noFixtures}>
            No fixtures scheduled
          </div>
        ) : (
          fixtures.map((match) => {
            const status = getMatchStatus(match);
            return (
              <div key={match.id} className={styles.fixture}>
                <div className={styles.teams}>
                  <div className={styles.homeTeam}>
                    <span className={styles.teamName}>{match.home_team?.name}</span>
                    {match.home_team?.logo_url && (
                      <img 
                        src={match.home_team.logo_url} 
                        alt={match.home_team.name}
                        className={styles.teamLogo}
                      />
                    )}
                  </div>
                  
                  <div className={status.className}>
                    {status.text}
                  </div>
                  
                  <div className={styles.awayTeam}>
                    {match.away_team?.logo_url && (
                      <img 
                        src={match.away_team.logo_url} 
                        alt={match.away_team.name}
                        className={styles.teamLogo}
                      />
                    )}
                    <span className={styles.teamName}>{match.away_team?.name}</span>
                  </div>
                </div>
                
                {showDate && (
                  <div className={styles.matchInfo}>
                    <span className={styles.date}>{formatDate(match.match_date)}</span>
                    <span className={styles.competition}>{match.competition_name}</span>
                  </div>
                )}
              </div>
            );
          })
        )}
      </div>

      <a href="/games" className={styles.viewAll}>
        View all fixtures
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <path d="M5 12h14M12 5l7 7-7 7"/>
        </svg>
      </a>
    </div>
  );
};

export default FixturesWidget;