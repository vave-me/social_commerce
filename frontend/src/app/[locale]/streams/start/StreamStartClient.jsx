"use client";
import React, { useState, useCallback, useRef, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useSelector } from 'react-redux';
import { streamingClient } from '@/api/client/streamingClient';
import { Video, Radio, Settings, Copy, Eye, EyeOff, AlertCircle, Check, Loader } from '@/icons';
import styles from './StreamStart.module.css';

const StreamStartClient = ({ locale }) => {
  const t = useTranslations('Streams');
  const router = useRouter();
  const user = useSelector(state => state.user?.user);
  
  // Stream configuration
  const [streamConfig, setStreamConfig] = useState({
    title: '',
    description: '',
    category: 'general',
    privacy: 'public',
    allowChat: true,
    allowDonations: false,
    maxQuality: '1080p',
    recordStream: false
  });
  
  // Stream state
  const [isStarting, setIsStarting] = useState(false);
  const [streamKey, setStreamKey] = useState('');
  const [streamUrl, setStreamUrl] = useState('');
  const [isLive, setIsLive] = useState(false);
  const [error, setError] = useState(null);
  const [showStreamKey, setShowStreamKey] = useState(false);
  const [streamStats, setStreamStats] = useState(null);
  
  // Media refs
  const videoRef = useRef(null);
  const mediaStreamRef = useRef(null);
  const mediaRecorderRef = useRef(null);
  const streamIdRef = useRef(null);
  
  // Categories for streaming
  const categories = [
    { value: 'sports', label: t('category_sports', { default: 'Sports' }) },
    { value: 'gaming', label: t('category_gaming', { default: 'Gaming' }) },
    { value: 'music', label: t('category_music', { default: 'Music' }) },
    { value: 'education', label: t('category_education', { default: 'Education' }) },
    { value: 'entertainment', label: t('category_entertainment', { default: 'Entertainment' }) },
    { value: 'general', label: t('category_general', { default: 'General' }) }
  ];
  
  // Quality options
  const qualityOptions = [
    { value: '480p', label: '480p - Standard', bitrate: 1000000 },
    { value: '720p', label: '720p - HD', bitrate: 2500000 },
    { value: '1080p', label: '1080p - Full HD', bitrate: 4000000 },
    { value: '1440p', label: '1440p - 2K', bitrate: 6000000 },
    { value: '4k', label: '4K - Ultra HD', bitrate: 12000000 }
  ];
  
  // Initialize media stream
  const initializeMediaStream = useCallback(async () => {
    try {
      // Check if mediaDevices API is available
      if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
        throw new Error('Your browser does not support media streaming. Please use a modern browser.');
      }

      // Check for HTTPS (required for getUserMedia in most browsers)
      if (window.location.protocol !== 'https:' && window.location.hostname !== 'localhost') {
        throw new Error('Camera/microphone access requires HTTPS. Please use a secure connection.');
      }

      const quality = qualityOptions.find(q => q.value === streamConfig.maxQuality);
      
      // Start with basic constraints and fallback if needed
      let constraints = {
        video: {
          width: { ideal: quality.value === '4k' ? 3840 : quality.value === '1440p' ? 2560 : quality.value === '1080p' ? 1920 : quality.value === '720p' ? 1280 : 854 },
          height: { ideal: quality.value === '4k' ? 2160 : quality.value === '1440p' ? 1440 : quality.value === '1080p' ? 1080 : quality.value === '720p' ? 720 : 480 },
          frameRate: { ideal: 30, max: 60 },
          facingMode: 'user'
        },
        audio: {
          echoCancellation: true,
          noiseSuppression: true,
          autoGainControl: true,
          sampleRate: { ideal: 48000 }
        }
      };
      
      let stream;
      try {
        // Try with full constraints first
        stream = await navigator.mediaDevices.getUserMedia(constraints);
      } catch (initialError) {
        console.warn('Failed with full constraints, trying basic constraints:', initialError);
        
        // Fallback to basic constraints
        constraints = {
          video: true,
          audio: true
        };
        
        try {
          stream = await navigator.mediaDevices.getUserMedia(constraints);
        } catch (fallbackError) {
          // Provide specific error messages based on error type
          if (fallbackError.name === 'NotAllowedError' || fallbackError.name === 'PermissionDeniedError') {
            throw new Error('Camera/microphone permission denied. Please allow access in your browser settings and reload the page.');
          } else if (fallbackError.name === 'NotFoundError' || fallbackError.name === 'DevicesNotFoundError') {
            throw new Error('No camera or microphone found. Please connect a device and try again.');
          } else if (fallbackError.name === 'NotReadableError' || fallbackError.name === 'TrackStartError') {
            throw new Error('Camera or microphone is already in use by another application. Please close other apps and try again.');
          } else if (fallbackError.name === 'OverconstrainedError') {
            throw new Error('Your camera does not support the requested quality. Trying with default settings.');
          } else {
            throw fallbackError;
          }
        }
      }
      
      mediaStreamRef.current = stream;
      
      if (videoRef.current) {
        videoRef.current.srcObject = stream;
        // Ensure video plays
        videoRef.current.play().catch(e => console.warn('Video autoplay failed:', e));
      }
      
      return stream;
    } catch (error) {
      console.error('Failed to access media devices:', error);
      setError(error.message || t('error_media_access', { default: 'Failed to access camera/microphone. Please check permissions.' }));
      throw error;
    }
  }, [streamConfig.maxQuality, t]);
  
  // Generate stream key - using CreateLiveStream instead
  const generateStreamKey = useCallback(async () => {
    try {
      // Use CreateLiveStream which actually exists in the backend
      const response = await streamingClient.createLiveStream({
        title: streamConfig.title || 'Live Stream',
        description: streamConfig.description,
        userId: user?.userId || user?.id || 'anonymous'
      });
      setStreamKey(response.streamKey);
      setStreamUrl(response.rtmpUrl);
      streamIdRef.current = response.liveStreamId;
      return response;
    } catch (error) {
      console.error('Failed to create live stream:', error);
      setError(t('error_stream_key', { default: 'Failed to create live stream. Please try again.' }));
      throw error;
    }
  }, [user, t, streamConfig]);
  
  // Start streaming
  const startStream = useCallback(async () => {
    setIsStarting(true);
    setError(null);
    
    try {
      // Validate configuration
      if (!streamConfig.title.trim()) {
        throw new Error(t('error_title_required', { default: 'Stream title is required' }));
      }
      
      // Initialize media stream
      const mediaStream = await initializeMediaStream();
      
      // Generate stream key if not exists
      if (!streamKey) {
        await generateStreamKey();
      }
      
      // Start live stream on server
      const streamData = {
        title: streamConfig.title,
        description: streamConfig.description,
        category: streamConfig.category,
        privacy: streamConfig.privacy,
        userId: user?.userId || 'anonymous',
        streamKey: streamKey,
        settings: {
          allowChat: streamConfig.allowChat,
          allowDonations: streamConfig.allowDonations,
          maxQuality: streamConfig.maxQuality,
          recordStream: streamConfig.recordStream
        }
      };
      
      // Use the stream ID from the previous createLiveStream call
      if (!streamIdRef.current) {
        throw new Error('Stream ID not available');
      }
      
      const response = await streamingClient.startLiveStream(streamIdRef.current, streamData);
      // Response already has streamId set from createLiveStream
      
      // Setup MediaRecorder for streaming
      const quality = qualityOptions.find(q => q.value === streamConfig.maxQuality);
      const options = {
        mimeType: 'video/webm;codecs=vp9,opus',
        videoBitsPerSecond: quality.bitrate
      };
      
      if (!MediaRecorder.isTypeSupported(options.mimeType)) {
        options.mimeType = 'video/webm;codecs=vp8,opus';
      }
      
      const mediaRecorder = new MediaRecorder(mediaStream, options);
      mediaRecorderRef.current = mediaRecorder;
      
      // Handle data chunks
      mediaRecorder.ondataavailable = async (event) => {
        if (event.data.size > 0 && streamIdRef.current) {
          // In production, send to streaming server via WebRTC or WebSocket
          // For now, we'll use the streaming client to handle it
          try {
            // This would typically send to your streaming server
            console.log('Stream chunk size:', event.data.size);
          } catch (error) {
            console.error('Failed to send stream chunk:', error);
          }
        }
      };
      
      // Start recording in chunks
      mediaRecorder.start(1000); // Send data every second
      
      setIsLive(true);
      
      // Connect to stream updates via WebSocket
      const ws = streamingClient.connectToStreamUpdates(streamIdRef.current, (data) => {
        setStreamStats(data);
      });
      
      // Start monitoring stream stats
      startStatsMonitoring();
      
    } catch (error) {
      console.error('Failed to start stream:', error);
      setError(error.message || t('error_start_stream', { default: 'Failed to start stream. Please try again.' }));
    } finally {
      setIsStarting(false);
    }
  }, [streamConfig, streamKey, user, t, initializeMediaStream, generateStreamKey]);
  
  // Stop streaming
  const stopStream = useCallback(async () => {
    try {
      // Stop media recorder
      if (mediaRecorderRef.current && mediaRecorderRef.current.state !== 'inactive') {
        mediaRecorderRef.current.stop();
      }
      
      // Stop media stream tracks
      if (mediaStreamRef.current) {
        mediaStreamRef.current.getTracks().forEach(track => track.stop());
      }
      
      // Stop stream on server
      if (streamIdRef.current) {
        await streamingClient.stopLiveStream(streamIdRef.current);
      }
      
      // Reset video element
      if (videoRef.current) {
        videoRef.current.srcObject = null;
      }
      
      // Reset state
      setIsLive(false);
      setStreamStats(null);
      streamIdRef.current = null;
      
    } catch (error) {
      console.error('Failed to stop stream:', error);
      setError(t('error_stop_stream', { default: 'Failed to stop stream properly.' }));
    }
  }, [t]);
  
  // Monitor stream statistics
  const startStatsMonitoring = useCallback(() => {
    const interval = setInterval(async () => {
      if (streamIdRef.current && isLive) {
        try {
          const stats = await streamingClient.getStreamStats(streamIdRef.current);
          setStreamStats(stats);
        } catch (error) {
          console.error('Failed to fetch stream stats:', error);
        }
      }
    }, 5000); // Update every 5 seconds
    
    return () => clearInterval(interval);
  }, [isLive]);
  
  // Copy stream key to clipboard
  const copyStreamKey = useCallback(() => {
    if (streamKey) {
      navigator.clipboard.writeText(streamKey);
      // Show success feedback
    }
  }, [streamKey]);
  
  // Copy RTMP URL to clipboard
  const copyStreamUrl = useCallback(() => {
    if (streamUrl) {
      navigator.clipboard.writeText(streamUrl);
      // Show success feedback
    }
  }, [streamUrl]);
  
  // Cleanup on unmount
  useEffect(() => {
    return () => {
      if (isLive) {
        stopStream();
      }
    };
  }, [isLive, stopStream]);
  
  // Request media permissions on mount
  useEffect(() => {
    initializeMediaStream().catch(console.error);
  }, []);
  
  return (
    <div className={styles.container}>
      {/* Header */}
      <div className={styles.header}>
        <h1 className={styles.title}>
          <Radio className={styles.titleIcon} />
          {t('start_stream_title', { default: 'Start Live Stream' })}
        </h1>
        <p className={styles.subtitle}>
          {t('start_stream_subtitle', { default: 'Go live and share your content with the world' })}
        </p>
      </div>
      
      {/* Error Message */}
      {error && (
        <div className={styles.errorMessage}>
          <AlertCircle size={20} />
          <span>{error}</span>
        </div>
      )}
      
      {/* Main Content */}
      <div className={styles.content}>
        {/* Video Preview */}
        <div className={styles.videoSection}>
          <div className={styles.videoContainer}>
            <video
              ref={videoRef}
              className={styles.video}
              autoPlay
              muted
              playsInline
            />
            {isLive && (
              <div className={styles.liveIndicator}>
                <span className={styles.liveDot} />
                LIVE
              </div>
            )}
          </div>
          
          {/* Stream Stats */}
          {isLive && streamStats && (
            <div className={styles.statsContainer}>
              <div className={styles.stat}>
                <span className={styles.statLabel}>{t('viewers', { default: 'Viewers' })}</span>
                <span className={styles.statValue}>{streamStats.viewers || 0}</span>
              </div>
              <div className={styles.stat}>
                <span className={styles.statLabel}>{t('duration', { default: 'Duration' })}</span>
                <span className={styles.statValue}>{streamStats.duration || '00:00:00'}</span>
              </div>
              <div className={styles.stat}>
                <span className={styles.statLabel}>{t('bitrate', { default: 'Bitrate' })}</span>
                <span className={styles.statValue}>{streamStats.bitrate || '0 kbps'}</span>
              </div>
            </div>
          )}
        </div>
        
        {/* Configuration */}
        <div className={styles.configSection}>
          {/* Stream Details */}
          <div className={styles.formGroup}>
            <label className={styles.label}>
              {t('stream_title', { default: 'Stream Title' })} *
            </label>
            <input
              type="text"
              className={styles.input}
              value={streamConfig.title}
              onChange={(e) => setStreamConfig({ ...streamConfig, title: e.target.value })}
              placeholder={t('stream_title_placeholder', { default: 'Enter stream title...' })}
              disabled={isLive}
            />
          </div>
          
          <div className={styles.formGroup}>
            <label className={styles.label}>
              {t('description', { default: 'Description' })}
            </label>
            <textarea
              className={styles.textarea}
              value={streamConfig.description}
              onChange={(e) => setStreamConfig({ ...streamConfig, description: e.target.value })}
              placeholder={t('description_placeholder', { default: 'Tell viewers what your stream is about...' })}
              rows={3}
              disabled={isLive}
            />
          </div>
          
          <div className={styles.formRow}>
            <div className={styles.formGroup}>
              <label className={styles.label}>
                {t('category', { default: 'Category' })}
              </label>
              <select
                className={styles.select}
                value={streamConfig.category}
                onChange={(e) => setStreamConfig({ ...streamConfig, category: e.target.value })}
                disabled={isLive}
              >
                {categories.map(cat => (
                  <option key={cat.value} value={cat.value}>{cat.label}</option>
                ))}
              </select>
            </div>
            
            <div className={styles.formGroup}>
              <label className={styles.label}>
                {t('quality', { default: 'Stream Quality' })}
              </label>
              <select
                className={styles.select}
                value={streamConfig.maxQuality}
                onChange={(e) => setStreamConfig({ ...streamConfig, maxQuality: e.target.value })}
                disabled={isLive}
              >
                {qualityOptions.map(quality => (
                  <option key={quality.value} value={quality.value}>{quality.label}</option>
                ))}
              </select>
            </div>
          </div>
          
          {/* Privacy Settings */}
          <div className={styles.formGroup}>
            <label className={styles.label}>
              {t('privacy', { default: 'Privacy' })}
            </label>
            <div className={styles.radioGroup}>
              <label className={styles.radioLabel}>
                <input
                  type="radio"
                  value="public"
                  checked={streamConfig.privacy === 'public'}
                  onChange={(e) => setStreamConfig({ ...streamConfig, privacy: e.target.value })}
                  disabled={isLive}
                />
                {t('public', { default: 'Public' })}
              </label>
              <label className={styles.radioLabel}>
                <input
                  type="radio"
                  value="unlisted"
                  checked={streamConfig.privacy === 'unlisted'}
                  onChange={(e) => setStreamConfig({ ...streamConfig, privacy: e.target.value })}
                  disabled={isLive}
                />
                {t('unlisted', { default: 'Unlisted' })}
              </label>
              <label className={styles.radioLabel}>
                <input
                  type="radio"
                  value="private"
                  checked={streamConfig.privacy === 'private'}
                  onChange={(e) => setStreamConfig({ ...streamConfig, privacy: e.target.value })}
                  disabled={isLive}
                />
                {t('private', { default: 'Private' })}
              </label>
            </div>
          </div>
          
          {/* Stream Settings */}
          <div className={styles.settingsGroup}>
            <label className={styles.checkboxLabel}>
              <input
                type="checkbox"
                checked={streamConfig.allowChat}
                onChange={(e) => setStreamConfig({ ...streamConfig, allowChat: e.target.checked })}
                disabled={isLive}
              />
              {t('allow_chat', { default: 'Allow chat' })}
            </label>
            
            <label className={styles.checkboxLabel}>
              <input
                type="checkbox"
                checked={streamConfig.allowDonations}
                onChange={(e) => setStreamConfig({ ...streamConfig, allowDonations: e.target.checked })}
                disabled={isLive}
              />
              {t('allow_donations', { default: 'Allow donations' })}
            </label>
            
            <label className={styles.checkboxLabel}>
              <input
                type="checkbox"
                checked={streamConfig.recordStream}
                onChange={(e) => setStreamConfig({ ...streamConfig, recordStream: e.target.checked })}
                disabled={isLive}
              />
              {t('record_stream', { default: 'Record stream for later' })}
            </label>
          </div>
          
          {/* Stream Key Section */}
          {streamKey && (
            <div className={styles.streamKeySection}>
              <h3 className={styles.sectionTitle}>
                {t('streaming_credentials', { default: 'Streaming Credentials' })}
              </h3>
              
              <div className={styles.credentialGroup}>
                <label className={styles.label}>
                  {t('stream_key', { default: 'Stream Key' })}
                </label>
                <div className={styles.inputGroup}>
                  <input
                    type={showStreamKey ? 'text' : 'password'}
                    className={styles.input}
                    value={streamKey}
                    readOnly
                  />
                  <button
                    className={styles.iconButton}
                    onClick={() => setShowStreamKey(!showStreamKey)}
                    type="button"
                  >
                    {showStreamKey ? <EyeOff size={20} /> : <Eye size={20} />}
                  </button>
                  <button
                    className={styles.iconButton}
                    onClick={copyStreamKey}
                    type="button"
                  >
                    <Copy size={20} />
                  </button>
                </div>
              </div>
              
              <div className={styles.credentialGroup}>
                <label className={styles.label}>
                  {t('rtmp_url', { default: 'RTMP URL' })}
                </label>
                <div className={styles.inputGroup}>
                  <input
                    type="text"
                    className={styles.input}
                    value={streamUrl || 'rtmp://stream.premier-goal.com/live'}
                    readOnly
                  />
                  <button
                    className={styles.iconButton}
                    onClick={copyStreamUrl}
                    type="button"
                  >
                    <Copy size={20} />
                  </button>
                </div>
              </div>
            </div>
          )}
          
          {/* Action Buttons */}
          <div className={styles.actions}>
            {!isLive ? (
              <button
                className={styles.startButton}
                onClick={startStream}
                disabled={isStarting}
              >
                {isStarting ? (
                  <>
                    <Loader className={styles.spinner} size={20} />
                    {t('starting', { default: 'Starting...' })}
                  </>
                ) : (
                  <>
                    <Radio size={20} />
                    {t('go_live', { default: 'Go Live' })}
                  </>
                )}
              </button>
            ) : (
              <button
                className={styles.stopButton}
                onClick={stopStream}
              >
                {t('end_stream', { default: 'End Stream' })}
              </button>
            )}
            
            {!streamKey && !isLive && (
              <button
                className={styles.secondaryButton}
                onClick={generateStreamKey}
              >
                {t('generate_key', { default: 'Generate Stream Key' })}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};

export default StreamStartClient;