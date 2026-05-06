# Frontend Streaming Integration Plan

## Overview
This document outlines the complete integration plan for HLS streaming in the frontend React/Next.js application.

## Current State Analysis

### ✅ Existing Components
1. **StreamsAPI Client** (`src/api/client/streamsApi.jsx`)
   - Already has basic CRUD operations
   - Missing HLS-specific endpoints
   
2. **useStreams Hook** (`src/hooks/useStreams.jsx`)
   - React Query integration
   - Missing live streaming hooks

3. **StreamCard Component** (`src/components/streams/StreamCard.jsx`)
   - Display component for stream listings
   - Missing live indicator animations

## Required Implementations

### 1. Enhanced Streaming API Client

```jsx
// src/api/client/streamingClient.jsx
import axiosInstance from '@/api/axiosInstance';

const HLS_BASE = process.env.NEXT_PUBLIC_HLS_BASE_URL || 'http://localhost:8040';
const STREAMS_API = process.env.NEXT_PUBLIC_STREAMS_API_URL || 'http://localhost:8040/api/streams';

class StreamingClient {
  constructor() {
    this.client = axiosInstance;
    this.hlsBase = HLS_BASE;
    this.apiBase = STREAMS_API;
  }

  // Live Streaming Management
  async startLiveStream(data) {
    const response = await this.client.post(`${this.apiBase}/live/start`, data);
    return response.data;
  }

  async stopLiveStream(streamId) {
    const response = await this.client.post(`${this.apiBase}/live/${streamId}/stop`);
    return response.data;
  }

  async getStreamingURL(streamId) {
    const response = await this.client.get(`${this.apiBase}/${streamId}/hls`);
    return {
      ...response.data,
      masterPlaylistUrl: `${this.hlsBase}/hls/${streamId}/master.m3u8`,
      liveUrl: `${this.hlsBase}/hls/live/${streamId}/index.m3u8`,
      cdnUrl: response.data.cdnUrl || null
    };
  }

  async getStreamStats(streamId) {
    const response = await this.client.get(`${this.apiBase}/${streamId}/stats`);
    return response.data;
  }

  // Stream Key Management
  async generateStreamKey(userId) {
    const response = await this.client.post(`${this.apiBase}/stream-key/generate`, { userId });
    return response.data;
  }

  async validateStreamKey(streamKey) {
    const response = await this.client.post(`${this.apiBase}/stream-key/validate`, { streamKey });
    return response.data;
  }

  // HLS Direct URLs
  getHLSMasterPlaylist(streamId) {
    return `${this.hlsBase}/hls/${streamId}/master.m3u8`;
  }

  getHLSLivePlaylist(streamId) {
    return `${this.hlsBase}/hls/live/${streamId}/index.m3u8`;
  }

  getHLSSegment(streamId, quality, segment) {
    return `${this.hlsBase}/hls/${streamId}/${quality}/${segment}`;
  }

  // WebSocket for live updates
  connectToStreamUpdates(streamId, onUpdate) {
    const ws = new WebSocket(`${this.hlsBase.replace('http', 'ws')}/ws/stream/${streamId}`);
    
    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      onUpdate(data);
    };

    return ws;
  }
}

export const streamingClient = new StreamingClient();
```

### 2. HLS Video Player Component

```jsx
// src/components/VideoPlayer/HLSVideoPlayer.jsx
"use client";
import React, { useEffect, useRef, useState, useCallback } from 'react';
import Hls from 'hls.js';
import { Play, Pause, Volume2, VolumeX, Maximize, Settings, Loader } from '@/icons';
import styles from './HLSVideoPlayer.module.css';

const HLSVideoPlayer = ({ 
  streamId, 
  autoPlay = false, 
  controls = true,
  onError,
  onMetadata,
  className 
}) => {
  const videoRef = useRef(null);
  const hlsRef = useRef(null);
  const [isPlaying, setIsPlaying] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [isMuted, setIsMuted] = useState(false);
  const [currentQuality, setCurrentQuality] = useState('auto');
  const [availableQualities, setAvailableQualities] = useState([]);
  const [streamStats, setStreamStats] = useState({
    bandwidth: 0,
    downloadSpeed: 0,
    bufferLength: 0,
    droppedFrames: 0
  });

  useEffect(() => {
    if (!streamId || !videoRef.current) return;

    const video = videoRef.current;
    const hlsUrl = `${process.env.NEXT_PUBLIC_HLS_BASE_URL}/hls/${streamId}/master.m3u8`;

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
    } else {
      document.exitFullscreen();
    }
  }, []);

  const changeQuality = useCallback((levelIndex) => {
    if (hlsRef.current) {
      if (levelIndex === -1) {
        hlsRef.current.currentLevel = -1; // Auto
        setCurrentQuality('auto');
      } else {
        hlsRef.current.currentLevel = levelIndex;
        setCurrentQuality(hlsRef.current.levels[levelIndex].height + 'p');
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
          <Loader className={styles.spinner} />
        </div>
      )}

      {controls && (
        <div className={styles.controls}>
          <button onClick={togglePlay} className={styles.playButton}>
            {isPlaying ? <Pause /> : <Play />}
          </button>

          <button onClick={toggleMute} className={styles.muteButton}>
            {isMuted ? <VolumeX /> : <Volume2 />}
          </button>

          <div className={styles.qualitySelector}>
            <Settings className={styles.settingsIcon} />
            <select 
              value={currentQuality} 
              onChange={(e) => changeQuality(parseInt(e.target.value))}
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

          <button onClick={toggleFullscreen} className={styles.fullscreenButton}>
            <Maximize />
          </button>
        </div>
      )}

      {process.env.NODE_ENV === 'development' && (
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
```

### 3. Live Streaming Hooks

```jsx
// src/hooks/useLiveStreaming.jsx
import { useState, useEffect, useCallback } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { streamingClient } from '@/api/client/streamingClient';
import { useAuth } from '@/context/AuthContext';

export const useLiveStream = (streamId) => {
  const [viewerCount, setViewerCount] = useState(0);
  const [streamStatus, setStreamStatus] = useState('offline');
  const [ws, setWs] = useState(null);

  useEffect(() => {
    if (!streamId) return;

    const websocket = streamingClient.connectToStreamUpdates(streamId, (data) => {
      if (data.type === 'viewer_update') {
        setViewerCount(data.count);
      }
      if (data.type === 'status_update') {
        setStreamStatus(data.status);
      }
    });

    setWs(websocket);

    return () => {
      websocket?.close();
    };
  }, [streamId]);

  return { viewerCount, streamStatus, ws };
};

export const useStartLiveStream = () => {
  const queryClient = useQueryClient();
  const { user } = useAuth();

  return useMutation({
    mutationFn: (data) => streamingClient.startLiveStream({
      ...data,
      userId: user?.id
    }),
    onSuccess: (data) => {
      queryClient.invalidateQueries(['streams', 'live']);
      return data;
    }
  });
};

export const useStopLiveStream = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (streamId) => streamingClient.stopLiveStream(streamId),
    onSuccess: () => {
      queryClient.invalidateQueries(['streams', 'live']);
    }
  });
};

export const useStreamingURL = (streamId) => {
  return useQuery({
    queryKey: ['streaming', 'url', streamId],
    queryFn: () => streamingClient.getStreamingURL(streamId),
    enabled: !!streamId,
    staleTime: 1000 * 60 * 5, // 5 minutes
  });
};

export const useStreamStats = (streamId, interval = 5000) => {
  return useQuery({
    queryKey: ['streaming', 'stats', streamId],
    queryFn: () => streamingClient.getStreamStats(streamId),
    enabled: !!streamId,
    refetchInterval: interval,
  });
};
```

### 4. Live Streaming Page

```jsx
// src/app/[locale]/streams/[slug]/page.jsx
"use client";
import React, { useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import HLSVideoPlayer from '@/components/VideoPlayer/HLSVideoPlayer';
import StreamInfo from '@/components/streams/StreamInfo';
import StreamChat from '@/components/streams/StreamChat';
import { useStream } from '@/hooks/useStreams';
import { useLiveStream, useStreamStats } from '@/hooks/useLiveStreaming';
import styles from './StreamPage.module.css';

export default function StreamPage() {
  const { streamId } = useParams();
  const { data: stream, isLoading: streamLoading } = useStream(streamId);
  const { viewerCount, streamStatus } = useLiveStream(streamId);
  const { data: stats } = useStreamStats(streamId);
  const [showChat, setShowChat] = useState(true);

  if (streamLoading) {
    return <div className={styles.loading}>Loading stream...</div>;
  }

  if (!stream) {
    return <div className={styles.error}>Stream not found</div>;
  }

  return (
    <div className={styles.streamPage}>
      <div className={styles.mainContent}>
        <div className={styles.playerSection}>
          <HLSVideoPlayer
            streamId={streamId}
            autoPlay={true}
            className={styles.player}
            onError={(error) => console.error('Player error:', error)}
          />
          
          {streamStatus === 'live' && (
            <div className={styles.liveIndicator}>
              <span className={styles.liveDot}></span>
              LIVE - {viewerCount} viewers
            </div>
          )}
        </div>

        <StreamInfo 
          stream={stream}
          stats={stats}
          className={styles.streamInfo}
        />
      </div>

      {showChat && (
        <div className={styles.sidePanel}>
          <StreamChat 
            streamId={streamId}
            onClose={() => setShowChat(false)}
          />
        </div>
      )}
    </div>
  );
}
```

### 5. Broadcaster Dashboard

```jsx
// src/app/[locale]/broadcast/dashboard/page.jsx
"use client";
import React, { useState, useEffect } from 'react';
import { useAuth } from '@/context/AuthContext';
import { useStartLiveStream, useStopLiveStream } from '@/hooks/useLiveStreaming';
import { streamingClient } from '@/api/client/streamingClient';
import styles from './BroadcastDashboard.module.css';

export default function BroadcastDashboard() {
  const { user } = useAuth();
  const [streamKey, setStreamKey] = useState('');
  const [isLive, setIsLive] = useState(false);
  const [streamSettings, setStreamSettings] = useState({
    title: '',
    description: '',
    tags: [],
    isPrivate: false
  });
  
  const startStream = useStartLiveStream();
  const stopStream = useStopLiveStream();

  useEffect(() => {
    // Generate stream key on mount
    if (user?.id) {
      streamingClient.generateStreamKey(user.id).then(data => {
        setStreamKey(data.streamKey);
      });
    }
  }, [user]);

  const handleStartStream = async () => {
    try {
      const result = await startStream.mutateAsync(streamSettings);
      setIsLive(true);
      console.log('Stream started:', result);
    } catch (error) {
      console.error('Failed to start stream:', error);
    }
  };

  const handleStopStream = async () => {
    try {
      await stopStream.mutateAsync(streamKey);
      setIsLive(false);
    } catch (error) {
      console.error('Failed to stop stream:', error);
    }
  };

  return (
    <div className={styles.dashboard}>
      <h1>Broadcast Dashboard</h1>
      
      <div className={styles.streamKeySection}>
        <h2>Your Stream Key</h2>
        <div className={styles.streamKey}>
          <input 
            type="password" 
            value={streamKey} 
            readOnly 
            className={styles.keyInput}
          />
          <button 
            onClick={() => navigator.clipboard.writeText(streamKey)}
            className={styles.copyButton}
          >
            Copy
          </button>
        </div>
        
        <div className={styles.streamUrls}>
          <div>
            <strong>RTMP URL:</strong>
            <code>rtmp://localhost:1935/live</code>
          </div>
          <div>
            <strong>SRT URL:</strong>
            <code>srt://localhost:4578?streamid={streamKey}</code>
          </div>
        </div>
      </div>

      <div className={styles.streamSettings}>
        <h2>Stream Settings</h2>
        <input
          type="text"
          placeholder="Stream Title"
          value={streamSettings.title}
          onChange={(e) => setStreamSettings({...streamSettings, title: e.target.value})}
          className={styles.input}
        />
        <textarea
          placeholder="Stream Description"
          value={streamSettings.description}
          onChange={(e) => setStreamSettings({...streamSettings, description: e.target.value})}
          className={styles.textarea}
        />
      </div>

      <div className={styles.controls}>
        {!isLive ? (
          <button 
            onClick={handleStartStream}
            className={styles.startButton}
            disabled={!streamSettings.title}
          >
            Start Streaming
          </button>
        ) : (
          <button 
            onClick={handleStopStream}
            className={styles.stopButton}
          >
            Stop Streaming
          </button>
        )}
      </div>

      {isLive && (
        <div className={styles.liveStatus}>
          <span className={styles.liveDot}></span>
          You are live!
        </div>
      )}
    </div>
  );
}
```

## Environment Variables

Add to `.env.local`:

```env
# Streaming Configuration
NEXT_PUBLIC_STREAMS_API_URL=http://localhost:8040
NEXT_PUBLIC_HLS_BASE_URL=http://localhost:8040
NEXT_PUBLIC_CDN_URL=https://cdn.example.com
NEXT_PUBLIC_WEBSOCKET_URL=ws://localhost:8040
```

## NPM Dependencies

```json
{
  "dependencies": {
    "hls.js": "^1.5.1",
    "@tanstack/react-query": "^5.17.0",
    "axios": "^1.6.5",
    "socket.io-client": "^4.6.0"
  }
}
```

## Testing the Integration

### 1. Test HLS Playback
```bash
# Start streaming server
cd ../streams && make run

# Test with sample stream
open http://localhost:3000/streams/test-stream-id
```

### 2. Test Live Streaming
```bash
# Start RTMP stream with OBS or FFmpeg
ffmpeg -re -i test.mp4 -c copy -f flv rtmp://localhost:1935/live/your-stream-key

# View live stream
open http://localhost:3000/streams/live/your-stream-id
```

### 3. Test Stream Dashboard
```bash
# Login as broadcaster
open http://localhost:3000/broadcast/dashboard
```

## Performance Optimizations

1. **Lazy Load HLS.js**: Only load when video player is needed
2. **Prefetch Stream Data**: Use React Query prefetching for stream metadata
3. **CDN Integration**: Serve HLS segments from CDN for better performance
4. **WebWorker**: Use HLS.js worker for better performance
5. **Adaptive Bitrate**: Auto-select quality based on connection speed

## Security Considerations

1. **Stream Key Protection**: Never expose stream keys in frontend
2. **CORS Configuration**: Properly configure CORS for HLS endpoints
3. **Authentication**: Verify user access before showing streams
4. **DRM Support**: Add DRM for premium content (future enhancement)
5. **Rate Limiting**: Implement rate limiting for API calls

## Monitoring

1. **Stream Analytics**: Track viewer count, watch time, quality switches
2. **Error Tracking**: Log player errors to Sentry
3. **Performance Metrics**: Monitor buffering, startup time, rebuffering ratio
4. **User Engagement**: Track play rate, completion rate, interaction rate