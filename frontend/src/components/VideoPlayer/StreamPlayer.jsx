"use client";
import React, { useEffect, useRef, useState, useCallback } from 'react';
import styles from './HLSVideoPlayer.module.css';

const StreamPlayer = ({ 
  streamId,
  autoPlay = false,
  controls = true,
  muted = false,
  className,
  onError,
  onReady,
  showQualitySelector = true,
  defaultQuality = '720p'
}) => {
  const videoRef = useRef(null);
  const hlsRef = useRef(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState(null);
  const [currentQuality, setCurrentQuality] = useState(defaultQuality);
  const [isPlaying, setIsPlaying] = useState(false);
  const [volume, setVolume] = useState(1);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [buffered, setBuffered] = useState(0);

  // Initialize HLS player
  useEffect(() => {
    if (!streamId || !videoRef.current) return;

    let hls = null;
    const video = videoRef.current;
    
    // Construct HLS URL based on current quality
    const hlsUrl = `${process.env.NEXT_PUBLIC_HLS_BASE_URL || 'http://localhost:8040'}/hls/${streamId}/${currentQuality}.m3u8`;
    
    const initializePlayer = async () => {
      try {
        // Check if HLS.js is supported
        const Hls = (await import('hls.js')).default;
        
        if (Hls.isSupported()) {
          hls = new Hls({
            debug: false,
            enableWorker: true,
            lowLatencyMode: true,
            backBufferLength: 90,
            maxBufferLength: 30,
            maxMaxBufferLength: 600,
            maxBufferSize: 60 * 1000 * 1000,
            maxBufferHole: 0.5,
            highBufferWatchdogPeriod: 2,
            nudgeOffset: 0.1,
            nudgeMaxRetry: 3,
            maxFragLookUpTolerance: 0.25,
            liveSyncDurationCount: 3,
            liveMaxLatencyDurationCount: Infinity,
            liveDurationInfinity: true,
            preferManagedMediaSource: true,
            testBandwidth: false,
            progressive: true,
            lowLatencyMode: true
          });

          hlsRef.current = hls;

          // Attach to video element
          hls.loadSource(hlsUrl);
          hls.attachMedia(video);

          // Handle manifest parsed
          hls.on(Hls.Events.MANIFEST_PARSED, () => {
            setIsLoading(false);
            setError(null);
            
            if (autoPlay) {
              video.play().catch(e => {
                console.log('Autoplay prevented:', e);
                setIsPlaying(false);
              });
            }
            
            if (onReady) {
              onReady();
            }
          });

          // Handle errors
          hls.on(Hls.Events.ERROR, (event, data) => {
            console.error('HLS Error:', data);
            
            if (data.fatal) {
              switch(data.type) {
                case Hls.ErrorTypes.NETWORK_ERROR:
                  console.error('Fatal network error encountered, trying to recover');
                  hls.startLoad();
                  break;
                case Hls.ErrorTypes.MEDIA_ERROR:
                  console.error('Fatal media error encountered, trying to recover');
                  hls.recoverMediaError();
                  break;
                default:
                  console.error('Fatal error, cannot recover');
                  setError('Failed to load stream');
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
              setBuffered((bufferedEnd / video.duration) * 100);
            }
          });

        } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
          // Native HLS support (Safari)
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
        } else {
          setError('HLS is not supported in this browser');
          setIsLoading(false);
        }
      } catch (error) {
        console.error('Failed to initialize HLS player:', error);
        setError('Failed to initialize player');
        setIsLoading(false);
      }
    };

    initializePlayer();

    // Cleanup
    return () => {
      if (hlsRef.current) {
        hlsRef.current.destroy();
        hlsRef.current = null;
      }
    };
  }, [streamId, currentQuality, autoPlay, onError, onReady]);

  // Video event handlers
  useEffect(() => {
    const video = videoRef.current;
    if (!video) return;

    const handlePlay = () => setIsPlaying(true);
    const handlePause = () => setIsPlaying(false);
    const handleTimeUpdate = () => {
      setCurrentTime(video.currentTime);
      setDuration(video.duration);
    };
    const handleVolumeChange = () => setVolume(video.volume);
    const handleError = (e) => {
      console.error('Video error:', e);
      setError('Video playback error');
    };

    video.addEventListener('play', handlePlay);
    video.addEventListener('pause', handlePause);
    video.addEventListener('timeupdate', handleTimeUpdate);
    video.addEventListener('volumechange', handleVolumeChange);
    video.addEventListener('error', handleError);

    return () => {
      video.removeEventListener('play', handlePlay);
      video.removeEventListener('pause', handlePause);
      video.removeEventListener('timeupdate', handleTimeUpdate);
      video.removeEventListener('volumechange', handleVolumeChange);
      video.removeEventListener('error', handleError);
    };
  }, []);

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

  const changeQuality = useCallback((quality) => {
    if (quality === currentQuality) return;
    
    const video = videoRef.current;
    const currentTime = video?.currentTime || 0;
    const wasPlaying = isPlaying;
    
    setCurrentQuality(quality);
    
    // Resume playback at the same position after quality change
    setTimeout(() => {
      if (video && hlsRef.current) {
        video.currentTime = currentTime;
        if (wasPlaying) {
          video.play().catch(console.error);
        }
      }
    }, 100);
  }, [currentQuality, isPlaying]);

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

  // Format time helper
  const formatTime = (seconds) => {
    if (isNaN(seconds)) return '0:00';
    const mins = Math.floor(seconds / 60);
    const secs = Math.floor(seconds % 60);
    return `${mins}:${secs.toString().padStart(2, '0')}`;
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
          <p>{error}</p>
          <button onClick={() => window.location.reload()}>Retry</button>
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
      />

      {/* Custom Controls (if controls prop is false) */}
      {!controls && !isLoading && !error && (
        <div className={styles.customControls}>
          {/* Play/Pause Button */}
          <button onClick={togglePlay} className={styles.playButton}>
            {isPlaying ? '⏸' : '▶'}
          </button>

          {/* Progress Bar */}
          <div className={styles.progressContainer}>
            <div className={styles.progressBar}>
              <div 
                className={styles.progressFilled} 
                style={{ width: `${(currentTime / duration) * 100}%` }}
              />
              <div 
                className={styles.progressBuffered} 
                style={{ width: `${buffered}%` }}
              />
            </div>
            <span className={styles.time}>
              {formatTime(currentTime)} / {formatTime(duration)}
            </span>
          </div>

          {/* Volume Control */}
          <div className={styles.volumeControl}>
            <button onClick={() => changeVolume(volume === 0 ? 1 : 0)}>
              {volume === 0 ? '🔇' : '🔊'}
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
          {showQualitySelector && (
            <div className={styles.qualitySelector}>
              <select 
                value={currentQuality} 
                onChange={(e) => changeQuality(e.target.value)}
                className={styles.qualitySelect}
              >
                <option value="360p">360p</option>
                <option value="480p">480p</option>
                <option value="720p">720p HD</option>
                <option value="1080p">1080p Full HD</option>
              </select>
            </div>
          )}

          {/* Fullscreen Button */}
          <button onClick={toggleFullscreen} className={styles.fullscreenButton}>
            ⛶
          </button>
        </div>
      )}
    </div>
  );
};

export default StreamPlayer;