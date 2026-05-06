"use client";
import React, { memo } from 'react';
import Link from 'next/link';
import { Calendar, MapPin, Users, Tag, Clock } from '@/icons';
import styles from './MatchCard.module.css';

const MatchCard = memo(({ match }) => {
    // Extract match data with defaults
    const {
        id,
        homeTeam = 'Home Team',
        awayTeam = 'Away Team',
        homeTeamLogo,
        awayTeamLogo,
        competition = 'Premier League',
        venue = 'Stadium',
        date,
        time,
        kickoffTime,
        matchStatus = 'upcoming',
        homeScore,
        awayScore,
        ticketsAvailable = 0,
        minPrice = 0,
        maxPrice = 0,
        slug = 'match'
    } = match || {};

    // Format date and time
    const formattedDate = date ? new Date(date).toLocaleDateString('en-GB', {
        weekday: 'short',
        day: 'numeric',
        month: 'short'
    }) : '';

    const formattedTime = time || kickoffTime || '15:00';

    // Determine match status display
    const getMatchStatus = () => {
        switch (matchStatus) {
            case 'live':
                return { text: 'LIVE', className: styles.live };
            case 'finished':
                return { text: 'FT', className: styles.finished };
            case 'upcoming':
            default:
                return { text: formattedTime, className: styles.upcoming };
        }
    };

    const status = getMatchStatus();

    return (
        <div className={styles.card}>
            {/* Competition Badge */}
            <div className={styles.competitionBadge}>
                {competition}
            </div>

            {/* Match Info */}
            <div className={styles.matchInfo}>
                {/* Teams Section */}
                <div className={styles.teamsSection}>
                    {/* Home Team */}
                    <div className={styles.team}>
                        <div className={styles.teamLogo}>
                            {homeTeamLogo ? (
                                <img src={homeTeamLogo} alt={homeTeam} />
                            ) : (
                                <div className={styles.logoPlaceholder}>{homeTeam.charAt(0)}</div>
                            )}
                        </div>
                        <span className={styles.teamName}>{homeTeam}</span>
                    </div>

                    {/* Match Status/Score */}
                    <div className={styles.matchStatus}>
                        {matchStatus === 'finished' ? (
                            <div className={styles.score}>
                                <span>{homeScore || 0}</span>
                                <span className={styles.scoreSeparator}>-</span>
                                <span>{awayScore || 0}</span>
                            </div>
                        ) : (
                            <div className={`${styles.statusBadge} ${status.className}`}>
                                {status.text}
                            </div>
                        )}
                    </div>

                    {/* Away Team */}
                    <div className={styles.team}>
                        <div className={styles.teamLogo}>
                            {awayTeamLogo ? (
                                <img src={awayTeamLogo} alt={awayTeam} />
                            ) : (
                                <div className={styles.logoPlaceholder}>{awayTeam.charAt(0)}</div>
                            )}
                        </div>
                        <span className={styles.teamName}>{awayTeam}</span>
                    </div>
                </div>

                {/* Match Details */}
                <div className={styles.matchDetails}>
                    <div className={styles.detailItem}>
                        <Calendar size={14} />
                        <span>{formattedDate}</span>
                    </div>
                    <div className={styles.detailItem}>
                        <MapPin size={14} />
                        <span>{venue}</span>
                    </div>
                </div>
            </div>

            {/* Tickets Section */}
            {ticketsAvailable > 0 && (
                <div className={styles.ticketsSection}>
                    <div className={styles.ticketInfo}>
                        <div className={styles.availability}>
                            <Tag size={16} />
                            <span>{ticketsAvailable} tickets available</span>
                        </div>
                        <div className={styles.priceRange}>
                            From £{minPrice} - £{maxPrice}
                        </div>
                    </div>
                    <Link href={`/games/${slug}/${id}`} className={styles.buyButton}>
                        Buy Tickets
                    </Link>
                </div>
            )}
        </div>
    );
});

MatchCard.displayName = 'MatchCard';

export default MatchCard;