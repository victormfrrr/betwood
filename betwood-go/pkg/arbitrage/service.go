package arbitrage

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/betwood/betwood-go/internal/models"
)

// Service gerencia a lógica de arbitragem
type Service struct {
	bookmakers map[string]models.Bookmaker
}

// NewService cria uma nova instância do serviço
func NewService() *Service {
	s := &Service{
		bookmakers: make(map[string]models.Bookmaker),
	}
	s.initBookmakers()
	return s
}

// initBookmakers inicializa as casas de apostas conhecidas
func (s *Service) initBookmakers() {
	bookmakers := []models.Bookmaker{
		{ID: "betano", Name: "Betano", MaxStake: 5000, IsActive: true},
		{ID: "kto", Name: "KTO", MaxStake: 3000, IsActive: true},
		{ID: "bet365", Name: "Bet365", MaxStake: 10000, IsActive: true},
		{ID: "pinnacle", Name: "Pinnacle", MaxStake: 15000, IsActive: true},
		{ID: "betfair", Name: "Betfair", MaxStake: 20000, IsActive: true},
		{ID: "1xbet", Name: "1xBet", MaxStake: 8000, IsActive: true},
		{ID: "sportingbet", Name: "Sportingbet", MaxStake: 4000, IsActive: true},
		{ID: "bwin", Name: "Bwin", MaxStake: 6000, IsActive: true},
		{ID: "betway", Name: "Betway", MaxStake: 5000, IsActive: true},
	}

	for _, bm := range bookmakers {
		s.bookmakers[bm.ID] = bm
	}
}

// FindArbitrages detecta oportunidades de arbitragem em uma lista de eventos
func (s *Service) FindArbitrages(events []models.Event) []models.ArbitrageOpportunity {
	var opportunities []models.ArbitrageOpportunity

	for _, event := range events {
		if opp, found := s.detectArbitrage(event); found {
			opportunities = append(opportunities, opp)
		}
	}

	// Ordena por lucro percentual (maior primeiro)
	sort.Slice(opportunities, func(i, j int) bool {
		return opportunities[i].ProfitPercent > opportunities[j].ProfitPercent
	})

	return opportunities
}

// detectArbitrage verifica se um evento tem oportunidade de arbitragem
func (s *Service) detectArbitrage(event models.Event) (models.ArbitrageOpportunity, bool) {
	// Agrupa odds por outcome
	outcomeOdds := make(map[string][]models.Odd)
	for _, odd := range event.Odds {
		outcomeOdds[odd.Outcome] = append(outcomeOdds[odd.Outcome], odd)
	}

	// Encontra a melhor odd para cada outcome
	bestOdds := make(map[string]models.Odd)
	for outcome, odds := range outcomeOdds {
		best := odds[0]
		for _, odd := range odds {
			if odd.Value > best.Value {
				best = odd
			}
		}
		bestOdds[outcome] = best
	}

	// Calcula o arb percentage
	arbPercent := 0.0
	for _, odd := range bestOdds {
		arbPercent += 1.0 / odd.Value
	}

	// Se arbPercent < 1, temos arbitragem
	if arbPercent >= 1.0 {
		return models.ArbitrageOpportunity{}, false
	}

	profitPercent := (1.0/arbPercent - 1.0) * 100

	// Cria recomendações de aposta (com investimento base de 100)
	baseInvest := 100.0
	bets := s.calculateOptimalBets(bestOdds, baseInvest, nil, false)

	now := time.Now()
	opp := models.ArbitrageOpportunity{
		ID:               fmt.Sprintf("arb_%d", now.UnixNano()),
		Event:            event,
		ProfitPercent:    math.Round(profitPercent*100) / 100,
		TotalInvest:      baseInvest,
		GuaranteedProfit: math.Round((baseInvest*profitPercent/100)*100) / 100,
		Bets:             bets,
		CreatedAt:        now.Format(time.RFC3339),
		ExpiresAt:        now.Add(5 * time.Minute).Format(time.RFC3339),
	}

	return opp, true
}

// CalculateStakes calcula as stakes ótimas para uma oportunidade
func (s *Service) CalculateStakes(req models.CalculateRequest) models.CalculateResponse {
	// Validação básica
	if req.TotalInvest <= 0 {
		return models.CalculateResponse{
			Success: false,
			Error:   "Valor de investimento deve ser maior que zero",
		}
	}

	if len(req.Odds) == 0 {
		return models.CalculateResponse{
			Success: false,
			Error:   "Nenhuma odd fornecida",
		}
	}

	// Agrupa a melhor odd por outcome
	bestOdds := make(map[string]models.Odd)
	for _, odd := range req.Odds {
		if existing, ok := bestOdds[odd.Outcome]; !ok || odd.Value > existing.Value {
			bestOdds[odd.Outcome] = odd
		}
	}

	// Verifica se há arbitragem
	arbPercent := 0.0
	for _, odd := range bestOdds {
		arbPercent += 1.0 / odd.Value
	}

	if arbPercent >= 1.0 {
		return models.CalculateResponse{
			Success: false,
			Error:   fmt.Sprintf("Sem oportunidade de arbitragem (arb: %.2f%%)", (arbPercent-1)*100),
		}
	}

	// Calcula stakes ótimas
	bets := s.calculateOptimalBets(bestOdds, req.TotalInvest, req.LockStakes, req.RoundStakes)

	// Recalcula lucro real com as stakes arredondadas
	totalStaked := 0.0
	minReturn := math.MaxFloat64
	for _, bet := range bets {
		totalStaked += bet.Stake
		if bet.Return < minReturn {
			minReturn = bet.Return
		}
	}

	guaranteedProfit := minReturn - totalStaked
	profitPercent := (guaranteedProfit / totalStaked) * 100

	return models.CalculateResponse{
		Success:          true,
		ProfitPercent:    math.Round(profitPercent*100) / 100,
		TotalInvest:      math.Round(totalStaked*100) / 100,
		GuaranteedProfit: math.Round(guaranteedProfit*100) / 100,
		Bets:             bets,
		Message:          fmt.Sprintf("Lucro garantido de R$ %.2f (%.2f%%)", guaranteedProfit, profitPercent),
	}
}

// calculateOptimalBets calcula as stakes ideais para cada outcome
func (s *Service) calculateOptimalBets(bestOdds map[string]models.Odd, totalInvest float64, lockStakes map[string]float64, roundStakes bool) []models.BetRecommendation {
	if lockStakes == nil {
		lockStakes = make(map[string]float64)
	}

	// Calcula arb percentage
	arbPercent := 0.0
	for _, odd := range bestOdds {
		arbPercent += 1.0 / odd.Value
	}

	inverseArb := 1.0 / arbPercent
	var bets []models.BetRecommendation

	remainingInvest := totalInvest
	lockedOutcomes := make(map[string]bool)

	// Primeiro processa odds travadas
	for outcome, odd := range bestOdds {
		if lockedStake, ok := lockStakes[odd.BookmakerID]; ok && lockedStake > 0 {
			bm := s.bookmakers[odd.BookmakerID]
			returnVal := lockedStake * odd.Value

			bet := models.BetRecommendation{
				BookmakerID:   odd.BookmakerID,
				BookmakerName: bm.Name,
				Outcome:       outcome,
				OddValue:      odd.Value,
				Stake:         lockedStake,
				Return:        returnVal,
			}
			bets = append(bets, bet)
			remainingInvest -= lockedStake
			lockedOutcomes[outcome] = true
		}
	}

	// Distribui o restante proporcionalmente
	for outcome, odd := range bestOdds {
		if lockedOutcomes[outcome] {
			continue
		}

		// Stake proporcional baseada na fórmula de arbitragem
		stake := (totalInvest * inverseArb) / odd.Value

		bm := s.bookmakers[odd.BookmakerID]
		betName := ""
		if bm.Name != "" {
			betName = bm.Name
		} else {
			betName = odd.BookmakerID
		}

		// Arredonda se solicitado
		if roundStakes {
			stake = math.Round(stake*10) / 10 // Arredonda para 1 casa decimal
		}

		bet := models.BetRecommendation{
			BookmakerID:   odd.BookmakerID,
			BookmakerName: betName,
			Outcome:       outcome,
			OddValue:      odd.Value,
			Stake:         math.Round(stake*100) / 100,
			Return:        stake * odd.Value,
		}
		bets = append(bets, bet)
	}

	return bets
}

// GetBookmakers retorna todas as casas de apostas cadastradas
func (s *Service) GetBookmakers() []models.Bookmaker {
	var result []models.Bookmaker
	for _, bm := range s.bookmakers {
		if bm.IsActive {
			result = append(result, bm)
		}
	}
	return result
}
