package poker

// Position represents a player's seat at a 6-max table.
type Position uint8

const (
	UTG Position = iota // Under the Gun
	HJ                  // Hijack
	CO                  // Cutoff
	BTN                 // Button
	SB                  // Small Blind
	BB                  // Big Blind
)

var positionNames = [...]string{"UTG", "HJ", "CO", "BTN", "SB", "BB"}

// AllPositions in action order (pre-flop: UTG first, post-flop: SB first).
var AllPositions = []Position{UTG, HJ, CO, BTN, SB, BB}

func (p Position) String() string {
	if int(p) < len(positionNames) {
		return positionNames[p]
	}
	return "?"
}

// ParsePosition parses a position string (case-insensitive).
func ParsePosition(s string) (Position, bool) {
	for i, name := range positionNames {
		if name == s {
			return Position(i), true
		}
	}
	// Common aliases
	switch s {
	case "MP", "mp":
		return HJ, true
	case "utg":
		return UTG, true
	case "hj":
		return HJ, true
	case "co":
		return CO, true
	case "btn":
		return BTN, true
	case "sb":
		return SB, true
	case "bb":
		return BB, true
	}
	return 0, false
}

// PreFlopOrder returns positions in pre-flop action order starting from UTG.
func PreFlopOrder() []Position {
	return []Position{UTG, HJ, CO, BTN, SB, BB}
}

// PostFlopOrder returns positions in post-flop action order starting from SB.
func PostFlopOrder() []Position {
	return []Position{SB, BB, UTG, HJ, CO, BTN}
}
