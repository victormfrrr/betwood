package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/betwood/betwood-go/internal/models"
	"github.com/betwood/betwood-go/pkg/arbitrage"
)

// ArbitrageHandler gerencia as requisições HTTP relacionadas a arbitragem
type ArbitrageHandler struct {
	service *arbitrage.Service
}

// NewArbitrageHandler cria um novo handler de arbitragem
func NewArbitrageHandler(service *arbitrage.Service) *ArbitrageHandler {
	return &ArbitrageHandler{
		service: service,
	}
}

// GetArbitrages retorna todas as oportunidades de arbitragem detectadas
// @Summary Lista oportunidades de arbitragem
// @Description Retorna todas as oportunidades de arbitragem disponíveis
// @Tags arbitragem
// @Produce json
// @Success 200 {array} models.ArbitrageOpportunity
// @Router /api/v1/arbitrages [get]
func (h *ArbitrageHandler) GetArbitrages(w http.ResponseWriter, r *http.Request) {
	// Em produção, isso viria de um scraper ou API externa
	// Aqui usamos dados mockados para demonstração
	events := h.getMockEvents()

	opportunities := h.service.FindArbitrages(events)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if len(opportunities) == 0 {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]models.ArbitrageOpportunity{})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(opportunities)
}

// CalculateStakes calcula as stakes ideais para uma oportunidade
// @Summary Calcula stakes de arbitragem
// @Description Calcula a distribuição ideal de apostas para maximizar lucro garantido
// @Tags arbitragem
// @Accept json
// @Produce json
// @Param request body models.CalculateRequest true "Dados para cálculo"
// @Success 200 {object} models.CalculateResponse
// @Router /api/v1/arbitrages/calculate [post]
func (h *ArbitrageHandler) CalculateStakes(w http.ResponseWriter, r *http.Request) {
	var req models.CalculateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.CalculateResponse{
			Success: false,
			Error:   "Erro ao decodificar requisição: " + err.Error(),
		})
		return
	}

	result := h.service.CalculateStakes(req)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if !result.Success {
		w.WriteHeader(http.StatusBadRequest)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	json.NewEncoder(w).Encode(result)
}

// getMockEvents retorna eventos mockados para demonstração
func (h *ArbitrageHandler) getMockEvents() []models.Event {
	return []models.Event{
		{
			ID:        "evt_001",
			Sport:     "Futebol",
			League:    "Premier League",
			HomeTeam:  "Manchester City",
			AwayTeam:  "Liverpool",
			StartTime: "2025-01-15T15:00:00Z",
			Odds: []models.Odd{
				{BookmakerID: "betano", Outcome: "home", Value: 2.10},
				{BookmakerID: "betano", Outcome: "draw", Value: 3.40},
				{BookmakerID: "betano", Outcome: "away", Value: 3.80},
				{BookmakerID: "pinnacle", Outcome: "home", Value: 2.05},
				{BookmakerID: "pinnacle", Outcome: "draw", Value: 3.60},
				{BookmakerID: "pinnacle", Outcome: "away", Value: 4.20},
				{BookmakerID: "bet365", Outcome: "home", Value: 1.95},
				{BookmakerID: "bet365", Outcome: "draw", Value: 3.50},
				{BookmakerID: "bet365", Outcome: "away", Value: 4.00},
				{BookmakerID: "betfair", Outcome: "home", Value: 2.08},
				{BookmakerID: "betfair", Outcome: "draw", Value: 3.55},
				{BookmakerID: "betfair", Outcome: "away", Value: 4.10},
			},
		},
		{
			ID:        "evt_002",
			Sport:     "Futebol",
			League:    "La Liga",
			HomeTeam:  "Real Madrid",
			AwayTeam:  "Barcelona",
			StartTime: "2025-01-15T20:00:00Z",
			Odds: []models.Odd{
				{BookmakerID: "kto", Outcome: "home", Value: 2.80},
				{BookmakerID: "kto", Outcome: "draw", Value: 3.20},
				{BookmakerID: "kto", Outcome: "away", Value: 2.60},
				{BookmakerID: "1xbet", Outcome: "home", Value: 2.90},
				{BookmakerID: "1xbet", Outcome: "draw", Value: 3.30},
				{BookmakerID: "1xbet", Outcome: "away", Value: 2.55},
				{BookmakerID: "bwin", Outcome: "home", Value: 2.75},
				{BookmakerID: "bwin", Outcome: "draw", Value: 3.25},
				{BookmakerID: "bwin", Outcome: "away", Value: 2.65},
			},
		},
		{
			ID:        "evt_003",
			Sport:     "Basquete",
			League:    "NBA",
			HomeTeam:  "Lakers",
			AwayTeam:  "Warriors",
			StartTime: "2025-01-16T01:00:00Z",
			Odds: []models.Odd{
				{BookmakerID: "betway", Outcome: "home", Value: 1.85},
				{BookmakerID: "betway", Outcome: "away", Value: 2.05},
				{BookmakerID: "sportingbet", Outcome: "home", Value: 1.90},
				{BookmakerID: "sportingbet", Outcome: "away", Value: 1.95},
				{BookmakerID: "pinnacle", Outcome: "home", Value: 1.88},
				{BookmakerID: "pinnacle", Outcome: "away", Value: 2.00},
			},
		},
	}
}
