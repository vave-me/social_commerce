import axiosInstance from '@/api/axiosInstance';

const HLS_BASE = process.env.NEXT_PUBLIC_HLS_BASE_URL || 'http://localhost:8080';
const STREAMS_API = process.env.NEXT_PUBLIC_STREAMS_API_URL || 'http://localhost:8080/api/streams';

class StreamingClient {
  constructor() {
    this.client = axiosInstance;
    this.hlsBase = HLS_BASE;
    this.apiBase = STREAMS_API;
  }

  // Live Streaming Management
  async createLiveStream(data) {
    const response = await this.client.post(`${this.apiBase}/live/create`, data);
    return response.data;
  }

  async startLiveStream(streamId, data = {}) {
    const response = await this.client.post(`${this.apiBase}/live/${streamId}/start`, data);
    return response.data;
  }

  async stopLiveStream(streamId) {
    const response = await this.client.post(`${this.apiBase}/live/${streamId}/stop`);
    return response.data;
  }

  async getStreamingURL(streamId) {
    // Return direct HLS URLs since manifest endpoint doesn't exist yet
    return {
      masterPlaylistUrl: `${this.hlsBase}/api/streams/hls/${streamId}/720p/playlist.m3u8`,
      liveUrl: `${this.hlsBase}/api/streams/hls/${streamId}/720p/playlist.m3u8`,
      cdnUrl: null
    };
  }

  async getStreamStats(streamId) {
    const response = await this.client.get(`${this.apiBase}/video/${streamId}/stats`);
    return response.data;
  }

  // Stream Session Management
  async createStreamSession(streamId, data) {
    const response = await this.client.post(`${this.apiBase}/video/${streamId}/sessions/create`, data);
    return response.data;
  }

  async validateStreamKey(streamKey) {
    const response = await this.client.post(`${this.apiBase}/session/validate-key`, { stream_key: streamKey });
    return response.data;
  }

  async endStreamSession(sessionId) {
    const response = await this.client.post(`${this.apiBase}/session/${sessionId}/end`);
    return response.data;
  }

  // HLS Direct URLs
  getHLSMasterPlaylist(streamId) {
    // Note: master.m3u8 only works with active streams
    // For testing, use quality-specific playlists
    return `${this.hlsBase}/api/streams/hls/${streamId}/720p/playlist.m3u8`;
  }

  getHLSLivePlaylist(streamId) {
    return `${this.hlsBase}/api/streams/hls/${streamId}/720p/playlist.m3u8`;
  }

  getHLSSegment(streamId, quality, segment) {
    return `${this.hlsBase}/hls/${streamId}/${quality}/${segment}`;
  }

  // WebSocket for live updates
  connectToStreamUpdates(streamId, onUpdate) {
    try {
      const wsUrl = `${this.hlsBase.replace('http', 'ws')}/ws/stream/${streamId}`;
      const ws = new WebSocket(wsUrl);
      
      ws.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data);
          onUpdate(data);
        } catch (parseError) {
          console.warn('WebSocket message parse error:', parseError);
        }
      };

      ws.onerror = (error) => {
        console.warn('WebSocket connection error - this is expected if streaming server is not running');
        // Don't throw or propagate the error to prevent cascading failures
      };

      ws.onclose = () => {
        console.log('WebSocket connection closed');
      };

      return ws;
    } catch (error) {
      console.warn('Failed to create WebSocket connection:', error);
      // Return a mock WebSocket object to prevent null reference errors
      return {
        close: () => {},
        send: () => {},
        readyState: WebSocket.CLOSED
      };
    }
  }

  // Analytics
  async recordViewerMetrics(streamId, metrics) {
    const response = await this.client.post(`${this.apiBase}/video/${streamId}/metrics/record`, metrics);
    return response.data;
  }

  // DRM License Request
  async requestDRMLicense(streamId, data) {
    const response = await this.client.post(`${this.apiBase}/video/${streamId}/drm/license`, data);
    return response.data;
  }

  // Get active live streams
  async getActiveLiveStreams() {
    const response = await this.client.get(`${this.apiBase}/live/active/list`);
    return response.data;
  }

  // Get live stream details
  async getLiveStream(liveStreamId) {
    const response = await this.client.get(`${this.apiBase}/live/${liveStreamId}/details`);
    return response.data;
  }

  // Get stream manifest (for player initialization)
  async getStreamManifest(streamId) {
    const response = await this.client.get(`${this.apiBase}/video/${streamId}/hls/manifest`);
    return response.data;
  }

  // Get stream segments
  async getStreamSegments(streamId) {
    const response = await this.client.get(`${this.apiBase}/video/${streamId}/hls/segments`);
    return response.data;
  }

  // Recording Management
  async createRecording(data) {
    const response = await this.client.post(`${this.apiBase}/recordings/create`, data);
    return response.data;
  }

  async getRecording(recordingId) {
    const response = await this.client.get(`${this.apiBase}/recordings/${recordingId}/details`);
    return response.data;
  }

  async publishRecording(recordingId, data = {}) {
    const response = await this.client.post(`${this.apiBase}/recordings/${recordingId}/publish`, data);
    return response.data;
  }

  // Stream Configuration
  async getStreamConfiguration(streamId) {
    const response = await this.client.get(`${this.apiBase}/video/${streamId}/config`);
    return response.data;
  }

  async updateStreamConfiguration(streamId, config) {
    const response = await this.client.put(`${this.apiBase}/video/${streamId}/config`, config);
    return response.data;
  }

  // Stream Ingest URLs
  async getIngestServers() {
    const response = await this.client.get(`${this.apiBase}/ingest/servers`);
    return response.data;
  }

  async getIngestURL(streamKey) {
    const response = await this.client.get(`${this.apiBase}/ingest/url`, {
      params: { stream_key: streamKey }
    });
    return response.data;
  }
}

export const streamingClient = new StreamingClient();