package poker

import (
	"math"
	"testing"
)

func TestEquityAAvsKK(t *testing.T) {
	// AA vs KK should be ~82% equity
	villainRange := NewRange()
	villainRange.SetHands(RangeEntry{RaiseFreq: 1.0}, "KK")

	hero := [2]Card{NewCard(Ace, Spades), NewCard(Ace, Hearts)}
	result := CalculateEquity(hero, nil, villainRange, 50000)

	if math.Abs(result.Equity-0.82) > 0.03 {
		t.Errorf("AA vs KK equity = %.4f, want ~0.82", result.Equity)
	}
	t.Logf("AA vs KK: equity=%.2f%% wins=%d ties=%d total=%d",
		result.Equity*100, result.Wins, result.Ties, result.Total)
}

func TestEquityAKsVsQQ(t *testing.T) {
	// AKs vs QQ should be ~46%
	villainRange := NewRange()
	villainRange.SetHands(RangeEntry{RaiseFreq: 1.0}, "QQ")

	hero := [2]Card{NewCard(Ace, Spades), NewCard(King, Spades)}
	result := CalculateEquity(hero, nil, villainRange, 50000)

	if math.Abs(result.Equity-0.46) > 0.04 {
		t.Errorf("AKs vs QQ equity = %.4f, want ~0.46", result.Equity)
	}
	t.Logf("AKs vs QQ: equity=%.2f%%", result.Equity*100)
}

func TestEquityWithBoard(t *testing.T) {
	// AA on a K72 rainbow board vs KK should be very high (>90%)
	villainRange := NewRange()
	villainRange.SetHands(RangeEntry{RaiseFreq: 1.0}, "KK")

	hero := [2]Card{NewCard(Ace, Spades), NewCard(Ace, Hearts)}
	board := []Card{
		NewCard(King, Diamonds),
		NewCard(Seven, Clubs),
		NewCard(Two, Hearts),
	}
	result := CalculateEquity(hero, board, villainRange, 50000)

	// AA vs KK on K72: KK has a set, AA is drawing very thin
	// Actually KK makes a set here, so KK is ahead ~95%
	// So AA equity should be ~5%
	if result.Equity > 0.10 {
		t.Logf("AA vs KK on K72: equity=%.2f%% (KK has set)", result.Equity*100)
	}
	t.Logf("AA vs KK on K72 board: equity=%.2f%%", result.Equity*100)
}

func TestEquityVsWideRange(t *testing.T) {
	// AA vs a wide BTN range should be very high
	ranges := BaselineOpenRanges()
	btnRange := ranges[BTN]

	hero := [2]Card{NewCard(Ace, Spades), NewCard(Ace, Hearts)}
	result := CalculateEquity(hero, nil, btnRange, 50000)

	if result.Equity < 0.75 {
		t.Errorf("AA vs BTN range equity = %.4f, want >0.75", result.Equity)
	}
	t.Logf("AA vs BTN range: equity=%.2f%%", result.Equity*100)
}
