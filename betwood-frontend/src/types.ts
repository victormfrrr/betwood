export interface Bookmaker {
  id: string;
  name: string;
  logo?: string;
}

export interface Outcome {
  name: string;
  odd: number;
  bookmaker: Bookmaker;
}

export interface ArbitrageOpportunity {
  id: string;
  sport: string;
  event: string;
  startTime: string;
  outcomes: Outcome[];
  arbitragePercent: number;
  roi: number;
  profit: number;
  totalStake: number;
  stakes: StakeDistribution[];
}

export interface StakeDistribution {
  outcome: string;
  bookmaker: string;
  stake: number;
  odd: number;
  potentialReturn: number;
}

export interface CalculateRequest {
  total_invest: number;
  odds: Array<{
    outcome: string;
    odd: number;
    bookmaker: string;
    locked?: boolean;
    locked_value?: number;
  }>;
}

export interface CalculateResponse {
  success: boolean;
  data?: {
    total_stake: number;
    guaranteed_profit: number;
    roi: number;
    stakes: Array<{
      outcome: string;
      bookmaker: string;
      stake: number;
      odd: number;
      potential_return: number;
    }>;
  };
  error?: string;
}
