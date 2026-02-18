package poker

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"time"
)

// GTOSolver calculates GTO ranges based on game state.
type GTOSolver struct {
	SimsPerHand int // simulations per hand combo
	Verbose     bool
}

// NewGTOSolver creates a solver with default settings.
func NewGTOSolver() *GTOSolver {
	return &GTOSolver{
		SimsPerHand: 20000,
	}
}

// SolvePreflop calculates the GTO range for a position given prior actions.
func (s *GTOSolver) SolvePreflop(heroPos Position, gameState *GameState) *Range {
	baseRanges := BaselineOpenRanges()

	actions := gameState.ActionsForStreet()

	if len(actions) == 0 {
		return s.solveOpenRange(heroPos, baseRanges)
	}

	var lastRaiser Position
	numRaises := 0
	for _, a := range actions {
		if a.Type == Raise {
			lastRaiser = a.Position
			numRaises++
		}
	}

	if numRaises == 1 {
		return s.solveFacingRaise(heroPos, lastRaiser, gameState, baseRanges)
	}

	if numRaises >= 2 {
		return s.solveFacing3Bet(heroPos, gameState, baseRanges)
	}

	return s.solveOpenRange(heroPos, baseRanges)
}

// SolvePostflop calculates equity-based ranges given a board.
func (s *GTOSolver) SolvePostflop(heroPos Position, heroRange *Range, villainRange *Range, board []Card) *Range {
	result := NewRange()
	combos := heroRange.HandsInRange()
	total := len(combos)

	fmt.Printf("  Simulating %d hand combos on %v...\n", total, cardsToString(board))

	for i, combo := range combos {
		printProgress(i+1, total)

		c1, c2 := comboToCards(combo, board)
		if c1.Rank == 0 {
			continue
		}

		eq := CalculateEquity([2]Card{c1, c2}, board, villainRange, s.SimsPerHand)
		entry := equityToAction(eq.Equity, 0.5)
		result.Set(combo, entry)
	}
	printDone(total)

	return result
}

func (s *GTOSolver) solveOpenRange(heroPos Position, baseRanges map[Position]*Range) *Range {
	if r, ok := baseRanges[heroPos]; ok {
		return r
	}
	return NewRange()
}

func (s *GTOSolver) solveFacingRaise(heroPos Position, raiserPos Position, gs *GameState, baseRanges map[Position]*Range) *Range {
	raiserRange := baseRanges[raiserPos]
	if raiserRange == nil {
		raiserRange = baseRanges[CO]
	}

	raiseBB := gs.LastRaiseAmount()

	// Calculate call amount based on blinds already posted
	var callAmount float64
	switch heroPos {
	case BB:
		callAmount = raiseBB - 1.0
	case SB:
		callAmount = raiseBB - 0.5
	default:
		callAmount = raiseBB
	}
	if callAmount < 0 {
		callAmount = 0
	}

	// Target defend % using MDF with position and raiser adjustments
	// MDF = pot / (pot + bet) is the theoretical maximum defend frequency
	potAfterCall := gs.PotSize + callAmount
	mdf := gs.PotSize / potAfterCall

	// Position multiplier: how much of MDF we actually defend
	posMult := defendPositionMultiplier(heroPos, raiserPos)
	// Raiser tightness: defend less vs tight raisers
	tightMult := raiserTightnessMultiplier(raiserPos)

	targetDefendPct := mdf * posMult * tightMult
	targetDefendCombos := targetDefendPct * 1326.0 // C(52,2) total combos

	fmt.Printf("  Calculating %s defend range vs %s raise (%.1fBB)...\n", heroPos, raiserPos, raiseBB)
	fmt.Printf("  Target defend: %.0f%% (~%.0f combos)\n", targetDefendPct*100, targetDefendCombos)

	// Run equity simulations for all 169 hand types
	result := NewRange()
	combos := All169Combos()
	total := len(combos)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	type comboEquity struct {
		combo  HandCombo
		equity float64
	}
	var equities []comboEquity

	for i, combo := range combos {
		printProgress(i+1, total)
		c1, c2 := comboToCardsSimple(combo, rng)
		eq := CalculateEquity([2]Card{c1, c2}, nil, raiserRange, s.SimsPerHand)
		equities = append(equities, comboEquity{combo, eq.Equity})
	}
	printDone(total)

	// Sort by equity descending — best hands first
	sort.Slice(equities, func(i, j int) bool {
		return equities[i].equity > equities[j].equity
	})

	// Adjust equities for playability before selecting hands
	heroOOP := isOutOfPosition(heroPos, raiserPos)
	for i := range equities {
		combo := equities[i].combo

		// Suited connectors/gappers get a playability bonus (implied odds)
		if combo.Suited && !combo.IsPair() && combo.High-combo.Low <= 2 && combo.High >= Five {
			equities[i].equity += 0.02
		}

		// Weak offsuit aces OOP get a penalty (hard to play post-flop)
		// A2o-A5o from OOP are dominated traps — fold these
		if heroOOP && !combo.Suited && combo.High == Ace && combo.Low <= Five {
			equities[i].equity -= 0.10
		}
		// Weak offsuit Kx OOP also penalized (K2o-K5o fold from SB)
		if heroOOP && !combo.Suited && combo.High == King && combo.Low <= Five {
			equities[i].equity -= 0.05
		}
		// Weak suited queens OOP: Q3s and below don't have enough playability
		if heroOOP && combo.Suited && combo.High == Queen && combo.Low <= Three {
			equities[i].equity -= 0.03
		}
	}

	// Re-sort after adjustments
	sort.Slice(equities, func(i, j int) bool {
		return equities[i].equity > equities[j].equity
	})

	// Find the threshold equity at the defend cutoff point
	thresholdEquity := 0.0
	accum := 0.0
	for _, ce := range equities {
		n := float64(ce.combo.NumCombos())
		accum += n
		if accum >= targetDefendCombos {
			thresholdEquity = ce.equity
			break
		}
	}

	// Mixed strategy zone: hands near the threshold equity get partial frequencies.
	// Wider band (±5%) produces more varied frequencies instead of binary include/exclude.
	const mixedMargin = 0.05
	mixedHigh := thresholdEquity + mixedMargin
	mixedLow := thresholdEquity - mixedMargin

	accumulatedCombos := 0.0
	for _, ce := range equities {
		if ce.equity < mixedLow {
			break // all remaining hands are pure folds
		}

		n := float64(ce.combo.NumCombos())
		accumulatedCombos += n

		// Calculate frequency based on position relative to mixed zone
		var freq float64
		if ce.equity >= mixedHigh {
			freq = 1.0
		} else {
			// Linear interpolation: mixedHigh → 1.0, mixedLow → 0.0
			freq = (ce.equity - mixedLow) / (mixedHigh - mixedLow)
			if freq < 0 {
				freq = 0
			}
			if freq > 1 {
				freq = 1
			}
		}

		action := classifyDefendAction(ce.combo, heroOOP, raiserPos)
		// Hands with both raise and call (polarized bluffs/value) bypass gradient —
		// their frequencies are set by strategic classification, not equity threshold.
		if action.RaiseFreq > 0 && action.CallFreq > 0 {
			result.Set(ce.combo, action)
			continue
		}
		// Scale pure-action frequencies by the mixed strategy factor
		action.RaiseFreq *= freq
		action.CallFreq *= freq
		result.Set(ce.combo, action)
	}

	return result
}

// classifyDefendAction decides whether a hand should 3-bet or call in defense.
// Uses polarized range construction: value hands + blocker bluffs as 3-bets,
// medium-equity hands as flat calls. This matches GTO solver output.
func classifyDefendAction(combo HandCombo, heroOOP bool, raiserPos Position) RangeEntry {
	// Raiser tightness affects which hands are value vs bluff 3-bets
	tightRaiser := raiserPos == UTG || raiserPos == HJ
	wideRaiser := raiserPos == BTN || raiserPos == SB

	// === VALUE 3-BETS ===

	// AA, KK: always 3-bet for value
	if combo.IsPair() && combo.High >= King {
		return RangeEntry{RaiseFreq: 1.0}
	}

	// AKs: always 3-bet for value
	if combo.High == Ace && combo.Low == King && combo.Suited {
		return RangeEntry{RaiseFreq: 1.0}
	}

	// QQ: vs tight raisers, mixed 3-bet/call (risk of 4-bet by AA/KK)
	// vs wide raisers, pure 3-bet
	if combo.IsPair() && combo.High == Queen {
		if tightRaiser {
			if heroOOP {
				return RangeEntry{RaiseFreq: 0.4, CallFreq: 0.6}
			}
			return RangeEntry{RaiseFreq: 0.6, CallFreq: 0.4}
		}
		return RangeEntry{RaiseFreq: 1.0}
	}

	// AKo: 3-bet from IP, mixed OOP vs tight
	if combo.High == Ace && combo.Low == King && !combo.Suited {
		if tightRaiser {
			if heroOOP {
				return RangeEntry{RaiseFreq: 0.35, CallFreq: 0.65}
			}
			return RangeEntry{RaiseFreq: 0.65, CallFreq: 0.35}
		}
		return RangeEntry{RaiseFreq: 0.75, CallFreq: 0.25}
	}

	// JJ: 3-bet vs wide raisers, call vs tight
	if combo.IsPair() && combo.High == Jack {
		if wideRaiser {
			return RangeEntry{RaiseFreq: 0.7, CallFreq: 0.3}
		}
		return RangeEntry{CallFreq: 1.0}
	}

	// === BLUFF 3-BETS (blocker hands) ===
	// These hands have an Ace blocker (removes AA/AK from villain range)
	// and don't play well as flat calls (dominated post-flop)

	// A5s: primary 3-bet bluff — blocks AA, wheel potential
	if combo.High == Ace && combo.Suited && combo.Low == Five {
		if heroOOP {
			if tightRaiser {
				return RangeEntry{RaiseFreq: 0.4, CallFreq: 0.6}
			}
			return RangeEntry{RaiseFreq: 0.6, CallFreq: 0.4}
		}
		return RangeEntry{RaiseFreq: 0.8, CallFreq: 0.2}
	}

	// A4s: secondary bluff 3-bet
	if combo.High == Ace && combo.Suited && combo.Low == Four {
		if heroOOP {
			if tightRaiser {
				return RangeEntry{RaiseFreq: 0.3, CallFreq: 0.7}
			}
			return RangeEntry{RaiseFreq: 0.5, CallFreq: 0.5}
		}
		return RangeEntry{RaiseFreq: 0.7, CallFreq: 0.3}
	}

	// A3s, A2s: occasional bluffs IP vs wide raisers
	if combo.High == Ace && combo.Suited && (combo.Low == Three || combo.Low == Two) {
		if !heroOOP && wideRaiser {
			return RangeEntry{RaiseFreq: 0.4, CallFreq: 0.6}
		}
		if !heroOOP {
			return RangeEntry{RaiseFreq: 0.2, CallFreq: 0.8}
		}
		return RangeEntry{CallFreq: 1.0}
	}

	// K5s: IP bluff 3-bet vs wide raisers (K blocker)
	if combo.High == King && combo.Suited && combo.Low == Five && !heroOOP && wideRaiser {
		return RangeEntry{RaiseFreq: 0.3, CallFreq: 0.7}
	}

	// === FLAT CALLS (medium hands — good playability, poor 3-bet value) ===

	// AQs: mostly call, light 3-bet vs wide openers
	if combo.High == Ace && combo.Low == Queen && combo.Suited {
		if wideRaiser {
			return RangeEntry{RaiseFreq: 0.3, CallFreq: 0.7}
		}
		return RangeEntry{RaiseFreq: 0.1, CallFreq: 0.9}
	}

	// AQo: flat call vs tight, mixed vs wide
	if combo.High == Ace && combo.Low == Queen && !combo.Suited {
		if wideRaiser && !heroOOP {
			return RangeEntry{RaiseFreq: 0.2, CallFreq: 0.8}
		}
		return RangeEntry{CallFreq: 1.0}
	}

	// All other pairs: call (set-mine)
	if combo.IsPair() {
		return RangeEntry{CallFreq: 1.0}
	}

	// Everything else in range: call
	return RangeEntry{CallFreq: 1.0}
}

// defendPositionMultiplier returns what fraction of theoretical MDF to defend.
// Accounts for equity realization (IP > OOP) and blind discounts.
func defendPositionMultiplier(hero, villain Position) float64 {
	// BB gets a big discount (already invested 1BB, best pot odds)
	if hero == BB {
		return 0.85
	}
	// SB is worst position post-flop
	if hero == SB {
		return 0.60
	}
	// IP positions: CO, BTN defend more aggressively
	if !isOutOfPosition(hero, villain) {
		return 0.65 // IP with implied odds advantage
	}
	// OOP non-blind (rare: e.g., UTG vs later position re-raise)
	return 0.50
}

// raiserTightnessMultiplier adjusts defend frequency based on how tight the raiser is.
// Tighter raiser = defend less (their range is stronger).
func raiserTightnessMultiplier(raiser Position) float64 {
	switch raiser {
	case UTG:
		return 0.85
	case HJ:
		return 0.90
	case CO:
		return 0.95
	case BTN:
		return 1.00
	case SB:
		return 1.00
	default:
		return 0.90
	}
}

func (s *GTOSolver) solveFacing3Bet(heroPos Position, gs *GameState, baseRanges map[Position]*Range) *Range {
	// Identify the original raiser and 3-bettor from action history
	actions := gs.ActionsForStreet()
	var opener, threeBettor Position
	raiseCount := 0
	for _, a := range actions {
		if a.Type == Raise {
			raiseCount++
			if raiseCount == 1 {
				opener = a.Position
			} else if raiseCount == 2 {
				threeBettor = a.Position
			}
		}
	}

	// If hero faces a 4-bet or higher, use ultra-tight range
	if raiseCount >= 3 {
		return s.solveFacing4Bet()
	}

	// Determine if hero was the original raiser or a cold-caller
	heroWasOpener := heroPos == opener

	// Get the 3-bettor's estimated range
	threeBetRange := Baseline3BetRanges(threeBettor, opener)

	// 3-bet sizing and pot calculation
	threeBetSize := gs.LastRaiseAmount()
	var callAmount float64
	switch heroPos {
	case BB:
		callAmount = threeBetSize - 1.0
	case SB:
		callAmount = threeBetSize - 0.5
	default:
		callAmount = threeBetSize
	}
	if callAmount < 0 {
		callAmount = 0
	}

	// MDF against the 3-bet
	potAfterCall := gs.PotSize + callAmount
	mdf := gs.PotSize / potAfterCall

	// Defend a fraction of the opener's range, not all 1326 combos
	var targetDefendCombos float64
	if heroWasOpener {
		// Get opener's range size and defend ~45% of it (tighter vs tight 3-bettors)
		openerRange := baseRanges[heroPos]
		if openerRange == nil {
			openerRange = baseRanges[CO]
		}
		openCombos := openerRange.TotalCombos()
		defendFrac := mdf * 0.65 // defend ~45% of open range
		targetDefendCombos = openCombos * defendFrac
	} else {
		// Cold-caller facing open + 3-bet: only premiums (~30-50 combos)
		targetDefendCombos = 40
	}
	targetDefendPct := targetDefendCombos / 1326.0

	fmt.Printf("  Calculating %s range vs %s 3-bet (%.1fBB)...\n", heroPos, threeBettor, threeBetSize)
	fmt.Printf("  Target defend: %.0f%% (~%.0f combos)\n", targetDefendPct*100, targetDefendCombos)

	// Run equity simulations
	result := NewRange()
	combos := All169Combos()
	total := len(combos)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	type comboEquity struct {
		combo  HandCombo
		equity float64
	}
	var equities []comboEquity

	for i, combo := range combos {
		printProgress(i+1, total)
		c1, c2 := comboToCardsSimple(combo, rng)
		eq := CalculateEquity([2]Card{c1, c2}, nil, threeBetRange, s.SimsPerHand)
		equities = append(equities, comboEquity{combo, eq.Equity})
	}
	printDone(total)

	sort.Slice(equities, func(i, j int) bool {
		return equities[i].equity > equities[j].equity
	})

	// Find threshold equity for mixed strategy gradient
	thresholdEquity := 0.0
	accum := 0.0
	for _, ce := range equities {
		n := float64(ce.combo.NumCombos())
		accum += n
		if accum >= targetDefendCombos {
			thresholdEquity = ce.equity
			break
		}
	}

	const mixedMargin = 0.05
	mixedHigh := thresholdEquity + mixedMargin
	mixedLow := thresholdEquity - mixedMargin

	accumulatedCombos := 0.0
	for _, ce := range equities {
		if ce.equity < mixedLow {
			break
		}

		n := float64(ce.combo.NumCombos())
		accumulatedCombos += n

		var freq float64
		if ce.equity >= mixedHigh {
			freq = 1.0
		} else {
			freq = (ce.equity - mixedLow) / (mixedHigh - mixedLow)
			if freq < 0 {
				freq = 0
			}
			if freq > 1 {
				freq = 1
			}
		}

		heroIP := !isOutOfPosition(heroPos, threeBettor)
		action := classifyVs3BetAction(ce.combo, heroIP)
		// Hands with both raise and call bypass gradient scaling
		if action.RaiseFreq > 0 && action.CallFreq > 0 {
			result.Set(ce.combo, action)
			continue
		}
		action.RaiseFreq *= freq
		action.CallFreq *= freq
		result.Set(ce.combo, action)
	}

	return result
}

// classifyVs3BetAction decides whether a hand should 4-bet or call vs a 3-bet.
// Uses polarized structure: value 4-bets + blocker bluffs, medium hands call.
func classifyVs3BetAction(combo HandCombo, heroIP bool) RangeEntry {
	// === VALUE 4-BETS ===

	// AA, KK: always 4-bet
	if combo.IsPair() && combo.High >= King {
		return RangeEntry{RaiseFreq: 1.0}
	}
	// QQ: IP = mostly 4-bet, OOP = mixed
	if combo.IsPair() && combo.High == Queen {
		if heroIP {
			return RangeEntry{RaiseFreq: 0.7, CallFreq: 0.3}
		}
		return RangeEntry{RaiseFreq: 0.5, CallFreq: 0.5}
	}
	// AKs: IP = mostly 4-bet, OOP = mixed
	if combo.High == Ace && combo.Low == King && combo.Suited {
		if heroIP {
			return RangeEntry{RaiseFreq: 0.7, CallFreq: 0.3}
		}
		return RangeEntry{RaiseFreq: 0.5, CallFreq: 0.5}
	}
	// AKo: IP = 4-bet, OOP = call
	if combo.High == Ace && combo.Low == King && !combo.Suited {
		if heroIP {
			return RangeEntry{RaiseFreq: 0.6, CallFreq: 0.4}
		}
		return RangeEntry{CallFreq: 1.0}
	}

	// === BLUFF 4-BETS (blocker hands) ===
	// A5s, A4s: 4-bet bluffs (blocker value, fold to 5-bet)
	if combo.High == Ace && combo.Suited && combo.Low == Five {
		if heroIP {
			return RangeEntry{RaiseFreq: 0.5, CallFreq: 0.5}
		}
		return RangeEntry{RaiseFreq: 0.4, CallFreq: 0.6}
	}
	if combo.High == Ace && combo.Suited && combo.Low == Four {
		if heroIP {
			return RangeEntry{RaiseFreq: 0.4, CallFreq: 0.6}
		}
		return RangeEntry{RaiseFreq: 0.3, CallFreq: 0.7}
	}
	// A3s, A2s: IP bluffs only
	if combo.High == Ace && combo.Suited && (combo.Low == Three || combo.Low == Two) {
		if heroIP {
			return RangeEntry{RaiseFreq: 0.3, CallFreq: 0.7}
		}
		return RangeEntry{CallFreq: 1.0}
	}
	// K5s: IP-only bluff
	if combo.High == King && combo.Suited && combo.Low == Five && heroIP {
		return RangeEntry{RaiseFreq: 0.4, CallFreq: 0.6}
	}

	// === FLAT CALLS ===
	// All other hands in range: call
	return RangeEntry{CallFreq: 1.0}
}

// solveFacing4Bet returns a very tight range for facing 4-bet+.
func (s *GTOSolver) solveFacing4Bet() *Range {
	result := NewRange()
	result.SetHands(RangeEntry{RaiseFreq: 1.0}, "AA", "KK")
	result.SetHands(RangeEntry{RaiseFreq: 0.5, CallFreq: 0.5}, "QQ", "AKs")
	result.SetHands(RangeEntry{CallFreq: 0.5}, "JJ", "AKo")
	return result
}

// equityToAction converts equity into raise/call/fold frequencies.
func equityToAction(equity float64, potOdds float64) RangeEntry {
	if equity > 0.65 {
		return RangeEntry{RaiseFreq: 1.0}
	}
	if equity > 0.50 {
		return RangeEntry{RaiseFreq: 0.4, CallFreq: 0.6}
	}
	if equity > potOdds {
		return RangeEntry{CallFreq: 1.0}
	}
	if equity > potOdds*0.8 {
		return RangeEntry{CallFreq: 0.3}
	}
	return RangeEntry{}
}

// isOutOfPosition returns true if hero will be OOP post-flop relative to villain.
// Post-flop order: SB, BB, UTG, HJ, CO, BTN (SB acts first, BTN acts last).
func isOutOfPosition(hero, villain Position) bool {
	postFlopOrder := map[Position]int{
		SB: 0, BB: 1, UTG: 2, HJ: 3, CO: 4, BTN: 5,
	}
	return postFlopOrder[hero] < postFlopOrder[villain]
}

// comboToCards finds specific cards for a combo that don't conflict with the board.
func comboToCards(combo HandCombo, board []Card) (Card, Card) {
	boardSet := make(map[int]bool)
	for _, c := range board {
		boardSet[c.Index()] = true
	}

	suits := []Suit{Spades, Hearts, Diamonds, Clubs}

	if combo.IsPair() {
		for i := 0; i < 4; i++ {
			for j := i + 1; j < 4; j++ {
				c1 := NewCard(combo.High, suits[i])
				c2 := NewCard(combo.Low, suits[j])
				if !boardSet[c1.Index()] && !boardSet[c2.Index()] {
					return c1, c2
				}
			}
		}
	} else if combo.Suited {
		for _, s := range suits {
			c1 := NewCard(combo.High, s)
			c2 := NewCard(combo.Low, s)
			if !boardSet[c1.Index()] && !boardSet[c2.Index()] {
				return c1, c2
			}
		}
	} else {
		for _, s1 := range suits {
			for _, s2 := range suits {
				if s1 == s2 {
					continue
				}
				c1 := NewCard(combo.High, s1)
				c2 := NewCard(combo.Low, s2)
				if !boardSet[c1.Index()] && !boardSet[c2.Index()] {
					return c1, c2
				}
			}
		}
	}
	return Card{}, Card{}
}

// comboToCardsSimple picks representative cards for a combo without board conflicts.
func comboToCardsSimple(combo HandCombo, rng *rand.Rand) (Card, Card) {
	suits := []Suit{Spades, Hearts, Diamonds, Clubs}
	if combo.IsPair() {
		return NewCard(combo.High, suits[0]), NewCard(combo.Low, suits[1])
	}
	if combo.Suited {
		s := suits[rng.Intn(4)]
		return NewCard(combo.High, s), NewCard(combo.Low, s)
	}
	return NewCard(combo.High, Spades), NewCard(combo.Low, Hearts)
}

func cardsToString(cards []Card) string {
	strs := make([]string, len(cards))
	for i, c := range cards {
		strs[i] = c.String()
	}
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += " "
		}
		result += s
	}
	return result
}

var isTTY = checkTTY()

func checkTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func printDone(total int) {
	if isTTY {
		fmt.Printf("\r  [==============================] 100%% (%d/%d) ... done\n", total, total)
	} else {
		fmt.Printf("  ... done\n")
	}
}

func printProgress(current, total int) {
	pct := float64(current) / float64(total)

	if isTTY {
		// TTY: overwrite line with \r
		barWidth := 30
		filled := int(pct * float64(barWidth))
		bar := ""
		for i := 0; i < barWidth; i++ {
			if i < filled {
				bar += "="
			} else if i == filled {
				bar += ">"
			} else {
				bar += " "
			}
		}
		fmt.Printf("\r  [%s] %3.0f%% (%d/%d)", bar, pct*100, current, total)
	} else {
		// Non-TTY: print at 10%, 20%, ..., 100% thresholds
		pctInt := int(pct * 100)
		prevPct := int(float64(current-1) / float64(total) * 100)
		// Print when we cross a 10% boundary
		if pctInt/10 > prevPct/10 || current == total {
			fmt.Printf("  Progress: %d%% (%d/%d)\n", (pctInt/10)*10, current, total)
		}
	}
}
