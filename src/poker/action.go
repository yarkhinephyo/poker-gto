package poker

import "fmt"

// ActionType represents a player action.
type ActionType uint8

const (
	Fold  ActionType = iota
	Check            // only valid when no bet to call
	Call
	Raise // includes open-raise, 3-bet, etc.
)

var actionNames = [...]string{"Fold", "Check", "Call", "Raise"}

func (a ActionType) String() string {
	if int(a) < len(actionNames) {
		return actionNames[a]
	}
	return "?"
}

// Action represents a single player action with context.
type Action struct {
	Position Position
	Type     ActionType
	Amount   float64 // in BB (e.g., 2.5 for a 2.5x raise)
}

func (a Action) String() string {
	switch a.Type {
	case Raise:
		return fmt.Sprintf("%s Raise %.1fBB", a.Position, a.Amount)
	case Call:
		return fmt.Sprintf("%s Call", a.Position)
	case Fold:
		return fmt.Sprintf("%s Fold", a.Position)
	case Check:
		return fmt.Sprintf("%s Check", a.Position)
	default:
		return fmt.Sprintf("%s %s", a.Position, a.Type)
	}
}

// Street represents the current betting round.
type Street uint8

const (
	PreFlop Street = iota
	Flop
	Turn
	River
)

var streetNames = [...]string{"Pre-Flop", "Flop", "Turn", "River"}

func (s Street) String() string {
	if int(s) < len(streetNames) {
		return streetNames[s]
	}
	return "?"
}

// GameState tracks the current state of a hand.
type GameState struct {
	Street     Street
	Actions    []Action
	Board      []Card
	PotSize    float64 // in BB
	NumPlayers int     // active players still in the hand
}

// NewGameState creates a fresh pre-flop game state for a 6-max table.
func NewGameState() *GameState {
	return &GameState{
		Street:     PreFlop,
		PotSize:    1.5, // SB (0.5) + BB (1.0)
		NumPlayers: 6,
	}
}

// AddAction records a player action and updates state.
func (gs *GameState) AddAction(action Action) {
	gs.Actions = append(gs.Actions, action)
	switch action.Type {
	case Fold:
		gs.NumPlayers--
	case Call:
		gs.PotSize += currentBet(gs) // simplified
	case Raise:
		gs.PotSize += action.Amount
	}
}

// SetBoard sets the community cards and advances the street.
func (gs *GameState) SetBoard(cards []Card) {
	gs.Board = cards
	switch len(cards) {
	case 3:
		gs.Street = Flop
	case 4:
		gs.Street = Turn
	case 5:
		gs.Street = River
	}
}

// LastRaiseAmount returns the last raise size, or 1.0 (BB) if no raises.
func (gs *GameState) LastRaiseAmount() float64 {
	for i := len(gs.Actions) - 1; i >= 0; i-- {
		if gs.Actions[i].Type == Raise {
			return gs.Actions[i].Amount
		}
	}
	return 1.0 // default BB
}

// ActionsForStreet returns actions for the current street only.
func (gs *GameState) ActionsForStreet() []Action {
	// For simplicity, return all actions (pre-flop only in v1)
	return gs.Actions
}

func currentBet(gs *GameState) float64 {
	for i := len(gs.Actions) - 1; i >= 0; i-- {
		if gs.Actions[i].Type == Raise {
			return gs.Actions[i].Amount
		}
	}
	return 1.0 // BB
}
