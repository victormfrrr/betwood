package models

// Bookmaker representa uma casa de apostas
type Bookmaker struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	LogoURL  string  `json:"logo_url"`
	MaxStake float64 `json:"max_stake"`
	IsActive bool    `json:"is_active"`
}

// Odd representa uma odd para um resultado específico
type Odd struct {
	BookmakerID string  `json:"bookmaker_id"`
	Outcome     string  `json:"outcome"` // ex: "home", "draw", "away"
	Value       float64 `json:"value"`
}

// Event representa um evento esportivo
type Event struct {
	ID        string `json:"id"`
	Sport     string `json:"sport"`
	League    string `json:"league"`
	HomeTeam  string `json:"home_team"`
	AwayTeam  string `json:"away_team"`
	StartTime string `json:"start_time"`
	Odds      []Odd  `json:"odds"`
}

// ArbitrageOpportunity representa uma oportunidade de arbitragem
type ArbitrageOpportunity struct {
	ID               string              `json:"id"`
	Event            Event               `json:"event"`
	ProfitPercent    float64             `json:"profit_percent"`
	TotalInvest      float64             `json:"total_invest"`
	GuaranteedProfit float64             `json:"guaranteed_profit"`
	Bets             []BetRecommendation `json:"bets"`
	CreatedAt        string              `json:"created_at"`
	ExpiresAt        string              `json:"expires_at"`
}

// BetRecommendation representa uma recomendação de aposta
type BetRecommendation struct {
	BookmakerID   string  `json:"bookmaker_id"`
	BookmakerName string  `json:"bookmaker_name"`
	Outcome       string  `json:"outcome"`
	OddValue      float64 `json:"odd_value"`
	Stake         float64 `json:"stake"`
	Return        float64 `json:"return"`
}

// CalculateRequest representa a requisição para cálculo de stakes
type CalculateRequest struct {
	TotalInvest float64            `json:"total_invest"`
	Odds        []Odd              `json:"odds"`
	LockStakes  map[string]float64 `json:"lock_stakes,omitempty"` // bookmaker_id -> stake travada
	RoundStakes bool               `json:"round_stakes,omitempty"`
}

// CalculateResponse representa a resposta do cálculo
type CalculateResponse struct {
	Success          bool                `json:"success"`
	ProfitPercent    float64             `json:"profit_percent"`
	TotalInvest      float64             `json:"total_invest"`
	GuaranteedProfit float64             `json:"guaranteed_profit"`
	Bets             []BetRecommendation `json:"bets"`
	Message          string              `json:"message,omitempty"`
	Error            string              `json:"error,omitempty"`
}
