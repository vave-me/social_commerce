import axiosInstance from '@/api/axiosInstance';

const TICKETS_API_BASE = process.env.NEXT_PUBLIC_TICKETS_API_URL || 'http://localhost:8090';

class TicketsAPI {
  constructor() {
    this.client = axiosInstance;
    this.baseURL = TICKETS_API_BASE;
  }

  // Match Management
  async createMatch(data) {
    const response = await this.client.post(`${this.baseURL}/api/matches`, data);
    return response.data;
  }

  async getMatch(matchId) {
    const response = await this.client.get(`${this.baseURL}/api/matches/${matchId}`);
    return response.data;
  }

  async updateMatch(matchId, data) {
    const response = await this.client.put(`${this.baseURL}/api/matches/${matchId}`, data);
    return response.data;
  }

  async openMatchSales(matchId, data) {
    const response = await this.client.post(`${this.baseURL}/api/matches/${matchId}/open-sales`, data);
    return response.data;
  }

  async closeMatchSales(matchId) {
    const response = await this.client.post(`${this.baseURL}/api/matches/${matchId}/close-sales`);
    return response.data;
  }

  async cancelMatch(matchId, data) {
    const response = await this.client.post(`${this.baseURL}/api/matches/${matchId}/cancel`, data);
    return response.data;
  }

  async postponeMatch(matchId, data) {
    const response = await this.client.post(`${this.baseURL}/api/matches/${matchId}/postpone`, data);
    return response.data;
  }

  // Sector Management
  async updateSectorPricing(matchId, sectorId, data) {
    const response = await this.client.put(
      `${this.baseURL}/api/matches/${matchId}/sectors/${sectorId}/pricing`,
      data
    );
    return response.data;
  }

  async getSectorAvailability(matchId, sectorId) {
    const response = await this.client.get(
      `${this.baseURL}/api/matches/${matchId}/sectors/${sectorId}/availability`
    );
    return response.data;
  }

  // Ticket Operations
  async purchaseTickets(data) {
    const response = await this.client.post(`${this.baseURL}/api/tickets/purchase`, data);
    return response.data;
  }

  async reserveTickets(data) {
    const response = await this.client.post(`${this.baseURL}/api/tickets/reserve`, data);
    return response.data;
  }

  async getTicket(ticketId, includeQrCode = false) {
    const response = await this.client.get(`${this.baseURL}/api/tickets/${ticketId}`, {
      params: { include_qr_code: includeQrCode }
    });
    return response.data;
  }

  async transferTicket(ticketId, data) {
    const response = await this.client.post(`${this.baseURL}/api/tickets/${ticketId}/transfer`, data);
    return response.data;
  }

  async validateTicket(data) {
    const response = await this.client.post(`${this.baseURL}/api/tickets/validate`, data);
    return response.data;
  }

  async cancelTicket(ticketId, data) {
    const response = await this.client.post(`${this.baseURL}/api/tickets/${ticketId}/cancel`, data);
    return response.data;
  }

  async refundTicket(ticketId, data) {
    const response = await this.client.post(`${this.baseURL}/api/tickets/${ticketId}/refund`, data);
    return response.data;
  }

  // User Tickets
  async getUserTickets(userId, params = {}) {
    const response = await this.client.get(`${this.baseURL}/api/users/${userId}/tickets`, {
      params
    });
    return response.data;
  }

  async getUserUpcomingMatches(userId) {
    const response = await this.client.get(`${this.baseURL}/api/users/${userId}/matches/upcoming`);
    return response.data;
  }

  // Match Discovery
  async getUpcomingMatches(params = {}) {
    const response = await this.client.get(`${this.baseURL}/api/matches/upcoming`, {
      params
    });
    return response.data;
  }

  async searchMatches(params = {}) {
    const response = await this.client.get(`${this.baseURL}/api/matches/search`, {
      params
    });
    return response.data;
  }

  // Season Tickets
  async createSeasonTicket(data) {
    const response = await this.client.post(`${this.baseURL}/api/season-tickets`, data);
    return response.data;
  }

  async renewSeasonTicket(seasonTicketId, data) {
    const response = await this.client.post(
      `${this.baseURL}/api/season-tickets/${seasonTicketId}/renew`,
      data
    );
    return response.data;
  }

  // Stadium Management
  async createStadium(data) {
    const response = await this.client.post(`${this.baseURL}/api/stadiums`, data);
    return response.data;
  }

  async getStadium(stadiumId) {
    const response = await this.client.get(`${this.baseURL}/api/stadiums/${stadiumId}`);
    return response.data;
  }
}

export const ticketsApi = new TicketsAPI();

// Enums for TypeScript/reference
export const MatchStatus = {
  UNSPECIFIED: 0,
  SCHEDULED: 1,
  ON_SALE: 2,
  SOLD_OUT: 3,
  IN_PROGRESS: 4,
  COMPLETED: 5,
  CANCELLED: 6,
  POSTPONED: 7
};

export const TicketStatus = {
  UNSPECIFIED: 0,
  AVAILABLE: 1,
  RESERVED: 2,
  SOLD: 3,
  TRANSFERRED: 4,
  USED: 5,
  CANCELLED: 6,
  REFUNDED: 7
};

export const SectorType = {
  UNSPECIFIED: 0,
  VIP: 1,
  PREMIUM: 2,
  STANDARD: 3,
  FAMILY: 4,
  AWAY: 5,
  HOME: 6,
  NEUTRAL: 7
};

export const CompetitionType = {
  UNSPECIFIED: 0,
  LEAGUE: 1,
  CUP: 2,
  FRIENDLY: 3,
  CHAMPIONS_LEAGUE: 4,
  EUROPA_LEAGUE: 5,
  INTERNATIONAL: 6
};