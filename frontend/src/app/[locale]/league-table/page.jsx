import React from 'react';
import { getTranslations } from 'next-intl/server';
import styles from './page.module.css';

export async function generateMetadata({ params }) {
    const { locale } = await params;
    const t = await getTranslations({ locale, namespace: 'LeagueTable' });
    
    return {
        title: t('title', { default: 'Premier League Table - premier-goal' }),
        description: t('description', {
            default: 'View the latest Premier League standings, points, and team statistics.'
        }),
    };
}

export default async function LeagueTablePage({ params }) {
    const { locale } = await params;
    const t = await getTranslations({ locale, namespace: 'LeagueTable' });
    
    // Mock league data - in production this would come from an API
    const leagueData = [
        { position: 1, team: 'Arsenal', played: 20, won: 15, drawn: 3, lost: 2, gf: 48, ga: 18, gd: 30, points: 48 },
        { position: 2, team: 'Liverpool', played: 20, won: 14, drawn: 5, lost: 1, gf: 45, ga: 19, gd: 26, points: 47 },
        { position: 3, team: 'Chelsea', played: 20, won: 13, drawn: 4, lost: 3, gf: 42, ga: 22, gd: 20, points: 43 },
        { position: 4, team: 'Manchester United', played: 20, won: 12, drawn: 4, lost: 4, gf: 38, ga: 24, gd: 14, points: 40 },
        { position: 5, team: 'Newcastle', played: 20, won: 11, drawn: 5, lost: 4, gf: 35, ga: 20, gd: 15, points: 38 },
        { position: 6, team: 'Tottenham', played: 20, won: 11, drawn: 4, lost: 5, gf: 40, ga: 28, gd: 12, points: 37 },
        { position: 7, team: 'Brighton', played: 20, won: 10, drawn: 5, lost: 5, gf: 32, ga: 25, gd: 7, points: 35 },
        { position: 8, team: 'Fulham', played: 20, won: 9, drawn: 6, lost: 5, gf: 30, ga: 26, gd: 4, points: 33 },
        { position: 9, team: 'Brentford', played: 20, won: 8, drawn: 6, lost: 6, gf: 28, ga: 28, gd: 0, points: 30 },
        { position: 10, team: 'Manchester City', played: 20, won: 8, drawn: 5, lost: 7, gf: 35, ga: 30, gd: 5, points: 29 },
    ];
    
    return (
        <div className={styles.container}>
            <div className={styles.header}>
                <h1 className={styles.title}>{t('pageTitle', 'Premier League Table')}</h1>
                <p className={styles.subtitle}>{t('season', 'Season 2024/25')}</p>
            </div>
            
            <div className={styles.tableWrapper}>
                <table className={styles.table}>
                    <thead>
                        <tr>
                            <th className={styles.positionHeader}>{t('position', 'Pos')}</th>
                            <th className={styles.teamHeader}>{t('team', 'Team')}</th>
                            <th className={styles.numberHeader}>{t('played', 'P')}</th>
                            <th className={styles.numberHeader}>{t('won', 'W')}</th>
                            <th className={styles.numberHeader}>{t('drawn', 'D')}</th>
                            <th className={styles.numberHeader}>{t('lost', 'L')}</th>
                            <th className={styles.numberHeader}>{t('goalsFor', 'GF')}</th>
                            <th className={styles.numberHeader}>{t('goalsAgainst', 'GA')}</th>
                            <th className={styles.numberHeader}>{t('goalDifference', 'GD')}</th>
                            <th className={styles.pointsHeader}>{t('points', 'Pts')}</th>
                        </tr>
                    </thead>
                    <tbody>
                        {leagueData.map((team) => (
                            <tr key={team.position} className={styles.row}>
                                <td className={styles.position}>
                                    <span className={`${styles.positionBadge} ${
                                        team.position <= 4 ? styles.championsLeague :
                                        team.position === 5 ? styles.europaLeague :
                                        team.position >= 18 ? styles.relegation : ''
                                    }`}>
                                        {team.position}
                                    </span>
                                </td>
                                <td className={styles.team}>{team.team}</td>
                                <td className={styles.number}>{team.played}</td>
                                <td className={styles.number}>{team.won}</td>
                                <td className={styles.number}>{team.drawn}</td>
                                <td className={styles.number}>{team.lost}</td>
                                <td className={styles.number}>{team.gf}</td>
                                <td className={styles.number}>{team.ga}</td>
                                <td className={styles.number}>
                                    <span className={team.gd > 0 ? styles.positive : team.gd < 0 ? styles.negative : ''}>
                                        {team.gd > 0 ? '+' : ''}{team.gd}
                                    </span>
                                </td>
                                <td className={styles.points}>{team.points}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            
            <div className={styles.legend}>
                <div className={styles.legendItem}>
                    <span className={`${styles.legendBadge} ${styles.championsLeague}`}></span>
                    <span>{t('championsLeague', 'Champions League')}</span>
                </div>
                <div className={styles.legendItem}>
                    <span className={`${styles.legendBadge} ${styles.europaLeague}`}></span>
                    <span>{t('europaLeague', 'Europa League')}</span>
                </div>
                <div className={styles.legendItem}>
                    <span className={`${styles.legendBadge} ${styles.relegation}`}></span>
                    <span>{t('relegation', 'Relegation')}</span>
                </div>
            </div>
        </div>
    );
}