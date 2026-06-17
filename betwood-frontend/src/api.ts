import { ArbitrageOpportunity, CalculateRequest, CalculateResponse } from './types';

const API_BASE_URL = '/api/v1';

export const api = {
  async getArbitrages(): Promise<ArbitrageOpportunity[]> {
    try {
      const response = await fetch(`${API_BASE_URL}/arbitrages`);
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      return await response.json();
    } catch (error) {
      console.error('Error fetching arbitrages:', error);
      // Return mock data for development when backend is not available
      return getMockArbitrages();
    }
  },

  async calculateStakes(request: CalculateRequest): Promise<CalculateResponse> {
    try {
      const response = await fetch(`${API_BASE_URL}/arbitrages/calculate`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(request),
      });
      
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      
      return await response.json();
    } catch (error) {
      console.error('Error calculating stakes:', error);
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Failed to calculate stakes'
      };
    }
  }
};

// Mock data for development
function getMockArbitrages(): ArbitrageOpportunity[] {
  return [
    {
      id: "arb-001",
      sport: "Futebol",
      event: "Real Madrid vs Barcelona",
      startTime: "2024-01-15T20:00:00Z",
      arbitragePercent: 2.5,
      roi: 2.5,
      profit: 12.50,
      totalStake: 500,
      outcomes: [
        {
          name: "Real Madrid",
          odd: 2.10,
          bookmaker: { id: "betano", name: "Betano" }
        },
        {
          name: "Empate",
          odd: 3.40,
          bookmaker: { id: "kto", name: "KTO" }
        },
        {
          name: "Barcelona",
          odd: 3.80,
          bookmaker: { id: "bet365", name: "Bet365" }
        }
      ],
      stakes: [
        { outcome: "Real Madrid", bookmaker: "Betano", stake: 238.10, odd: 2.10, potentialReturn: 500.01 },
        { outcome: "Empate", bookmaker: "KTO", stake: 147.06, odd: 3.40, potentialReturn: 500.00 },
        { outcome: "Barcelona", bookmaker: "Bet365", stake: 131.58, odd: 3.80, potentialReturn: 500.00 }
      ]
    },
    {
      id: "arb-002",
      sport: "Basquete",
      event: "Lakers vs Warriors",
      startTime: "2024-01-15T23:00:00Z",
      arbitragePercent: 1.8,
      roi: 1.8,
      profit: 9.00,
      totalStake: 500,
      outcomes: [
        {
          name: "Lakers",
          odd: 1.95,
          bookmaker: { id: "pinnacle", name: "Pinnacle" }
        },
        {
          name: "Warriors",
          odd: 2.05,
          bookmaker: { id: "betfair", name: "Betfair" }
        }
      ],
      stakes: [
        { outcome: "Lakers", bookmaker: "Pinnacle", stake: 253.16, odd: 1.95, potentialReturn: 493.66 },
        { outcome: "Warriors", bookmaker: "Betfair", stake: 246.84, odd: 2.05, potentialReturn: 506.02 }
      ]
    }
  ];
}
