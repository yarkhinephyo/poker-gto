package poker

import "testing"

func TestHandComboString(t *testing.T) {
	tests := []struct {
		combo HandCombo
		want  string
	}{
		{HandCombo{High: Ace, Low: Ace}, "AA"},
		{HandCombo{High: Ace, Low: King, Suited: true}, "AKs"},
		{HandCombo{High: Ace, Low: King, Suited: false}, "AKo"},
		{HandCombo{High: Ten, Low: Nine, Suited: true}, "T9s"},
	}
	for _, tt := range tests {
		if got := tt.combo.String(); got != tt.want {
			t.Errorf("HandCombo.String() = %q, want %q", got, tt.want)
		}
	}
}

func TestParseHandCombo(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"AKs", "AKs"},
		{"TT", "TT"},
		{"72o", "72o"},
		{"KA s", ""}, // invalid
	}
	for _, tt := range tests {
		combo, err := ParseHandCombo(tt.input)
		if tt.want == "" {
			if err == nil {
				t.Errorf("ParseHandCombo(%q) should error", tt.input)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseHandCombo(%q) error: %v", tt.input, err)
			continue
		}
		if got := combo.String(); got != tt.want {
			t.Errorf("ParseHandCombo(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestAll169Combos(t *testing.T) {
	combos := All169Combos()
	if len(combos) != 169 {
		t.Errorf("All169Combos() returned %d combos, want 169", len(combos))
	}
	// Verify uniqueness
	seen := make(map[string]bool)
	for _, c := range combos {
		s := c.String()
		if seen[s] {
			t.Errorf("duplicate combo: %s", s)
		}
		seen[s] = true
	}
}

func TestRangeSetGet(t *testing.T) {
	r := NewRange()
	r.SetHands(RangeEntry{RaiseFreq: 1.0}, "AA", "AKs", "AKo")

	tests := []struct {
		hand     string
		wantFreq float64
	}{
		{"AA", 1.0},
		{"AKs", 1.0},
		{"AKo", 1.0},
		{"72o", 0.0},
	}
	for _, tt := range tests {
		combo, _ := ParseHandCombo(tt.hand)
		entry := r.Get(combo)
		if entry.RaiseFreq != tt.wantFreq {
			t.Errorf("Range.Get(%s) raise freq = %f, want %f", tt.hand, entry.RaiseFreq, tt.wantFreq)
		}
	}
}

func TestCardsToCombo(t *testing.T) {
	tests := []struct {
		c1, c2 string
		want   string
	}{
		{"As", "Ah", "AA"},
		{"As", "Ks", "AKs"},
		{"Ah", "Ks", "AKo"},
		{"9d", "Ts", "T9o"},
	}
	for _, tt := range tests {
		c1, _ := ParseCard(tt.c1)
		c2, _ := ParseCard(tt.c2)
		combo := CardsToCombo(c1, c2)
		if got := combo.String(); got != tt.want {
			t.Errorf("CardsToCombo(%s, %s) = %q, want %q", tt.c1, tt.c2, got, tt.want)
		}
	}
}

func TestBaselineRangesExist(t *testing.T) {
	ranges := BaselineOpenRanges()
	for _, pos := range []Position{UTG, HJ, CO, BTN, SB} {
		r, ok := ranges[pos]
		if !ok {
			t.Errorf("missing baseline range for %s", pos)
			continue
		}
		combos := r.TotalCombos()
		if combos <= 0 {
			t.Errorf("%s range has 0 combos", pos)
		}
		t.Logf("%s: %.0f combos in range", pos, combos)
	}
}

func TestNumCombos(t *testing.T) {
	pair := HandCombo{High: Ace, Low: Ace}
	if pair.NumCombos() != 6 {
		t.Errorf("pair combos = %d, want 6", pair.NumCombos())
	}
	suited := HandCombo{High: Ace, Low: King, Suited: true}
	if suited.NumCombos() != 4 {
		t.Errorf("suited combos = %d, want 4", suited.NumCombos())
	}
	offsuit := HandCombo{High: Ace, Low: King, Suited: false}
	if offsuit.NumCombos() != 12 {
		t.Errorf("offsuit combos = %d, want 12", offsuit.NumCombos())
	}
}
