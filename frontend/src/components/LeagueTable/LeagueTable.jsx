'use client';

import React, { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import styles from './LeagueTable.module.css';

// Mock data - in production, this would come from an API
const mockTableData = [
  { position: 1, team: 'Liverpool', logo: '/teams/liverpool.png', played: 16, won: 12, drawn: 3, lost: 1, gf: 37, ga: 16, gd: 21, points: 39, form: ['W', 'W', 'D', 'W', 'W'] },
  { position: 2, team: 'Chelsea', logo: '/teams/chelsea.png', played: 17, won: 10, drawn: 5, lost: 2, gf: 37, ga: 19, gd: 18, points: 35, form: ['W', 'D', 'W', 'W', 'D'] },
  { position: 3, team: 'Arsenal', logo: '/teams/arsenal.png', played: 17, won: 9, drawn: 6, lost: 2, gf: 34, ga: 16, gd: 18, points: 33, form: ['W', 'W', 'D', 'D', 'W'] },
  { position: 4, team: 'Nottingham Forest', logo: '/teams/forest.png', played: 17, won: 9, drawn: 4, lost: 4, gf: 23, ga: 19, gd: 4, points: 31, form: ['L', 'W', 'W', 'D', 'W'] },
  { position: 5, team: 'Bournemouth', logo: '/teams/bournemouth.png', played: 17, won: 8, drawn: 4, lost: 5, gf: 27, ga: 21, gd: 6, points: 28, form: ['W', 'W', 'L', 'W', 'D'] },
  { position: 6, team: 'Aston Villa', logo: '/teams/aston-villa.png', played: 17, won: 8, drawn: 4, lost: 5, gf: 26, ga: 26, gd: 0, points: 28, form: ['W', 'L', 'D', 'W', 'W'] },
  { position: 7, team: 'Manchester City', logo: '/teams/man-city.png', played: 17, won: 8, drawn: 3, lost: 6, gf: 29, ga: 25, gd: 4, points: 27, form: ['L', 'W', 'L', 'W', 'D'] },
  { position: 8, team: 'Newcastle United', logo: '/teams/newcastle.png', played: 17, won: 7, drawn: 5, lost: 5, gf: 27, ga: 21, gd: 6, points: 26, form: ['D', 'W', 'D', 'W', 'L'] },
  { position: 9, team: 'Fulham', logo: '/teams/fulham.png', played: 17, won: 6, drawn: 7, lost: 4, gf: 24, ga: 22, gd: 2, points: 25, form: ['D', 'D', 'W', 'D', 'D'] },
  { position: 10, team: 'Brighton', logo: '/teams/brighton.png', played: 17, won: 6, drawn: 7, lost: 4, gf: 27, ga: 26, gd: 1, points: 25, form: ['D', 'W', 'D', 'L', 'W'] },
];

const LeagueTable = ({ compact = false }) => {
  const t = useTranslations('LeagueTable');
  const [tableData, setTableData] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Simulate API call
    setTimeout(() => {
      setTableData(compact ? mockTableData.slice(0, 6) : mockTableData);
      setLoading(false);
    }, 500);
  }, [compact]);

  const getPositionClass = (position) => {
    if (position <= 4) return styles.championsLeague;
    if (position === 5) return styles.europaLeague;
    if (position >= 18) return styles.relegation;
    return '';
  };

  const getFormClass = (result) => {
    switch (result) {
      case 'W': return styles.win;
      case 'D': return styles.draw;
      case 'L': return styles.loss;
      default: return '';
    }
  };

  if (loading) {
    return (
      <div className={styles.leagueTable}>
        <div className={styles.loading}>
          <div className={styles.spinner}></div>
        </div>
      </div>
    );
  }

  return (
    <div className={styles.leagueTable}>
      <div className={styles.header}>
        <h3 className={styles.title}>Premier League Table</h3>
      </div>

      <div className={styles.tableWrapper}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th className={styles.positionHeader}>Pos</th>
              <th className={styles.teamHeader}>Club</th>
              {!compact && (
                <>
                  <th className={styles.numberHeader}>Pl</th>
                  <th className={styles.numberHeader}>W</th>
                  <th className={styles.numberHeader}>D</th>
                  <th className={styles.numberHeader}>L</th>
                  <th className={styles.numberHeader}>GF</th>
                  <th className={styles.numberHeader}>GA</th>
                  <th className={styles.numberHeader}>GD</th>
                </>
              )}
              <th className={styles.pointsHeader}>Pts</th>
              {!compact && <th className={styles.formHeader}>Form</th>}
            </tr>
          </thead>
          <tbody>
            {tableData.map((team) => (
              <tr key={team.position} className={styles.row}>
                <td className={`${styles.position} ${getPositionClass(team.position)}`}>
                  {team.position}
                </td>
                <td className={styles.team}>
                  <img 
                    src={team.logo} 
                    alt={team.team}
                    className={styles.teamLogo}
                    onError={(e) => { e.target.style.display = 'none'; }}
                  />
                  <span className={styles.teamName}>{team.team}</span>
                </td>
                {!compact && (
                  <>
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
                  </>
                )}
                <td className={styles.points}>{team.points}</td>
                {!compact && (
                  <td className={styles.form}>
                    {team.form.map((result, index) => (
                      <span key={index} className={`${styles.formResult} ${getFormClass(result)}`}>
                        {result}
                      </span>
                    ))}
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {compact && (
        <a href="/table" className={styles.viewAll}>
          View full table
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M5 12h14M12 5l7 7-7 7"/>
          </svg>
        </a>
      )}

      <div className={styles.legend}>
        <div className={styles.legendItem}>
          <span className={`${styles.legendDot} ${styles.championsLeague}`}></span>
          <span>Champions League</span>
        </div>
        <div className={styles.legendItem}>
          <span className={`${styles.legendDot} ${styles.europaLeague}`}></span>
          <span>Europa League</span>
        </div>
        <div className={styles.legendItem}>
          <span className={`${styles.legendDot} ${styles.relegation}`}></span>
          <span>Relegation</span>
        </div>
      </div>
    </div>
  );
};

export default LeagueTable;