import axiosInstance from '@/api/axiosInstance';

const STREAMS_API_BASE = process.env.NEXT_PUBLIC_STREAMS_API_URL || 'http://localhost:8080';

class StreamsAPI {
  constructor() {
    this.client = axiosInstance;
    this.baseURL = STREAMS_API_BASE;
  }

  // Stream Management
  async createStream(data) {
    const response = await this.client.post(`${this.baseURL}/api/streams/video/create`, data);
    return response.data;
  }

  async getStream(streamId, userId = null) {
    const response = await this.client.get(`${this.baseURL}/api/streams/video/${streamId}`, {
      params: userId ? { user_id: userId } : {}
    });
    return response.data;
  }

  async updateStream(streamId, data) {
    const response = await this.client.put(`${this.baseURL}/api/streams/video/${streamId}/update`, data);
    return response.data;
  }

  async publishStream(streamId) {
    const response = await this.client.post(`${this.baseURL}/api/streams/video/${streamId}/publish`);
    return response.data;
  }

  async archiveStream(streamId) {
    const response = await this.client.post(`${this.baseURL}/api/streams/video/${streamId}/archive`);
    return response.data;
  }

  // Stream Pricing and Access
  async setStreamPricing(streamId, data) {
    const response = await this.client.post(`${this.baseURL}/api/streams/video/${streamId}/pricing/set`, data);
    return response.data;
  }

  async grantUserAccess(streamId, data) {
    const response = await this.client.post(`${this.baseURL}/api/streams/video/${streamId}/access/grant`, data);
    return response.data;
  }

  async revokeUserAccess(streamId, userId) {
    const response = await this.client.delete(`${this.baseURL}/api/streams/video/${streamId}/access/revoke/${userId}`);
    return response.data;
  }

  // User Interaction
  async updateWatchProgress(streamId, data) {
    const response = await this.client.post(`${this.baseURL}/api/streams/video/${streamId}/watch/progress`, data);
    return response.data;
  }

  async rateStream(streamId, data) {
    const response = await this.client.post(`${this.baseURL}/api/streams/video/${streamId}/rate/submit`, data);
    return response.data;
  }

  // Stream Discovery
  async getCatalog(params = {}) {
    const response = await this.client.get(`${this.baseURL}/api/streams/catalog/list`, {
      params
    });
    return response.data;
  }

  async searchStreams(params = {}) {
    const response = await this.client.get(`${this.baseURL}/api/streams/search/query`, {
      params
    });
    return response.data;
  }

  async getUserStreams(userId) {
    const response = await this.client.get(`${this.baseURL}/api/streams/user/${userId}/videos/list`);
    return response.data;
  }

  async getContinueWatching(userId) {
    const response = await this.client.get(`${this.baseURL}/api/streams/user/${userId}/continue-watching/list`);
    return response.data;
  }

  // Series Management
  async createSeries(data) {
    const response = await this.client.post(`${this.baseURL}/api/streams/series/create`, data);
    return response.data;
  }

  async getSeries(seriesId) {
    const response = await this.client.get(`${this.baseURL}/api/streams/series/${seriesId}/details`);
    return response.data;
  }

  async addSeason(seriesId, data) {
    const response = await this.client.post(`${this.baseURL}/api/streams/series/${seriesId}/seasons/add`, data);
    return response.data;
  }

  async addEpisode(seriesId, seasonNumber, data) {
    const response = await this.client.post(
      `${this.baseURL}/api/streams/series/${seriesId}/seasons/${seasonNumber}/episodes/add`,
      data
    );
    return response.data;
  }
}

export const streamsApi = new StreamsAPI();

// Enums for TypeScript/reference
export const StreamType = {
  UNSPECIFIED: 0,
  MOVIE: 1,
  SERIES: 2,
  DOCUMENTARY: 3,
  LIVE: 4,
  EDUCATIONAL: 5,
  MUSIC: 6,
  SPORTS: 7
};

export const StreamStatus = {
  UNSPECIFIED: 0,
  DRAFT: 1,
  PROCESSING: 2,
  PUBLISHED: 3,
  ARCHIVED: 4,
  DELETED: 5
};

export const StreamQuality = {
  UNSPECIFIED: 0,
  SD: 1,      // 480p
  HD: 2,      // 720p
  FULL_HD: 3, // 1080p
  FOUR_K: 4   // 2160p
};

export const AccessType = {
  UNSPECIFIED: 0,
  FREE: 1,
  SUBSCRIPTION: 2,
  RENTAL: 3,
  PURCHASE: 4,
  PPV: 5 // Pay per view
};

export const ContentRating = {
  UNSPECIFIED: 0,
  G: 1,       // General audiences
  PG: 2,      // Parental guidance
  PG13: 3,    // Parents strongly cautioned
  R: 4,       // Restricted
  NC17: 5,    // Adults only
  UNRATED: 6  // Not rated
};