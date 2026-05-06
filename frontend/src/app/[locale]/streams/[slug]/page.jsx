"use client";
import React, { useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import HLSVideoPlayer from '@/components/VideoPlayer/HLSVideoPlayer';
import { useLiveStream, useStreamStats, useViewerEngagement } from '@/hooks/useLiveStreaming';
import styles from './StreamPage.module.css';

export default function StreamPage() {
  const { slug } = useParams(); // Changed from streamId to slug
  const streamId = slug; // Use slug as streamId
  const { viewerCount, streamStatus } = useLiveStream(streamId);
  const { data: stats } = useStreamStats(streamId);
  const { watchTime } = useViewerEngagement(streamId);
  const [showChat, setShowChat] = useState(true);
  const [streamData, setStreamData] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    // Fetch stream data
    const fetchStreamData = async () => {
      try {
        // This would normally use the streams API
        // For now, we'll use mock data
        setStreamData({
          id: streamId,
          title: 'Live Stream',
          description: 'This is a live stream',
          broadcaster: {
            name: 'Broadcaster',
            avatar: '/default-avatar.png'
          }
        });
        setIsLoading(false);
      } catch (err) {
        setError(err.message);
        setIsLoading(false);
      }
    };

    fetchStreamData();
  }, [streamId]);

  if (isLoading) {
    return (
      <div className={styles.loading}>
        <div className={styles.spinner}></div>
        <p>Loading stream...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className={styles.error}>
        <h2>Error loading stream</h2>
        <p>{error}</p>
      </div>
    );
  }

  if (!streamData) {
    return (
      <div className={styles.error}>
        <h2>Stream not found</h2>
        <p>The stream you&apos;re looking for doesn&apos;t exist.</p>
      </div>
    );
  }

  const formatWatchTime = (ms) => {
    const seconds = Math.floor(ms / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);
    
    if (hours > 0) {
      return `${hours}h ${minutes % 60}m`;
    } else if (minutes > 0) {
      return `${minutes}m ${seconds % 60}s`;
    }
    return `${seconds}s`;
  };

  return (
    <div className={styles.streamPage}>
      <div className={styles.mainContent}>
        <div className={styles.playerSection}>
          <HLSVideoPlayer
            streamId={streamId}
            autoPlay={true}
            className={styles.player}
            onError={(error) => {
              console.error('Player error:', error);
              setError('Failed to load video stream');
            }}
            onMetadata={(metadata) => {
              console.log('Stream metadata:', metadata);
            }}
            showStats={process.env.NODE_ENV === 'development'}
          />
          
          {streamStatus === 'live' && (
            <div className={styles.liveIndicator}>
              <span className={styles.liveDot}></span>
              <span>LIVE</span>
              <span className={styles.viewerCount}>{viewerCount} viewers</span>
            </div>
          )}
        </div>

        <div className={styles.streamInfo}>
          <h1 className={styles.title}>{streamData.title}</h1>
          <p className={styles.description}>{streamData.description}</p>
          
          <div className={styles.broadcaster}>
            <img 
              src={streamData.broadcaster.avatar} 
              alt={streamData.broadcaster.name}
              className={styles.broadcasterAvatar}
            />
            <div className={styles.broadcasterInfo}>
              <h3>{streamData.broadcaster.name}</h3>
              <p className={styles.watchTime}>
                You&apos;ve been watching for {formatWatchTime(watchTime)}
              </p>
            </div>
          </div>

          {stats && (
            <div className={styles.streamStats}>
              <div className={styles.stat}>
                <span className={styles.statLabel}>Bitrate:</span>
                <span className={styles.statValue}>
                  {(stats.bitrate / 1000).toFixed(1)} Mbps
                </span>
              </div>
              <div className={styles.stat}>
                <span className={styles.statLabel}>Resolution:</span>
                <span className={styles.statValue}>{stats.resolution || 'Auto'}</span>
              </div>
              <div className={styles.stat}>
                <span className={styles.statLabel}>FPS:</span>
                <span className={styles.statValue}>{stats.fps || 30}</span>
              </div>
            </div>
          )}
        </div>
      </div>

      {showChat && (
        <div className={styles.sidePanel}>
          <div className={styles.chatHeader}>
            <h3>Stream Chat</h3>
            <button 
              onClick={() => setShowChat(false)}
              className={styles.closeButton}
            >
              ×
            </button>
          </div>
          <div className={styles.chatContent}>
            {/* Chat component would go here */}
            <p className={styles.chatPlaceholder}>
              Chat functionality coming soon...
            </p>
          </div>
        </div>
      )}

      {!showChat && (
        <button 
          onClick={() => setShowChat(true)}
          className={styles.showChatButton}
        >
          Show Chat
        </button>
      )}
    </div>
  );
}