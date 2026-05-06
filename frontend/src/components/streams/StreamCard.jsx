"use client";
import React, { memo } from 'react';
import Link from 'next/link';
import { Play, Users, Clock, Calendar, Tv, Star } from '@/icons';
import styles from './StreamCard.module.css';

const StreamCard = memo(({ stream }) => {
    // Extract stream data with defaults matching API response
    const {
        id,
        title = 'Live Stream',
        description,
        thumbnailUrl,
        thumbnail = thumbnailUrl, // Support both naming conventions
        competition = '',
        homeTeam,
        awayTeam,
        startTime,
        duration = 0,
        viewCount = 0,
        viewerCount = viewCount, // Support both naming conventions
        rating = 0,
        isLive = false,
        isNew = false,
        hasAccess = true,
        accessType,
        isPremium = accessType === 'SUBSCRIPTION' || accessType === 'PPV',
        contentRating = 'CONTENT_RATING_UNSPECIFIED',
        quality = 'HD',
        slug = 'stream'
    } = stream || {};

    // Format viewer count
    const formatViewers = (count) => {
        if (count >= 1000000) return `${(count / 1000000).toFixed(1)}M`;
        if (count >= 1000) return `${(count / 1000).toFixed(1)}K`;
        return count.toString();
    };

    // Format duration
    const formatDuration = (minutes) => {
        if (!minutes) return '';
        const hours = Math.floor(minutes / 60);
        const mins = minutes % 60;
        return hours > 0 ? `${hours}h ${mins}m` : `${mins}m`;
    };

    // Format date
    const formattedDate = startTime ? new Date(startTime).toLocaleDateString('en-GB', {
        day: 'numeric',
        month: 'short',
        hour: '2-digit',
        minute: '2-digit'
    }) : '';

    return (
        <div className={styles.card}>
            {/* Thumbnail Section */}
            <div className={styles.thumbnailContainer}>
                {thumbnail ? (
                    <img src={thumbnail} alt={title} className={styles.thumbnail} />
                ) : (
                    <div className={styles.thumbnailPlaceholder}>
                        <Tv size={48} />
                    </div>
                )}
                
                {/* Badges */}
                <div className={styles.badges}>
                    {isLive && (
                        <div className={styles.liveBadge}>
                            <span className={styles.liveDot}></span>
                            LIVE
                        </div>
                    )}
                    {isPremium && (
                        <div className={styles.premiumBadge}>
                            <Star size={12} />
                            PREMIUM
                        </div>
                    )}
                    <div className={styles.qualityBadge}>
                        {quality}
                    </div>
                </div>

                {/* Play Overlay */}
                <Link href={`/streams/${slug}/${id}`} className={styles.playOverlay}>
                    <div className={styles.playButton}>
                        <Play size={24} fill="currentColor" />
                    </div>
                </Link>

                {/* Duration */}
                {duration && !isLive && (
                    <div className={styles.duration}>
                        {formatDuration(duration)}
                    </div>
                )}
            </div>

            {/* Content Section */}
            <div className={styles.content}>
                {/* Competition */}
                <div className={styles.competition}>
                    {competition}
                </div>

                {/* Title */}
                <h3 className={styles.title}>
                    {homeTeam && awayTeam ? (
                        `${homeTeam} vs ${awayTeam}`
                    ) : (
                        title
                    )}
                </h3>

                {/* Description */}
                {description && (
                    <p className={styles.description}>
                        {description}
                    </p>
                )}

                {/* Stream Info */}
                <div className={styles.streamInfo}>
                    {isLive ? (
                        <div className={styles.infoItem}>
                            <Users size={14} />
                            <span>{formatViewers(viewerCount)} watching</span>
                        </div>
                    ) : (
                        <div className={styles.infoItem}>
                            <Calendar size={14} />
                            <span>{formattedDate}</span>
                        </div>
                    )}
                    
                    {rating > 0 && (
                        <div className={styles.infoItem}>
                            <Star size={14} />
                            <span>{rating.toFixed(1)}</span>
                        </div>
                    )}
                </div>

                {/* Action Button */}
                <Link href={`/streams/${slug}/${id}`} className={styles.watchButton}>
                    {isLive ? 'Watch Live' : 'Watch Now'}
                </Link>
            </div>
        </div>
    );
});

StreamCard.displayName = 'StreamCard';

export default StreamCard;