"use client";
import React, { useEffect, useRef, useState, useCallback } from 'react';
import { streamingClient } from '@/api/client/streamingClient';
import styles from './HLSVideoPlayer.module.css';

const HLSPlayer = ({ 
  streamId,
  autoPlay = false,
  controls = true,
  muted = false,
  className,
  onError,
  onReady,
  onProgress,
  showQualitySelector = true,
  defaultQuality = '720p',
  isLive = false
}) => {
  const videoRef = useRef(null);
  const hlsRef = useRef(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);
  const [currentQuality, setCurrentQuality] = useState(defaultQuality);
  const [isPlaying, setIsPlaying] = useState(false);
  const [volume, setVolume] = useState(muted ? 0 : 1);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [buffered, setBuffered] = useState(0);
  const progressIntervalRef = useRef(null);

  // Initialize HLS player
  useEffect(() => {
    if (!streamId || !videoRef.current) return;

    let hls = null;
    const video = videoRef.current;
    
    // First, try to get the stream URL from the stream data
    // If streamUrl is provided directly, use it (for external HLS sources)
    // Otherwise construct URL using the API endpoint
    const baseUrl = process.env.NEXT_PUBLIC_STREAMS_API_URL || 'http://localhost:8080';
    
    // Check if we have a direct stream URL (starts with http)
    let hlsUrl;
    if (streamId.startsWith('http')) {
      // Direct HLS URL provided
      hlsUrl = streamId;
    } else {
      // Construct HLS URL using the API endpoint
      // For VOD: /api/streams/hls/{streamID}/master.m3u8
      // For Live: /api/streams/hls/live/{streamID}/index.m3u8
      hlsUrl = isLive 
        ? `${baseUrl}/api/streams/hls/live/${streamId}/index.m3u8`
        : `${baseUrl}/api/streams/hls/${streamId}/master.m3u8`;
    }
    
    const initializePlayer = async () => {
      try {
        // Check if HLS.js is supported
        const Hls = (await import('hls.js')).default;
        
        if (Hls.isSupported()) {
          hls = new Hls({
            debug: process.env.NODE_ENV === 'development',
            enableWorker: true,
            lowLatencyMode: isLive,
            backBufferLength: isLive ? 30 : 90,
            maxBufferLength: isLive ? 10 : 30,
            maxMaxBufferLength: isLive ? 30 : 600,
            maxBufferSize: 60 * 1000 * 1000,
            maxBufferHole: 0.5,
            highBufferWatchdogPeriod: 2,
            nudgeOffset: 0.1,
            nudgeMaxRetry: 3,
            maxFragLookUpTolerance: 0.25,
            liveSyncDurationCount: 3,
            liveMaxLatencyDurationCount: isLive ? 10 : Infinity,
            liveDurationInfinity: isLive,
            preferManagedMediaSource: true,
            testBandwidth: true,
            progressive: true,
            startLevel: -1, // Auto quality selection
          });

          hlsRef.current = hls;

          // Attach to video element
          hls.loadSource(hlsUrl);
          hls.attachMedia(video);

          // Handle manifest parsed
          hls.on(Hls.Events.MANIFEST_PARSED, (event, data) => {
            console.log('Stream manifest loaded:', data);
            setIsLoading(false);
            setError(null);
            
            // Set up quality levels
            if (data.levels && data.levels.length > 0) {
              console.log('Available quality levels:', data.levels.map(l => l.height + 'p'));
            }
            
            if (autoPlay) {
              video.play().catch(e => {
                console.log('Autoplay prevented:', e);
                setIsPlaying(false);
                // For better UX, show a play button overlay
              });
            }
            
            if (onReady) {
              onReady();
            }
          });

          // Handle level switching for quality changes
          hls.on(Hls.Events.LEVEL_SWITCHED, (event, data) => {
            console.log('Quality level switched to:', data.level);
          });

          // Handle errors
          hls.on(Hls.Events.ERROR, (event, data) => {
            console.error('HLS Error:', data);
            
            if (data.fatal) {
              switch(data.type) {
                case Hls.ErrorTypes.NETWORK_ERROR:
                  console.error('Fatal network error encountered, trying to recover');
                  setTimeout(() => hls.startLoad(), 1000);
                  break;
                case Hls.ErrorTypes.MEDIA_ERROR:
                  console.error('Fatal media error encountered, trying to recover');
                  hls.recoverMediaError();
                  break;
                default:
                  console.error('Fatal error, cannot recover');
                  setError('Failed to load stream. Please check if the stream is available.');
                  setIsLoading(false);
                  if (onError) {
                    onError(data);
                  }
                  hls.destroy();
                  break;
              }
            }
          });

          // Handle fragment loaded for buffering info
          hls.on(Hls.Events.FRAG_BUFFERED, () => {
            if (video.buffered.length > 0) {
              const bufferedEnd = video.buffered.end(video.buffered.length - 1);
              setBuffered((bufferedEnd / (video.duration || 1)) * 100);
            }
          });

        } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
          // Native HLS support (Safari, iOS)
          console.log('Using native HLS support');
          video.src = hlsUrl;
          video.addEventListener('loadedmetadata', () => {
            setIsLoading(false);
            if (autoPlay) {
              video.play().catch(console.error);
            }
            if (onReady) {
              onReady();
            }
          });
          
          video.addEventListener('error', (e) => {
            console.error('Native video error:', e);
            setError('Failed to load stream');
            setIsLoading(false);
          });
        } else {
          setError('HLS is not supported in this browser. Please use a modern browser.');
          setIsLoading(false);
        }
      } catch (error) {
        console.error('Failed to initialize HLS player:', error);
        setError('Failed to initialize player');
        setIsLoading(false);
        if (onError) {
          onError(error);
        }
      }
    };

    initializePlayer();

    // Cleanup
    return () => {
      if (hlsRef.current) {
        hlsRef.current.destroy();
        hlsRef.current = null;
      }
      if (progressIntervalRef.current) {
        clearInterval(progressIntervalRef.current);
      }
    };
  }, [streamId, isLive, autoPlay, onError, onReady]);

  // Video event handlers
  useEffect(() => {
    const video = videoRef.current;
    if (!video) return;

    const handlePlay = () => {
      setIsPlaying(true);
      // Start progress tracking
      if (onProgress && !isLive) {
        progressIntervalRef.current = setInterval(() => {
          onProgress({
            currentTime: video.currentTime,
            duration: video.duration,
            percentage: (video.currentTime / video.duration) * 100
          });
        }, 5000); // Update every 5 seconds
      }
    };
    
    const handlePause = () => {
      setIsPlaying(false);
      if (progressIntervalRef.current) {
        clearInterval(progressIntervalRef.current);
      }
    };
    
    const handleTimeUpdate = () => {
      setCurrentTime(video.currentTime);
      setDuration(video.duration);
    };
    
    const handleVolumeChange = () => setVolume(video.volume);
    
    const handleError = (e) => {
      console.error('Video error:', e);
      setError('Video playback error');
      setIsLoading(false);
    };

    const handleEnded = () => {
      if (onProgress && !isLive) {
        onProgress({
          currentTime: video.duration,
          duration: video.duration,
          percentage: 100,
          completed: true
        });
      }
    };

    video.addEventListener('play', handlePlay);
    video.addEventListener('pause', handlePause);
    video.addEventListener('timeupdate', handleTimeUpdate);
    video.addEventListener('volumechange', handleVolumeChange);
    video.addEventListener('error', handleError);
    video.addEventListener('ended', handleEnded);

    return () => {
      video.removeEventListener('play', handlePlay);
      video.removeEventListener('pause', handlePause);
      video.removeEventListener('timeupdate', handleTimeUpdate);
      video.removeEventListener('volumechange', handleVolumeChange);
      video.removeEventListener('error', handleError);
      video.removeEventListener('ended', handleEnded);
    };
  }, [onProgress, isLive]);

  // Control functions
  const togglePlay = useCallback(() => {
    const video = videoRef.current;
    if (!video) return;
    
    if (isPlaying) {
      video.pause();
    } else {
      video.play().catch(console.error);
    }
  }, [isPlaying]);

  const changeQuality = useCallback((qualityIndex) => {
    if (!hlsRef.current) return;
    
    // -1 means auto quality
    hlsRef.current.currentLevel = qualityIndex;
    console.log('Quality changed to level:', qualityIndex);
  }, []);

  const toggleFullscreen = useCallback(() => {
    const container = videoRef.current?.parentElement;
    if (!container) return;

    if (!document.fullscreenElement) {
      container.requestFullscreen().catch(console.error);
    } else {
      document.exitFullscreen().catch(console.error);
    }
  }, []);

  const seek = useCallback((time) => {
    if (videoRef.current) {
      videoRef.current.currentTime = time;
    }
  }, []);

  const changeVolume = useCallback((vol) => {
    if (videoRef.current) {
      videoRef.current.volume = Math.max(0, Math.min(1, vol));
    }
  }, []);

  const toggleMute = useCallback(() => {
    if (videoRef.current) {
      videoRef.current.muted = !videoRef.current.muted;
      setVolume(videoRef.current.muted ? 0 : videoRef.current.volume);
    }
  }, []);

  // Format time helper
  const formatTime = (seconds) => {
    if (isNaN(seconds) || !isFinite(seconds)) return isLive ? 'LIVE' : '0:00';
    const hours = Math.floor(seconds / 3600);
    const mins = Math.floor((seconds % 3600) / 60);
    const secs = Math.floor(seconds % 60);
    
    if (hours > 0) {
      return `${hours}:${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
    }
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  // Get available quality levels
  const getQualityLevels = () => {
    if (!hlsRef.current || !hlsRef.current.levels) return [];
    
    return hlsRef.current.levels.map((level, index) => ({
      index,
      height: level.height,
      bitrate: level.bitrate,
      label: level.height ? `${level.height}p` : 'Auto'
    }));
  };

  return (
    <div className={`${styles.playerContainer} ${className || ''}`}>
      {/* Loading Overlay */}
      {isLoading && (
        <div className={styles.loadingOverlay}>
          <div className={styles.spinner}></div>
          <p>Loading stream...</p>
        </div>
      )}

      {/* Error Overlay */}
      {error && (
        <div className={styles.errorOverlay}>
          <div className={styles.errorContent}>
            <svg className={styles.errorIcon} viewBox="0 0 24 24" width="48" height="48">
              <path fill="currentColor" d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-2h2v2zm0-4h-2V7h2v6z"/>
            </svg>
            <p>{error}</p>
            <button onClick={() => window.location.reload()} className={styles.retryButton}>
              Retry
            </button>
          </div>
        </div>
      )}

      {/* Video Element */}
      <video
        ref={videoRef}
        className={styles.video}
        controls={controls}
        muted={muted}
        playsInline
        preload="metadata"
        crossOrigin="anonymous"
      />

      {/* Live Badge */}
      {isLive && !isLoading && !error && (
        <div className={styles.liveBadge}>
          <span className={styles.liveDot}></span>
          LIVE
        </div>
      )}

      {/* Custom Controls (if controls prop is false) */}
      {!controls && !isLoading && !error && (
        <div className={styles.customControls}>
          <div className={styles.controlsGradient}></div>
          
          <div className={styles.controlsInner}>
            {/* Play/Pause Button */}
            <button onClick={togglePlay} className={styles.playButton}>
              {isPlaying ? (
                <svg viewBox="0 0 24 24" width="24" height="24">
                  <path fill="currentColor" d="M6 19h4V5H6v14zm8-14v14h4V5h-4z"/>
                </svg>
              ) : (
                <svg viewBox="0 0 24 24" width="24" height="24">
                  <path fill="currentColor" d="M8 5v14l11-7z"/>
                </svg>
              )}
            </button>

            {/* Progress Bar (not for live streams) */}
            {!isLive && (
              <div className={styles.progressContainer}>
                <input
                  type="range"
                  min="0"
                  max={duration || 100}
                  value={currentTime}
                  onChange={(e) => seek(parseFloat(e.target.value))}
                  className={styles.progressBar}
                  style={{
                    background: `linear-gradient(to right, #ff0000 0%, #ff0000 ${(currentTime / (duration || 1)) * 100}%, rgba(255,255,255,0.3) ${(currentTime / (duration || 1)) * 100}%, rgba(255,255,255,0.3) ${buffered}%, rgba(255,255,255,0.1) ${buffered}%)`
                  }}
                />
                <div className={styles.timeDisplay}>
                  <span>{formatTime(currentTime)}</span>
                  <span> / </span>
                  <span>{formatTime(duration)}</span>
                </div>
              </div>
            )}

            {/* Volume Control */}
            <div className={styles.volumeControl}>
              <button onClick={toggleMute} className={styles.volumeButton}>
                {volume === 0 ? (
                  <svg viewBox="0 0 24 24" width="20" height="20">
                    <path fill="currentColor" d="M16.5 12c0-1.77-1.02-3.29-2.5-4.03v2.21l2.45 2.45c.03-.2.05-.41.05-.63zm2.5 0c0 .94-.2 1.82-.54 2.64l1.51 1.51C20.63 14.91 21 13.5 21 12c0-4.28-2.99-7.86-7-8.77v2.06c2.89.86 5 3.54 5 6.71zM4.27 3L3 4.27 7.73 9H3v6h4l5 5v-6.73l4.25 4.25c-.67.52-1.42.93-2.25 1.18v2.06c1.38-.31 2.63-.95 3.69-1.81L19.73 21 21 19.73l-9-9L4.27 3zM12 4L9.91 6.09 12 8.18V4z"/>
                  </svg>
                ) : (
                  <svg viewBox="0 0 24 24" width="20" height="20">
                    <path fill="currentColor" d="M3 9v6h4l5 5V4L7 9H3zm13.5 3c0-1.77-1.02-3.29-2.5-4.03v8.05c1.48-.73 2.5-2.25 2.5-4.02zM14 3.23v2.06c2.89.86 5 3.54 5 6.71s-2.11 5.85-5 6.71v2.06c4.01-.91 7-4.49 7-8.77s-2.99-7.86-7-8.77z"/>
                  </svg>
                )}
              </button>
              <input
                type="range"
                min="0"
                max="1"
                step="0.1"
                value={volume}
                onChange={(e) => changeVolume(parseFloat(e.target.value))}
                className={styles.volumeSlider}
              />
            </div>

            {/* Quality Selector */}
            {showQualitySelector && hlsRef.current && (
              <div className={styles.qualitySelector}>
                <select 
                  value={hlsRef.current.currentLevel} 
                  onChange={(e) => changeQuality(parseInt(e.target.value))}
                  className={styles.qualitySelect}
                >
                  <option value="-1">Auto</option>
                  {getQualityLevels().map(level => (
                    <option key={level.index} value={level.index}>
                      {level.label}
                    </option>
                  ))}
                </select>
              </div>
            )}

            {/* Fullscreen Button */}
            <button onClick={toggleFullscreen} className={styles.fullscreenButton}>
              <svg viewBox="0 0 24 24" width="20" height="20">
                <path fill="currentColor" d="M7 14H5v5h5v-2H7v-3zm-2-4h2V7h3V5H5v5zm12 7h-3v2h5v-5h-2v3zM14 5v2h3v3h2V5h-5z"/>
              </svg>
            </button>
          </div>
        </div>
      )}
    </div>
  );
};

export default HLSPlayer;