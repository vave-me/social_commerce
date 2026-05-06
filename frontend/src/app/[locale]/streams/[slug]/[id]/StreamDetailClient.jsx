'use client';

import React, { useState, useEffect, useRef } from 'react';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { streamsApi } from '@/api/client/streamsApi';
import HLSPlayer from '@/components/VideoPlayer/HLSPlayer';
import { Play, Pause, Volume2, VolumeX, Maximize, ChevronLeft, Eye, ThumbsUp, Share2 } from '@/icons';
import styles from './StreamDetailPage.module.css';

const StreamDetailClient = ({ locale, streamId }) => {
  const t = useTranslations('Streams');
  const router = useRouter();
  const videoRef = useRef(null);
  const [stream, setStream] = useState(null);
  const [relatedStreams, setRelatedStreams] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [playing, setPlaying] = useState(false);
  const [muted, setMuted] = useState(false);
  const [liked, setLiked] = useState(false);

  useEffect(() => {
    fetchStreamDetails();
  }, [streamId]);

  const fetchStreamDetails = async () => {
    try {
      setLoading(true);
      // Use getStream instead of getStreamDetails (which doesn't exist)
      const [streamData, catalogData] = await Promise.all([
        streamsApi.getStream(streamId),
        streamsApi.getCatalog({ page_size: 6 })
      ]);
      
      setStream(streamData.stream || streamData);
      // Filter out current stream from related
      setRelatedStreams(catalogData.streams?.filter(s => s.id !== streamId) || []);
      
      // Track view - update to use correct endpoint
      try {
        await streamsApi.updateWatchProgress(streamId, { 
          progress: 0,
          duration: streamData.stream?.duration || 0
        });
      } catch (err) {
        console.log('Could not track view:', err);
      }
    } catch (err) {
      console.error('Error fetching stream details:', err);
      setError('Failed to load stream');
    } finally {
      setLoading(false);
    }
  };

  const togglePlay = () => {
    if (videoRef.current) {
      if (playing) {
        videoRef.current.pause();
      } else {
        videoRef.current.play();
      }
      setPlaying(!playing);
    }
  };

  const toggleMute = () => {
    if (videoRef.current) {
      videoRef.current.muted = !muted;
      setMuted(!muted);
    }
  };

  const toggleFullscreen = () => {
    if (videoRef.current) {
      if (document.fullscreenElement) {
        document.exitFullscreen();
      } else {
        videoRef.current.requestFullscreen();
      }
    }
  };

  const handleLike = async () => {
    try {
      await streamsApi.likeStream(streamId);
      setLiked(!liked);
    } catch (err) {
      console.error('Error liking stream:', err);
    }
  };

  const handleShare = () => {
    if (navigator.share) {
      navigator.share({
        title: stream.title,
        text: stream.description,
        url: window.location.href
      });
    } else {
      // Fallback to copy to clipboard
      navigator.clipboard.writeText(window.location.href);
      alert('Link copied to clipboard!');
    }
  };

  if (loading) {
    return (
      <div className={styles.loading}>
        <div className={styles.spinner}></div>
        <p>Loading stream...</p>
      </div>
    );
  }

  if (error || !stream) {
    return (
      <div className={styles.error}>
        <p>{error || 'Stream not found'}</p>
        <button onClick={() => router.back()}>Go Back</button>
      </div>
    );
  }

  const isLive = stream.streamType === 'live';

  return (
    <div className={styles.streamDetailPage}>
      <div className={styles.container}>
        <button 
          className={styles.backButton}
          onClick={() => router.back()}
        >
          <ChevronLeft size={20} />
          Back to Streams
        </button>

        <div className={styles.playerSection}>
          <div className={styles.videoWrapper}>
            <HLSPlayer
              streamId={stream.streamUrl || streamId}
              isLive={isLive}
              autoPlay={false}
              controls={true}
              showQualitySelector={true}
              onReady={() => console.log('Player ready for:', stream.title)}
              onError={(error) => {
                console.error('Player error:', error);
                setError('Failed to load video stream');
              }}
              onProgress={async (progress) => {
                // Update watch progress
                if (progress.percentage > 0) {
                  try {
                    await streamsApi.updateWatchProgress(streamId, {
                      progress: Math.floor(progress.currentTime),
                      duration: Math.floor(progress.duration),
                      completed: progress.completed || false
                    });
                  } catch (err) {
                    console.error('Failed to update progress:', err);
                  }
                }
              }}
              className={styles.videoPlayer}
            />
            
          </div>

          <div className={styles.streamInfo}>
            <h1 className={styles.title}>{stream.title}</h1>
            
            <div className={styles.metadata}>
              <div className={styles.stats}>
                <span className={styles.statItem}>
                  <Eye size={16} />
                  {stream.viewCount?.toLocaleString() || 0} views
                </span>
                <span className={styles.statItem}>
                  {new Date(stream.createdAt).toLocaleDateString()}
                </span>
              </div>
              
              <div className={styles.actions}>
                <button 
                  className={`${styles.actionButton} ${liked ? styles.liked : ''}`}
                  onClick={handleLike}
                >
                  <ThumbsUp size={20} />
                  {liked ? 'Liked' : 'Like'}
                </button>
                
                <button 
                  className={styles.actionButton}
                  onClick={handleShare}
                >
                  <Share2 size={20} />
                  Share
                </button>
              </div>
            </div>

            {stream.description && (
              <div className={styles.description}>
                <h3>Description</h3>
                <p>{stream.description}</p>
              </div>
            )}

            {stream.tags && stream.tags.length > 0 && (
              <div className={styles.tags}>
                {stream.tags.map(tag => (
                  <span key={tag} className={styles.tag}>
                    {tag}
                  </span>
                ))}
              </div>
            )}
          </div>
        </div>

        {relatedStreams.length > 0 && (
          <div className={styles.relatedSection}>
            <h2>Related Streams</h2>
            <div className={styles.relatedGrid}>
              {relatedStreams.map(relatedStream => (
                <div 
                  key={relatedStream.id}
                  className={styles.relatedCard}
                  onClick={() => router.push(`/${locale}/streams/${relatedStream.slug || 'stream'}/${relatedStream.id}`)}
                >
                  <div className={styles.thumbnailWrapper}>
                    <img 
                      src={relatedStream.thumbnail} 
                      alt={relatedStream.title}
                      className={styles.thumbnail}
                    />
                    {relatedStream.duration && (
                      <span className={styles.duration}>
                        {relatedStream.duration}
                      </span>
                    )}
                  </div>
                  <h4>{relatedStream.title}</h4>
                  <p>{relatedStream.viewCount?.toLocaleString() || 0} views</p>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default StreamDetailClient;