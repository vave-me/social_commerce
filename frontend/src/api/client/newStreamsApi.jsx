import axiosInstance from '@/api/axiosInstance';

const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
const HLS_BASE = process.env.NEXT_PUBLIC_HLS_BASE_URL || 'http://localhost:8040';

class NewStreamsAPI {
  constructor() {
    this.client = axiosInstance;
    this.apiBase = API_BASE;
    this.hlsBase = HLS_BASE;
  }

  // ===== LIVE STREAMING =====
  
  async createLiveStream(data) {
    try {
      const response = await this.client.post(`${this.apiBase}/api/streams/live/create`, {
        title: data.title || 'Live Stream',
        description: data.description || '',
        scheduled_start: data.scheduled_start || new Date().toISOString(),
        metadata: {
          home_team: data.home_team,
          away_team: data.away_team,
          competition: data.competition || 'General',
          category: data.category || 'live'
        }
      });
      return response.data;
    } catch (error) {
      console.error('Failed to create live stream:', error);
      throw error;
    }
  }

  async startLiveStream(streamId, streamKey) {
    try {
      const response = await this.client.post(`${this.apiBase}/api/streams/live/${streamId}/start`, {
        stream_key: streamKey
      });
      return response.data;
    } catch (error) {
      console.error('Failed to start live stream:', error);
      throw error;
    }
  }

  async stopLiveStream(streamId) {
    try {
      const response = await this.client.post(`${this.apiBase}/api/streams/live/${streamId}/stop`);
      return response.data;
    } catch (error) {
      console.error('Failed to stop live stream:', error);
      throw error;
    }
  }

  async getStreamKey(streamId) {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/live/${streamId}/key`);
      return response.data;
    } catch (error) {
      console.error('Failed to get stream key:', error);
      throw error;
    }
  }

  // ===== CATALOG & DISCOVERY =====
  
  async getCatalog(params = {}) {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/catalog`, {
        params: {
          page: params.page || 1,
          page_size: params.page_size || 12,
          sort_by: params.sort_by || 'created_at',
          order: params.order || 'desc',
          ...params.filters
        }
      });
      return response.data;
    } catch (error) {
      console.error('Failed to get catalog:', error);
      throw error;
    }
  }

  async searchStreams(query, filters = {}) {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/search`, {
        params: {
          q: query,
          ...filters
        }
      });
      return response.data;
    } catch (error) {
      console.error('Failed to search streams:', error);
      throw error;
    }
  }

  async getStream(streamId) {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/${streamId}`);
      return response.data;
    } catch (error) {
      console.error('Failed to get stream:', error);
      throw error;
    }
  }

  async getActiveLiveStreams() {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/live/active`);
      return response.data;
    } catch (error) {
      console.error('Failed to get active live streams:', error);
      // Return empty array instead of throwing
      return { streams: [], total: 0 };
    }
  }

  // ===== HLS STREAMING =====
  
  getHLSManifestURL(streamId, quality = '720p') {
    // Direct HLS URLs for the streaming server
    // Using the actual HLS endpoints from the streaming server
    return `${this.hlsBase}/hls/${streamId}/${quality}.m3u8`;
  }

  getMasterPlaylistURL(streamId) {
    // Master playlist for adaptive bitrate streaming
    return `${this.hlsBase}/hls/${streamId}/master.m3u8`;
  }

  getSegmentURL(streamId, segmentName) {
    // HLS segments are served from the same path
    return `${this.hlsBase}/hls/${streamId}/${segmentName}`;
  }

  // Get all quality variants for a stream
  getQualityVariants(streamId) {
    return {
      '1080p': `${this.hlsBase}/hls/${streamId}/1080p.m3u8`,
      '720p': `${this.hlsBase}/hls/${streamId}/720p.m3u8`,
      '480p': `${this.hlsBase}/hls/${streamId}/480p.m3u8`,
      '360p': `${this.hlsBase}/hls/${streamId}/360p.m3u8`
    };
  }

  // ===== STREAM MANAGEMENT =====
  
  async createStream(data) {
    try {
      const response = await this.client.post(`${this.apiBase}/api/streams`, {
        title: data.title,
        description: data.description,
        type: data.type || 'video',
        metadata: data.metadata || {},
        tags: data.tags || []
      });
      return response.data;
    } catch (error) {
      console.error('Failed to create stream:', error);
      throw error;
    }
  }

  async updateStream(streamId, data) {
    try {
      const response = await this.client.put(`${this.apiBase}/api/streams/${streamId}`, data);
      return response.data;
    } catch (error) {
      console.error('Failed to update stream:', error);
      throw error;
    }
  }

  async deleteStream(streamId) {
    try {
      const response = await this.client.delete(`${this.apiBase}/api/streams/${streamId}`);
      return response.data;
    } catch (error) {
      console.error('Failed to delete stream:', error);
      throw error;
    }
  }

  // ===== ANALYTICS =====
  
  async getStreamAnalytics(streamId) {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/${streamId}/analytics`);
      return response.data;
    } catch (error) {
      console.error('Failed to get stream analytics:', error);
      return { views: 0, unique_viewers: 0, avg_watch_time: 0 };
    }
  }

  async recordView(streamId, data = {}) {
    try {
      const response = await this.client.post(`${this.apiBase}/api/streams/${streamId}/view`, {
        timestamp: new Date().toISOString(),
        ...data
      });
      return response.data;
    } catch (error) {
      console.error('Failed to record view:', error);
      // Don't throw - analytics shouldn't break playback
    }
  }

  // ===== USER STREAMS =====
  
  async getUserStreams(userId) {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/user/${userId}`);
      return response.data;
    } catch (error) {
      console.error('Failed to get user streams:', error);
      return { streams: [], total: 0 };
    }
  }

  async getMyStreams() {
    try {
      const response = await this.client.get(`${this.apiBase}/api/streams/my`);
      return response.data;
    } catch (error) {
      console.error('Failed to get my streams:', error);
      return { streams: [], total: 0 };
    }
  }

  // ===== RTMP INGEST =====
  
  getRTMPIngestURL() {
    // RTMP ingest endpoint
    const rtmpHost = this.apiBase.replace('http://', '').replace('https://', '').split(':')[0];
    return `rtmp://${rtmpHost}:1935/live`;
  }

  getStreamKeyInstructions(streamKey) {
    return {
      server: this.getRTMPIngestURL(),
      streamKey: streamKey,
      obs: {
        server: this.getRTMPIngestURL(),
        streamKey: streamKey
      },
      ffmpeg: `ffmpeg -re -i input.mp4 -c copy -f flv ${this.getRTMPIngestURL()}/${streamKey}`
    };
  }

  // ===== WEBSOCKET =====
  
  connectToStreamUpdates(streamId, onMessage) {
    try {
      const wsUrl = this.apiBase.replace('http', 'ws') + `/ws/stream/${streamId}`;
      const ws = new WebSocket(wsUrl);
      
      ws.onopen = () => {
        console.log('Connected to stream updates');
      };
      
      ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          onMessage(data);
        } catch (e) {
          console.warn('Failed to parse WebSocket message:', e);
        }
      };
      
      ws.onerror = (error) => {
        console.warn('WebSocket error:', error);
      };
      
      ws.onclose = () => {
        console.log('Disconnected from stream updates');
      };
      
      return ws;
    } catch (error) {
      console.warn('Failed to connect to WebSocket:', error);
      return null;
    }
  }
}

export const newStreamsApi = new NewStreamsAPI();

// Export stream types and enums
export const StreamType = {
  VIDEO: 'video',
  LIVE: 'live',
  AUDIO: 'audio'
};

export const StreamStatus = {
  DRAFT: 'draft',
  LIVE: 'live',
  ENDED: 'ended',
  ARCHIVED: 'archived'
};

export const StreamQuality = {
  '360p': { width: 640, height: 360, bitrate: 800 },
  '480p': { width: 854, height: 480, bitrate: 1400 },
  '720p': { width: 1280, height: 720, bitrate: 2800 },
  '1080p': { width: 1920, height: 1080, bitrate: 5000 }
};