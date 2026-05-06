'use client';

import React, { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { ticketsApi } from '@/api/client/ticketsApi';
import { Calendar, MapPin, Users, Tag, Clock, ChevronLeft } from '@/icons';
import styles from './MatchDetailPage.module.css';

const MatchDetailClient = ({ locale, matchId }) => {
  const t = useTranslations('Games');
  const router = useRouter();
  const [match, setMatch] = useState(null);
  const [tickets, setTickets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedTicket, setSelectedTicket] = useState(null);
  const [quantity, setQuantity] = useState(1);

  useEffect(() => {
    fetchMatchDetails();
  }, [matchId]);

  const fetchMatchDetails = async () => {
    try {
      setLoading(true);
      const [matchData, ticketsData] = await Promise.all([
        ticketsApi.getMatchDetails(matchId),
        ticketsApi.getMatchTickets(matchId)
      ]);
      setMatch(matchData);
      setTickets(ticketsData.tickets || []);
    } catch (err) {
      console.error('Error fetching match details:', err);
      setError('Failed to load match details');
    } finally {
      setLoading(false);
    }
  };

  const handleBuyTicket = async () => {
    if (!selectedTicket) return;
    
    try {
      const response = await ticketsApi.purchaseTicket({
        ticket_id: selectedTicket.id,
        quantity
      });
      
      if (response.success) {
        router.push(`/${locale}/tickets/confirmation/${response.order_id}`);
      }
    } catch (err) {
      console.error('Error purchasing ticket:', err);
      alert('Failed to purchase ticket. Please try again.');
    }
  };

  if (loading) {
    return (
      <div className={styles.loading}>
        <div className={styles.spinner}></div>
        <p>Loading match details...</p>
      </div>
    );
  }

  if (error || !match) {
    return (
      <div className={styles.error}>
        <p>{error || 'Match not found'}</p>
        <button onClick={() => router.back()}>Go Back</button>
      </div>
    );
  }

  const matchDate = new Date(match.date);
  const isMatchFinished = match.matchStatus === 'finished';
  const isMatchLive = match.matchStatus === 'live';

  return (
    <div className={styles.matchDetailPage}>
      <div className={styles.container}>
        <button 
          className={styles.backButton}
          onClick={() => router.back()}
        >
          <ChevronLeft size={20} />
          Back to Matches
        </button>

        <div className={styles.matchHeader}>
          <div className={styles.competitionBadge}>
            {match.competition}
          </div>

          <div className={styles.teams}>
            <div className={styles.team}>
              {match.homeTeamLogo && (
                <img 
                  src={match.homeTeamLogo} 
                  alt={match.homeTeam}
                  className={styles.teamLogo}
                />
              )}
              <h2>{match.homeTeam}</h2>
            </div>

            <div className={styles.versus}>
              {isMatchFinished ? (
                <div className={styles.score}>
                  <span>{match.homeScore || 0}</span>
                  <span>-</span>
                  <span>{match.awayScore || 0}</span>
                </div>
              ) : isMatchLive ? (
                <div className={styles.liveIndicator}>LIVE</div>
              ) : (
                <div className={styles.kickoffTime}>
                  {match.kickoffTime || match.time}
                </div>
              )}
            </div>

            <div className={styles.team}>
              {match.awayTeamLogo && (
                <img 
                  src={match.awayTeamLogo} 
                  alt={match.awayTeam}
                  className={styles.teamLogo}
                />
              )}
              <h2>{match.awayTeam}</h2>
            </div>
          </div>

          <div className={styles.matchInfo}>
            <div className={styles.infoItem}>
              <Calendar size={16} />
              <span>{matchDate.toLocaleDateString('en-GB', {
                weekday: 'long',
                day: 'numeric',
                month: 'long',
                year: 'numeric'
              })}</span>
            </div>
            <div className={styles.infoItem}>
              <MapPin size={16} />
              <span>{match.venue}</span>
            </div>
            {match.attendance && (
              <div className={styles.infoItem}>
                <Users size={16} />
                <span>Capacity: {match.attendance.toLocaleString()}</span>
              </div>
            )}
          </div>
        </div>

        {!isMatchFinished && tickets.length > 0 && (
          <div className={styles.ticketsSection}>
            <h3>Available Tickets</h3>
            
            <div className={styles.ticketsList}>
              {tickets.map(ticket => (
                <div 
                  key={ticket.id}
                  className={`${styles.ticketCard} ${
                    selectedTicket?.id === ticket.id ? styles.selected : ''
                  }`}
                  onClick={() => setSelectedTicket(ticket)}
                >
                  <div className={styles.ticketHeader}>
                    <h4>{ticket.section}</h4>
                    <span className={styles.ticketPrice}>
                      £{ticket.price}
                    </span>
                  </div>
                  <div className={styles.ticketDetails}>
                    <p>Row {ticket.row} • Seat {ticket.seat}</p>
                    <p className={styles.ticketType}>{ticket.type}</p>
                  </div>
                  <div className={styles.ticketFooter}>
                    <span className={styles.availability}>
                      {ticket.available} available
                    </span>
                  </div>
                </div>
              ))}
            </div>

            {selectedTicket && (
              <div className={styles.purchaseSection}>
                <div className={styles.quantitySelector}>
                  <label>Quantity:</label>
                  <select 
                    value={quantity}
                    onChange={(e) => setQuantity(Number(e.target.value))}
                    className={styles.quantitySelect}
                  >
                    {[...Array(Math.min(selectedTicket.available, 4))].map((_, i) => (
                      <option key={i + 1} value={i + 1}>{i + 1}</option>
                    ))}
                  </select>
                </div>
                
                <div className={styles.totalPrice}>
                  Total: £{(selectedTicket.price * quantity).toFixed(2)}
                </div>
                
                <button 
                  className={styles.buyButton}
                  onClick={handleBuyTicket}
                >
                  Buy Tickets
                </button>
              </div>
            )}
          </div>
        )}

        {match.description && (
          <div className={styles.description}>
            <h3>Match Information</h3>
            <p>{match.description}</p>
          </div>
        )}
      </div>
    </div>
  );
};

export default MatchDetailClient;