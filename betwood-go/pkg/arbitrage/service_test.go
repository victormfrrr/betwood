package arbitrage

import (
	"testing"

	"github.com/betwood/betwood-go/internal/models"
)

func TestNewService(t *testing.T) {
	service := NewService()
	if service == nil {
		t.Fatal("Expected service to be created")
	}
	if len(service.bookmakers) == 0 {
		t.Error("Expected bookmakers to be initialized")
	}
}

func TestDetectArbitrage_FindsOpportunity(t *testing.T) {
	service := NewService()

	event := models.Event{
		ID:       "test_001",
		Sport:    "Futebol",
		HomeTeam: "Time A",
		AwayTeam: "Time B",
		Odds: []models.Odd{
			{BookmakerID: "betano", Outcome: "home", Value: 2.10},
			{BookmakerID: "pinnacle", Outcome: "draw", Value: 3.60},
			{BookmakerID: "pinnacle", Outcome: "away", Value: 4.20},
		},
	}

	opp, found := service.detectArbitrage(event)

	if !found {
		t.Error("Expected to find arbitrage opportunity")
	}
	if opp.ProfitPercent <= 0 {
		t.Errorf("Expected positive profit, got %.2f", opp.ProfitPercent)
	}
	if len(opp.Bets) != 3 {
		t.Errorf("Expected 3 bets, got %d", len(opp.Bets))
	}
}

func TestDetectArbitrage_NoOpportunity(t *testing.T) {
	service := NewService()

	// Odds que não geram arbitragem (soma > 1)
	event := models.Event{
		ID:       "test_002",
		Sport:    "Futebol",
		HomeTeam: "Time A",
		AwayTeam: "Time B",
		Odds: []models.Odd{
			{BookmakerID: "betano", Outcome: "home", Value: 1.50},
			{BookmakerID: "betano", Outcome: "draw", Value: 3.00},
			{BookmakerID: "betano", Outcome: "away", Value: 5.00},
		},
	}

	_, found := service.detectArbitrage(event)

	if found {
		t.Error("Expected no arbitrage opportunity")
	}
}

func TestCalculateStakes_ValidRequest(t *testing.T) {
	service := NewService()

	req := models.CalculateRequest{
		TotalInvest: 1000,
		Odds: []models.Odd{
			{BookmakerID: "betano", Outcome: "home", Value: 2.10},
			{BookmakerID: "pinnacle", Outcome: "draw", Value: 3.60},
			{BookmakerID: "pinnacle", Outcome: "away", Value: 4.20},
		},
		RoundStakes: true,
	}

	result := service.CalculateStakes(req)

	if !result.Success {
		t.Fatalf("Expected success, got error: %s", result.Error)
	}
	if result.ProfitPercent <= 0 {
		t.Errorf("Expected positive profit, got %.2f", result.ProfitPercent)
	}
	if result.TotalInvest > 1000 {
		t.Errorf("Expected total invest <= 1000, got %.2f", result.TotalInvest)
	}
}

func TestCalculateStakes_InvalidInvestment(t *testing.T) {
	service := NewService()

	req := models.CalculateRequest{
		TotalInvest: 0,
		Odds: []models.Odd{
			{BookmakerID: "betano", Outcome: "home", Value: 2.10},
		},
	}

	result := service.CalculateStakes(req)

	if result.Success {
		t.Error("Expected failure for zero investment")
	}
	if result.Error == "" {
		t.Error("Expected error message")
	}
}

func TestCalculateStakes_NoArbitrage(t *testing.T) {
	service := NewService()

	req := models.CalculateRequest{
		TotalInvest: 100,
		Odds: []models.Odd{
			{BookmakerID: "betano", Outcome: "home", Value: 1.50},
			{BookmakerID: "betano", Outcome: "away", Value: 2.00},
		},
	}

	result := service.CalculateStakes(req)

	if result.Success {
		t.Error("Expected failure when no arbitrage exists")
	}
}

func TestCalculateStakes_WithLockStakes(t *testing.T) {
	service := NewService()

	req := models.CalculateRequest{
		TotalInvest: 500,
		Odds: []models.Odd{
			{BookmakerID: "betano", Outcome: "home", Value: 2.10},
			{BookmakerID: "pinnacle", Outcome: "draw", Value: 3.60},
			{BookmakerID: "pinnacle", Outcome: "away", Value: 4.20},
		},
		LockStakes: map[string]float64{
			"betano": 200, // Trava R$200 na Betano
		},
	}

	result := service.CalculateStakes(req)

	if !result.Success {
		t.Fatalf("Expected success, got error: %s", result.Error)
	}

	// Verifica se a aposta travada está presente
	foundLocked := false
	for _, bet := range result.Bets {
		if bet.BookmakerID == "betano" && bet.Stake == 200 {
			foundLocked = true
			break
		}
	}

	if !foundLocked {
		t.Error("Expected locked stake to be preserved")
	}
}

func TestGetBookmakers(t *testing.T) {
	service := NewService()

	bookmakers := service.GetBookmakers()

	if len(bookmakers) == 0 {
		t.Error("Expected at least one active bookmaker")
	}

	// Verifica se todas as casas retornadas estão ativas
	for _, bm := range bookmakers {
		if !bm.IsActive {
			t.Errorf("Expected bookmaker %s to be active", bm.Name)
		}
	}
}

func TestFindArbitrages_SortsByProfit(t *testing.T) {
	service := NewService()

	events := []models.Event{
		{
			ID: "evt_1",
			Odds: []models.Odd{
				{BookmakerID: "betano", Outcome: "home", Value: 2.10},
				{BookmakerID: "pinnacle", Outcome: "away", Value: 2.15},
			},
		},
		{
			ID: "evt_2",
			Odds: []models.Odd{
				{BookmakerID: "betano", Outcome: "home", Value: 2.50},
				{BookmakerID: "pinnacle", Outcome: "away", Value: 1.80},
				{BookmakerID: "kto", Outcome: "draw", Value: 4.00},
			},
		},
	}

	opportunities := service.FindArbitrages(events)

	if len(opportunities) < 2 {
		t.Skip("Skipping sort test - not enough opportunities in mock data")
	}

	// Verifica ordenação decrescente por lucro
	for i := 1; i < len(opportunities); i++ {
		if opportunities[i].ProfitPercent > opportunities[i-1].ProfitPercent {
			t.Error("Expected opportunities to be sorted by profit (descending)")
			break
		}
	}
}
