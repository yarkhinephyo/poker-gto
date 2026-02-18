package poker

import (
	"testing"
)

func TestSolvePreflopOpenUTG(t *testing.T) {
	solver := NewGTOSolver()
	gs := NewGameState()

	result := solver.SolvePreflop(UTG, gs)
	combos := result.TotalCombos()

	t.Logf("UTG open range: %.0f combos", combos)

	// UTG 6-max should be ~150-250 combos (~14-18%)
	if combos < 150 || combos > 280 {
		t.Errorf("UTG open range combos = %.0f, expected 150-280", combos)
	}

	// AA and KK should always be raises
	aa, _ := ParseHandCombo("AA")
	kk, _ := ParseHandCombo("KK")
	if result.Get(aa).RaiseFreq < 1.0 {
		t.Error("AA should be 100% raise UTG")
	}
	if result.Get(kk).RaiseFreq < 1.0 {
		t.Error("KK should be 100% raise UTG")
	}

	// 72o should never be in range
	trash, _ := ParseHandCombo("72o")
	entry := result.Get(trash)
	if entry.RaiseFreq > 0 || entry.CallFreq > 0 {
		t.Error("72o should not be in UTG open range")
	}
}

func TestSolvePreflopOpenBTN(t *testing.T) {
	solver := NewGTOSolver()
	gs := NewGameState()
	// Simulate everyone folding to BTN
	gs.AddAction(Action{Position: UTG, Type: Fold})
	gs.AddAction(Action{Position: HJ, Type: Fold})
	gs.AddAction(Action{Position: CO, Type: Fold})

	result := solver.SolvePreflop(BTN, gs)
	combos := result.TotalCombos()

	t.Logf("BTN open range: %.0f combos", combos)

	// BTN should be wide (~350-500 combos)
	if combos < 300 {
		t.Errorf("BTN open range too tight: %.0f combos", combos)
	}
}

func TestSolveFacing3Bet(t *testing.T) {
	solver := NewGTOSolver()
	gs := NewGameState()
	gs.AddAction(Action{Position: UTG, Type: Raise, Amount: 2.5})
	gs.AddAction(Action{Position: HJ, Type: Fold})
	gs.AddAction(Action{Position: CO, Type: Fold})
	gs.AddAction(Action{Position: BTN, Type: Raise, Amount: 8.0}) // 3-bet

	result := solver.SolvePreflop(UTG, gs)
	combos := result.TotalCombos()

	t.Logf("UTG vs 3-bet range: %.0f combos", combos)

	// Should be very tight
	if combos > 100 {
		t.Errorf("UTG vs 3-bet range too wide: %.0f combos", combos)
	}

	// AA should definitely be in range
	aa, _ := ParseHandCombo("AA")
	entry := result.Get(aa)
	if entry.RaiseFreq <= 0 && entry.CallFreq <= 0 {
		t.Error("AA should be in range vs 3-bet")
	}
}

func TestBaseline3BetRanges(t *testing.T) {
	// 3-bet vs UTG should be very tight
	vsUtg := Baseline3BetRanges(BTN, UTG)
	combos := vsUtg.TotalCombos()
	t.Logf("3-bet range vs UTG: %.0f combos", combos)
	if combos > 80 {
		t.Errorf("3-bet range vs UTG too wide: %.0f combos", combos)
	}

	// 3-bet vs BTN should be wider
	vsBtn := Baseline3BetRanges(SB, BTN)
	combosBtn := vsBtn.TotalCombos()
	t.Logf("3-bet range vs BTN: %.0f combos", combosBtn)
	if combosBtn < 50 {
		t.Errorf("3-bet range vs BTN too tight: %.0f combos", combosBtn)
	}
	if combosBtn <= combos {
		t.Error("3-bet range vs BTN should be wider than vs UTG")
	}
}

func TestMixedStrategyFrequencies(t *testing.T) {
	solver := NewGTOSolver()
	solver.SimsPerHand = 5000 // fewer sims for speed
	gs := NewGameState()
	gs.AddAction(Action{Position: UTG, Type: Fold})
	gs.AddAction(Action{Position: HJ, Type: Fold})
	gs.AddAction(Action{Position: CO, Type: Fold})
	gs.AddAction(Action{Position: BTN, Type: Raise, Amount: 2.5})

	result := solver.SolvePreflop(SB, gs)

	// Count hands with partial (mixed) frequencies
	mixedCount := 0
	for _, combo := range All169Combos() {
		entry := result.Get(combo)
		totalFreq := entry.RaiseFreq + entry.CallFreq
		if totalFreq > 0.01 && totalFreq < 0.99 {
			mixedCount++
			t.Logf("  Mixed: %s  raise=%.0f%% call=%.0f%% fold=%.0f%%",
				combo, entry.RaiseFreq*100, entry.CallFreq*100, (1-totalFreq)*100)
		}
	}

	t.Logf("Total mixed-frequency hands: %d", mixedCount)
	if mixedCount == 0 {
		t.Error("Expected some hands with mixed (partial) frequencies near the defend threshold")
	}
}
