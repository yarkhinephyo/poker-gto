package poker

import (
	"fmt"
	"strings"
)

// HandCombo represents a starting hand type (e.g., "AKs", "TT", "72o").
type HandCombo struct {
	High   Rank
	Low    Rank
	Suited bool // only meaningful when High != Low
}

func (h HandCombo) String() string {
	if h.High == h.Low {
		return h.High.String() + h.Low.String()
	}
	if h.Suited {
		return h.High.String() + h.Low.String() + "s"
	}
	return h.High.String() + h.Low.String() + "o"
}

// IsPair returns true if this is a pocket pair.
func (h HandCombo) IsPair() bool {
	return h.High == h.Low
}

// NumCombos returns how many specific card combinations this hand represents.
func (h HandCombo) NumCombos() int {
	if h.IsPair() {
		return 6 // C(4,2)
	}
	if h.Suited {
		return 4 // one per suit
	}
	return 12 // 4*4 - 4 suited
}

// RangeAction indicates what to do with a hand.
type RangeAction uint8

const (
	RangeFold  RangeAction = iota
	RangeCall              // flat call / limp
	RangeRaise             // open raise or 3-bet
)

func (ra RangeAction) String() string {
	switch ra {
	case RangeFold:
		return "F"
	case RangeCall:
		return "C"
	case RangeRaise:
		return "R"
	default:
		return "?"
	}
}

// RangeEntry stores the action frequencies for a hand.
type RangeEntry struct {
	RaiseFreq float64 // 0.0-1.0
	CallFreq  float64 // 0.0-1.0
	// FoldFreq = 1.0 - RaiseFreq - CallFreq
}

// PrimaryAction returns the dominant action for display.
func (re RangeEntry) PrimaryAction() RangeAction {
	foldFreq := 1.0 - re.RaiseFreq - re.CallFreq
	if re.RaiseFreq >= re.CallFreq && re.RaiseFreq >= foldFreq {
		return RangeRaise
	}
	if re.CallFreq >= foldFreq {
		return RangeCall
	}
	return RangeFold
}

// Range represents a full 13x13 grid of starting hand actions.
// Indexed as [highRank][lowRank] where ranks go from Ace(0) to Two(12).
type Range struct {
	Entries [13][13]RangeEntry
}

// NewRange creates an empty range (all folds).
func NewRange() *Range {
	return &Range{}
}

// rankToIndex converts a Rank to a 0-12 grid index (Ace=0, Two=12).
func rankToIndex(r Rank) int {
	return int(Ace - r)
}

// indexToRank converts a 0-12 grid index back to a Rank.
func indexToRank(i int) Rank {
	return Rank(int(Ace) - i)
}

// Set sets the frequencies for a hand combo.
func (r *Range) Set(combo HandCombo, entry RangeEntry) {
	hi := rankToIndex(combo.High)
	lo := rankToIndex(combo.Low)
	if combo.IsPair() {
		r.Entries[hi][lo] = entry
	} else if combo.Suited {
		// Suited hands: row < col (upper triangle)
		r.Entries[hi][lo] = entry
	} else {
		// Offsuit hands: row > col (lower triangle)
		r.Entries[lo][hi] = entry
	}
}

// Get returns the entry for a hand combo.
func (r *Range) Get(combo HandCombo) RangeEntry {
	hi := rankToIndex(combo.High)
	lo := rankToIndex(combo.Low)
	if combo.IsPair() {
		return r.Entries[hi][lo]
	} else if combo.Suited {
		return r.Entries[hi][lo]
	}
	return r.Entries[lo][hi]
}

// GetByCards returns the entry for two specific cards.
func (r *Range) GetByCards(c1, c2 Card) RangeEntry {
	combo := CardsToCombo(c1, c2)
	return r.Get(combo)
}

// CardsToCombo converts two cards to a HandCombo.
func CardsToCombo(c1, c2 Card) HandCombo {
	high, low := c1.Rank, c2.Rank
	if low > high {
		high, low = low, high
	}
	suited := c1.Suit == c2.Suit
	return HandCombo{High: high, Low: low, Suited: suited && high != low}
}

// All169Combos returns all 169 unique starting hand combos.
func All169Combos() []HandCombo {
	combos := make([]HandCombo, 0, 169)
	for _, r1 := range AllRanks {
		for _, r2 := range AllRanks {
			if r1 > r2 {
				// Suited
				combos = append(combos, HandCombo{High: r1, Low: r2, Suited: true})
				// Offsuit
				combos = append(combos, HandCombo{High: r1, Low: r2, Suited: false})
			} else if r1 == r2 {
				// Pair
				combos = append(combos, HandCombo{High: r1, Low: r2})
			}
		}
	}
	return combos
}

// ParseHandCombo parses a string like "AKs", "TT", "72o".
func ParseHandCombo(s string) (HandCombo, error) {
	s = strings.TrimSpace(s)
	if len(s) < 2 || len(s) > 3 {
		return HandCombo{}, fmt.Errorf("invalid hand combo: %q", s)
	}
	r1, ok1 := rankFromChar[s[0]]
	r2, ok2 := rankFromChar[s[1]]
	if !ok1 || !ok2 {
		return HandCombo{}, fmt.Errorf("invalid ranks in hand combo: %q", s)
	}
	high, low := r1, r2
	if low > high {
		high, low = low, high
	}
	suited := false
	if len(s) == 3 {
		switch s[2] {
		case 's':
			suited = true
		case 'o':
			suited = false
		default:
			return HandCombo{}, fmt.Errorf("invalid suffix in hand combo: %q", s)
		}
	}
	if high == low {
		suited = false
	}
	return HandCombo{High: high, Low: low, Suited: suited}, nil
}

// SetHands is a convenience to set multiple hands to the same entry.
func (r *Range) SetHands(entry RangeEntry, hands ...string) {
	for _, h := range hands {
		combo, err := ParseHandCombo(h)
		if err != nil {
			continue
		}
		r.Set(combo, entry)
	}
}

// HandsInRange returns all combos where raise+call frequency > 0.
func (r *Range) HandsInRange() []HandCombo {
	var result []HandCombo
	for _, combo := range All169Combos() {
		entry := r.Get(combo)
		if entry.RaiseFreq > 0 || entry.CallFreq > 0 {
			result = append(result, combo)
		}
	}
	return result
}

// TotalCombos returns the weighted number of combos in the range.
func (r *Range) TotalCombos() float64 {
	total := 0.0
	for _, combo := range All169Combos() {
		entry := r.Get(combo)
		freq := entry.RaiseFreq + entry.CallFreq
		total += freq * float64(combo.NumCombos())
	}
	return total
}
