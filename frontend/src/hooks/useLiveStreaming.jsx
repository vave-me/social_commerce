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

export const useCreateLiveStream = () => {
  const queryClient = useQueryClient();
  const { user } = useAuth();

  return useMutation({
    mutationFn: (data) => streamingClient.createLiveStream({
      ...data,
      userId: user?.id || user?.userId || 'anonymous'
    }),
    onSuccess: (data) => {
      queryClient.invalidateQueries(['streams', 'live']);
      return data;
    },
    onError: (error) => {
      console.error('Failed to create live stream:', error);
    }
  });
};

export const useStartLiveStream = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ streamId, streamKey }) => 
      streamingClient.startLiveStream(streamId, { streamKey }),
    onSuccess: (data) => {
      queryClient.invalidateQueries(['streams', 'live']);
      return data;
    },
    onError: (error) => {
      console.error('Failed to start live stream:', error);
    }
  });
};

export const useStopLiveStream = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (streamId) => streamingClient.stopLiveStream(streamId),
    onSuccess: () => {
      queryClient.invalidateQueries(['streams', 'live']);
    },
    onError: (error) => {
      console.error('Failed to stop live stream:', error);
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


export const useActiveLiveStreams = () => {
  return useQuery({
    queryKey: ['streams', 'live', 'active'],
    queryFn: () => streamingClient.getActiveLiveStreams(),
    refetchInterval: 10000, // Refresh every 10 seconds
  });
};

export const useStreamManifest = (streamId) => {
  return useQuery({
    queryKey: ['streaming', 'manifest', streamId],
    queryFn: () => streamingClient.getStreamManifest(streamId),
    enabled: !!streamId,
    staleTime: 1000 * 60 * 10, // 10 minutes
  });
};

export const useRecordViewerMetrics = () => {
  return useMutation({
    mutationFn: ({ streamId, metrics }) => 
      streamingClient.recordViewerMetrics(streamId, metrics),
    onError: (error) => {
      console.error('Failed to record viewer metrics:', error);
    }
  });
};

// Hook for tracking viewer engagement
export const useViewerEngagement = (streamId) => {
  const [startTime] = useState(Date.now());
  const [watchTime, setWatchTime] = useState(0);
  const recordMetrics = useRecordViewerMetrics();

  useEffect(() => {
    if (!streamId) return;

    const interval = setInterval(() => {
      const currentWatchTime = Date.now() - startTime;
      setWatchTime(currentWatchTime);

      // Record metrics every 30 seconds
      if (currentWatchTime % 30000 < 1000) {
        recordMetrics.mutate({
          streamId,
          metrics: {
            watchTime: currentWatchTime,
            timestamp: Date.now(),
            event: 'heartbeat'
          }
        });
      }
    }, 1000);

    // Record view start
    recordMetrics.mutate({
      streamId,
      metrics: {
        timestamp: Date.now(),
        event: 'view_start'
      }
    });

    return () => {
      clearInterval(interval);
      
      // Record view end
      recordMetrics.mutate({
        streamId,
        metrics: {
          watchTime: Date.now() - startTime,
          timestamp: Date.now(),
          event: 'view_end'
        }
      });
    };
  }, [streamId, startTime, recordMetrics]);

  return { watchTime };
};

// Hook for DRM license management
export const useDRMLicense = (streamId) => {
  const { user } = useAuth();
  
  return useQuery({
    queryKey: ['drm', 'license', streamId],
    queryFn: () => streamingClient.requestDRMLicense(streamId, {
      userId: user?.id,
      deviceId: localStorage.getItem('deviceId') || 'unknown'
    }),
    enabled: !!streamId && !!user,
    staleTime: 1000 * 60 * 60, // 1 hour
    retry: 3,
  });
};