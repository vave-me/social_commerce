"use client";
import React, { useEffect, useRef, useState, useCallback } from 'react';
import dynamic from 'next/dynamic';
import styles from './HLSVideoPlayer.module.css';

// Dynamically import HLS.js to avoid SSR issues
const HLS = dynamic(() => import('hls.js'), { ssr: false });

const HLSVideoPlayer = ({ 
  streamId, 
  autoPlay = false, 
  controls = true,
  onError,
  onMetadata,
  className,
  showStats = false
}) => {
  const videoRef = useRef(null);
  const hlsRef = useRef(null);
  const [isPlaying, setIsPlaying] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [isMuted, setIsMuted] = useState(false);
  const [currentQuality, setCurrentQuality] = useState('auto');
  const [availableQualities, setAvailableQualities] = useState([]);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [streamStats, setStreamStats] = useState({
    bandwidth: 0,
    downloadSpeed: 0,
    bufferLength: 0,
    droppedFrames: 0
  });

  useEffect(() => {
    const loadHLS = async () => {
      if (!streamId || !videoRef.current) return;

      // Import HLS.js dynamically
      const Hls = (await import('hls.js')).default;
      
      const video = videoRef.current;
      // Use 720p playlist as default since master playlist requires active stream
      const hlsUrl = `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/streams/hls/${streamId}/720p/playlist.m3u8`;

      if (Hls.isSupported()) {
        const hls = new Hls({
          debug: process.env.NODE_ENV === 'development',
          enableWorker: true,
          lowLatencyMode: true,
          backBufferLength: 90,
          maxBufferLength: 30,
          maxMaxBufferLength: 600,
          maxBufferSize: 60 * 1000 * 1000, // 60 MB
          maxBufferHole: 0.5,
          highBufferWatchdogPeriod: 2,
          nudgeOffset: 0.1,
          nudgeMaxRetry: 3,
          maxFragLookUpTolerance: 0.25,
          liveSyncDurationCount: 3,
          liveMaxLatencyDurationCount: Infinity,
          liveDurationInfinity: true,
          preferManagedMediaSource: true,
        });

        hlsRef.current = hls;

        // Load the HLS stream
        hls.loadSource(hlsUrl);
        hls.attachMedia(video);

        // HLS Events
        hls.on(Hls.Events.MANIFEST_PARSED, (event, data) => {
          setIsLoading(false);
          
          // Extract quality levels
          const qualities = hls.levels.map(level => ({
            height: level.height,
            width: level.width,
            bitrate: level.bitrate,
            label: `${level.height}p`
          }));
          setAvailableQualities(qualities);
          
          if (autoPlay) {
            video.play().catch(console.error);
          }
          
          if (onMetadata) {
            onMetadata({
              duration: data.levels[0]?.details?.totalduration,
              qualities,
              isLive: data.levels[0]?.details?.live
            });
          }
        });

        hls.on(Hls.Events.ERROR, (event, data) => {
          console.error('HLS Error:', data);
          setIsLoading(false);
          
          if (data.fatal) {
            switch (data.type) {
              case Hls.ErrorTypes.NETWORK_ERROR:
                console.error('Fatal network error, trying to recover');
                hls.startLoad();
                break;
              case Hls.ErrorTypes.MEDIA_ERROR:
                console.error('Fatal media error, trying to recover');
                hls.recoverMediaError();
                break;
              default:
                console.error('Fatal error, cannot recover');
                if (onError) onError(data);
                hls.destroy();
                break;
            }
          }
        });

        // Update stats periodically
        const statsInterval = setInterval(() => {
          if (video && hls.media) {
            const buffered = video.buffered;
            const bufferLength = buffered.length > 0 
              ? buffered.end(buffered.length - 1) - video.currentTime 
              : 0;

            setStreamStats({
              bandwidth: hls.bandwidthEstimate || 0,
              downloadSpeed: hls.currentLevel >= 0 ? hls.levels[hls.currentLevel].bitrate : 0,
              bufferLength: bufferLength,
              droppedFrames: video.getVideoPlaybackQuality?.()?.droppedVideoFrames || 0
            });
          }
        }, 1000);

        return () => {
          clearInterval(statsInterval);
          if (hlsRef.current) {
            hlsRef.current.destroy();
          }
        };
      } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
        // Native HLS support (Safari)
        video.src = hlsUrl;
        setIsLoading(false);
        
        if (autoPlay) {
          video.play().catch(console.error);
        }
      } else {
        console.error('HLS not supported');
        if (onError) onError({ type: 'UNSUPPORTED' });
      }
    };

    loadHLS();
  }, [streamId, autoPlay, onError, onMetadata]);

  const togglePlay = useCallback(() => {
    const video = videoRef.current;
    if (!video) return;

    if (video.paused) {
      video.play();
      setIsPlaying(true);
    } else {
      video.pause();
      setIsPlaying(false);
    }
  }, []);

  const toggleMute = useCallback(() => {
    const video = videoRef.current;
    if (!video) return;

    video.muted = !video.muted;
    setIsMuted(video.muted);
  }, []);

  const toggleFullscreen = useCallback(() => {
    const container = videoRef.current?.parentElement;
    if (!container) return;

    if (!document.fullscreenElement) {
      container.requestFullscreen();
      setIsFullscreen(true);
    } else {
      document.exitFullscreen();
      setIsFullscreen(false);
    }
  }, []);

  const changeQuality = useCallback((levelIndex) => {
    if (hlsRef.current) {
      const level = parseInt(levelIndex);
      if (level === -1) {
        hlsRef.current.currentLevel = -1; // Auto
        setCurrentQuality('auto');
      } else {
        hlsRef.current.currentLevel = level;
        setCurrentQuality(hlsRef.current.levels[level].height + 'p');
      }
    }
  }, []);

  return (
    <div className={`${styles.playerContainer} ${className || ''}`}>
      <video
        ref={videoRef}
        className={styles.video}
        playsInline
        onPlay={() => setIsPlaying(true)}
        onPause={() => setIsPlaying(false)}
        onLoadStart={() => setIsLoading(true)}
        onLoadedData={() => setIsLoading(false)}
      />

      {isLoading && (
        <div className={styles.loadingOverlay}>
          <div className={styles.spinner}>
            <div className={styles.spinnerCircle}></div>
          </div>
        </div>
      )}

      {controls && (
        <div className={styles.controls}>
          <button onClick={togglePlay} className={styles.playButton}>
            {isPlaying ? (
              <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                <rect x="6" y="4" width="4" height="16" />
                <rect x="14" y="4" width="4" height="16" />
              </svg>
            ) : (
              <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                <path d="M8 5v14l11-7z" />
              </svg>
            )}
          </button>

          <button onClick={toggleMute} className={styles.muteButton}>
            {isMuted ? (
              <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                <path d="M16.5 12c0-1.77-1.02-3.29-2.5-4.03v2.21l2.45 2.45c.03-.2.05-.41.05-.63zm2.5 0c0 .94-.2 1.82-.54 2.64l1.51 1.51C20.63 14.91 21 13.5 21 12c0-4.28-2.99-7.86-7-8.77v2.06c2.89.86 5 3.54 5 6.71zM4.27 3L3 4.27 7.73 9H3v6h4l5 5v-6.73l4.25 4.25c-.67.52-1.42.93-2.25 1.18v2.06c1.38-.31 2.63-.95 3.69-1.81L19.73 21 21 19.73l-9-9L4.27 3zM12 4L9.91 6.09 12 8.18V4z"/>
              </svg>
            ) : (
              <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                <path d="M3 9v6h4l5 5V4L7 9H3zm13.5 3c0-1.77-1.02-3.29-2.5-4.03v8.05c1.48-.73 2.5-2.25 2.5-4.02zM14 3.23v2.06c2.89.86 5 3.54 5 6.71s-2.11 5.85-5 6.71v2.06c4.01-.91 7-4.49 7-8.77s-2.99-7.86-7-8.77z"/>
              </svg>
            )}
          </button>

          <div className={styles.qualitySelector}>
            <select 
              value={currentQuality === 'auto' ? '-1' : availableQualities.findIndex(q => q.label === currentQuality)} 
              onChange={(e) => changeQuality(e.target.value)}
              className={styles.qualityDropdown}
            >
              <option value="-1">Auto</option>
              {availableQualities.map((q, index) => (
                <option key={index} value={index}>
                  {q.label}
                </option>
              ))}
            </select>
          </div>

          <div className={styles.spacer}></div>

          <button onClick={toggleFullscreen} className={styles.fullscreenButton}>
            <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
              <path d="M7 14H5v5h5v-2H7v-3zm-2-4h2V7h3V5H5v5zm12 7h-3v2h5v-5h-2v3zM14 5v2h3v3h2V5h-5z"/>
            </svg>
          </button>
        </div>
      )}

      {showStats && process.env.NODE_ENV === 'development' && (
        <div className={styles.statsOverlay}>
          <div>Bandwidth: {(streamStats.bandwidth / 1000000).toFixed(2)} Mbps</div>
          <div>Buffer: {streamStats.bufferLength.toFixed(1)}s</div>
          <div>Dropped Frames: {streamStats.droppedFrames}</div>
          <div>Quality: {currentQuality}</div>
        </div>
      )}
    </div>
  );
};

export default HLSVideoPlayer;