package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"poker-cli/src/poker"
)

var eof bool

func main() {
	// Parse flags
	for _, arg := range os.Args[1:] {
		if arg == "--no-color" || arg == "--nocolor" {
			poker.DisableColors()
		}
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║     Poker GTO Simulator (6-Max)      ║")
	fmt.Println("╚══════════════════════════════════════╝")
	fmt.Println()

	for {
		runHand(reader)
		if eof {
			break
		}
		fmt.Println()
		if !askYesNo(reader, "Analyze another hand?") {
			fmt.Println("Good luck at the tables!")
			break
		}
	}
}

func runHand(reader *bufio.Reader) {
	heroPos := askPosition(reader)
	if eof {
		return
	}
	fmt.Printf("\n  You are in the %s\n\n", heroPos)

	gs := poker.NewGameState()
	collectActions(reader, heroPos, gs)
	if eof {
		return
	}

	mode := askMode(reader, gs)
	if eof {
		return
	}

	solver := poker.NewGTOSolver()

	switch mode {
	case "preflop":
		solvePreflopMode(solver, heroPos, gs)
	case "postflop":
		solvePostflopMode(reader, solver, heroPos, gs)
	case "equity":
		equityCalcMode(reader, heroPos, gs)
	}
}

func solvePreflopMode(solver *poker.GTOSolver, heroPos poker.Position, gs *poker.GameState) {
	fmt.Println("\n  Running equity simulation...")
	result := solver.SolvePreflop(heroPos, gs)
	title := fmt.Sprintf("%s Equity-Based Range", heroPos)

	actions := gs.ActionsForStreet()
	numRaises := 0
	for _, a := range actions {
		if a.Type == poker.Raise {
			numRaises++
		}
	}
	switch {
	case numRaises >= 3:
		title += " (Facing 4-Bet)"
	case numRaises == 2:
		title += " (Facing 3-Bet)"
	case numRaises == 1:
		title += " (Facing Raise)"
	default:
		title += " (Open)"
	}

	poker.DisplayRange(result, title)
}

func solvePostflopMode(reader *bufio.Reader, solver *poker.GTOSolver, heroPos poker.Position, gs *poker.GameState) {
	board := askBoard(reader)
	if eof {
		return
	}
	gs.SetBoard(board)

	heroRange := solver.SolvePreflop(heroPos, gs)
	villainRange := poker.BaselineOpenRanges()[poker.BTN]

	fmt.Println("\n  Showing your position's GTO range given this board.")
	fmt.Println("  Running post-flop simulation...")
	result := solver.SolvePostflop(heroPos, heroRange, villainRange, board)

	title := fmt.Sprintf("%s Range on %s", heroPos, boardString(board))
	poker.DisplayRange(result, title)
}

func equityCalcMode(reader *bufio.Reader, heroPos poker.Position, gs *poker.GameState) {
	c1, c2 := askHoleCards(reader)
	if eof {
		return
	}
	board := askOptionalBoardWithValidation(reader, c1, c2)
	if eof {
		return
	}

	villainRange := getVillainRange(gs)

	fmt.Printf("\n  Calculating equity for %s%s", c1, c2)
	if len(board) > 0 {
		fmt.Printf(" on %s", boardString(board))
	}
	fmt.Println("...")

	result := poker.CalculateEquity([2]poker.Card{c1, c2}, board, villainRange, 500000)

	fmt.Printf("\n  ┌─────────────────────────────┐\n")
	fmt.Printf("  │ Hand:   %s%s                 │\n", c1, c2)
	if len(board) > 0 {
		fmt.Printf("  │ Board:  %-20s│\n", boardString(board))
	}
	fmt.Printf("  │ Equity: %5.1f%%               │\n", result.Equity*100)
	fmt.Printf("  │ Wins:   %-20d│\n", result.Wins)
	fmt.Printf("  │ Ties:   %-20d│\n", result.Ties)
	fmt.Printf("  │ Total:  %-20d│\n", result.Total)
	fmt.Printf("  └─────────────────────────────┘\n")
}

func askPosition(reader *bufio.Reader) poker.Position {
	for {
		fmt.Print("  What is your position? (UTG/HJ/CO/BTN/SB/BB): ")
		input := readLine(reader)
		if eof {
			return poker.UTG
		}
		pos, ok := poker.ParsePosition(strings.ToUpper(input))
		if ok {
			return pos
		}
		fmt.Println("  Invalid position. Choose: UTG, HJ, CO, BTN, SB, BB")
	}
}

func collectActions(reader *bufio.Reader, heroPos poker.Position, gs *poker.GameState) {
	order := poker.PreFlopOrder()
	fmt.Println("  Enter preflop actions (fold / call / raise <BB> / done):")
	fmt.Println()

	heroIdx := -1
	for i, pos := range order {
		if pos == heroPos {
			heroIdx = i
			break
		}
	}

	// Phase 1: Collect actions for positions before hero
	for i := 0; i < heroIdx; i++ {
		pos := order[i]
		if !collectOneAction(reader, pos, gs) {
			return
		}
	}

	// Check if there's a raise before hero — if not, hero is opening
	hasRaiseBefore := false
	for _, a := range gs.ActionsForStreet() {
		if a.Type == poker.Raise {
			hasRaiseBefore = true
			break
		}
	}

	// Phase 2: Ask for hero's action (if they've already acted, e.g., opened)
	if !hasRaiseBefore {
		// No raise before hero — ask if hero wants to open
		fmt.Printf("  %s (you) action: ", heroPos)
		input := strings.ToLower(readLine(reader))
		if eof {
			return
		}
		if input == "done" || input == "d" || input == "" || input == "fold" || input == "f" {
			// Hero hasn't acted yet, solver will show open range
		} else {
			action, ok := parseAction(input, heroPos)
			if ok {
				gs.AddAction(action)
				fmt.Printf("  -> %s\n", action)

				// Phase 3: If hero raised, collect remaining actions (allows 3-bet)
				if action.Type == poker.Raise {
					fmt.Println()
					fmt.Println("  Continue with actions after you (opponents may 3-bet):")
					for i := heroIdx + 1; i < len(order); i++ {
						if !collectOneAction(reader, order[i], gs) {
							return
						}
					}
				}
			}
		}
	}
}

func collectOneAction(reader *bufio.Reader, pos poker.Position, gs *poker.GameState) bool {
	for {
		fmt.Printf("  %s action: ", pos)
		input := strings.ToLower(readLine(reader))
		if eof {
			return false
		}

		if input == "done" || input == "d" || input == "" {
			gs.AddAction(poker.Action{Position: pos, Type: poker.Fold})
			fmt.Printf("  -> %s folds\n", pos)
			return true
		}

		action, ok := parseAction(input, pos)
		if ok {
			gs.AddAction(action)
			fmt.Printf("  -> %s\n", action)
			return true
		}
		fmt.Println("  Invalid. Use: fold, call, raise <amount> (min 2BB), done")
	}
}

func parseAction(input string, pos poker.Position) (poker.Action, bool) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return poker.Action{}, false
	}

	switch parts[0] {
	case "fold", "f":
		return poker.Action{Position: pos, Type: poker.Fold}, true
	case "call", "c":
		return poker.Action{Position: pos, Type: poker.Call}, true
	case "check", "x":
		return poker.Action{Position: pos, Type: poker.Check}, true
	case "raise", "r":
		amount := 2.5
		if len(parts) > 1 {
			if a, err := strconv.ParseFloat(parts[1], 64); err == nil {
				amount = a
			}
		}
		if amount < 2.0 {
			fmt.Println("  Minimum raise is 2BB.")
			return poker.Action{}, false
		}
		return poker.Action{Position: pos, Type: poker.Raise, Amount: amount}, true
	}
	return poker.Action{}, false
}

func askMode(reader *bufio.Reader, gs *poker.GameState) string {
	fmt.Println()
	fmt.Println("  Analysis mode:")
	fmt.Println("    1) Pre-flop range chart")
	fmt.Println("    2) Post-flop analysis")
	fmt.Println("    3) Equity calculator")
	fmt.Print("  Choose (1/2/3): ")

	input := readLine(reader)
	if eof {
		return "preflop"
	}
	switch input {
	case "2":
		return "postflop"
	case "3":
		return "equity"
	default:
		return "preflop"
	}
}

func askBoard(reader *bufio.Reader) []poker.Card {
	for {
		fmt.Print("  Enter board cards (e.g., 'Ah Kd 7c'): ")
		input := readLine(reader)
		if eof {
			return nil
		}
		cards, err := parseCardsStrict(input)
		if err != "" {
			fmt.Printf("  %s\n", err)
			continue
		}
		if len(cards) >= 3 && len(cards) <= 5 {
			if dup := findDuplicate(cards); dup != "" {
				fmt.Printf("  Duplicate card: %s — each card can only appear once.\n", dup)
				continue
			}
			return cards
		}
		fmt.Println("  Enter 3-5 cards. Use rank (2-9,T,J,Q,K,A) + suit (s,h,d,c), e.g. 'Ah Kd 7c'")
	}
}

func askOptionalBoardWithValidation(reader *bufio.Reader, holeCard1, holeCard2 poker.Card) []poker.Card {
	for {
		fmt.Print("  Enter board cards (or press Enter for pre-flop): ")
		input := readLine(reader)
		if eof || input == "" {
			return nil
		}
		cards, err := parseCardsStrict(input)
		if err != "" {
			fmt.Printf("  %s\n", err)
			continue
		}
		if len(cards) < 3 || len(cards) > 5 {
			fmt.Println("  Enter 3-5 cards, or press Enter for pre-flop.")
			continue
		}
		// Check for duplicates within board
		if dup := findDuplicate(cards); dup != "" {
			fmt.Printf("  Duplicate card: %s — each card can only appear once.\n", dup)
			continue
		}
		// Check for conflicts with hole cards
		for _, c := range cards {
			if c == holeCard1 || c == holeCard2 {
				fmt.Printf("  Card %s is already in your hand — choose different cards.\n", c)
				cards = nil
				break
			}
		}
		if cards != nil {
			return cards
		}
	}
}

func askHoleCards(reader *bufio.Reader) (poker.Card, poker.Card) {
	for {
		fmt.Print("  Enter your hole cards (e.g., 'As Kh'): ")
		input := readLine(reader)
		if eof {
			return poker.Card{}, poker.Card{}
		}
		cards, err := parseCardsStrict(input)
		if err != "" {
			fmt.Printf("  %s\n", err)
			continue
		}
		if len(cards) != 2 {
			fmt.Println("  Enter exactly 2 cards. Use rank (2-9,T,J,Q,K,A) + suit (s,h,d,c), e.g. 'As Kh'")
			continue
		}
		if cards[0] == cards[1] {
			fmt.Println("  Both cards are the same — enter two different cards.")
			continue
		}
		return cards[0], cards[1]
	}
}

// parseCardsStrict parses cards and reports specific errors for bad notation.
func parseCardsStrict(input string) ([]poker.Card, string) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil, ""
	}
	var cards []poker.Card
	for _, p := range parts {
		c, err := poker.ParseCard(p)
		if err != nil {
			return nil, fmt.Sprintf("Invalid card '%s'. Use rank (2-9,T,J,Q,K,A) + suit (s,h,d,c), e.g. 'As'", p)
		}
		cards = append(cards, c)
	}
	return cards, ""
}

// findDuplicate returns the string of the first duplicate card, or "" if none.
func findDuplicate(cards []poker.Card) string {
	seen := make(map[int]bool)
	for _, c := range cards {
		if seen[c.Index()] {
			return c.String()
		}
		seen[c.Index()] = true
	}
	return ""
}

func askYesNo(reader *bufio.Reader, prompt string) bool {
	fmt.Printf("  %s (y/n): ", prompt)
	input := strings.ToLower(readLine(reader))
	if eof {
		return false
	}
	return input == "y" || input == "yes" || input == ""
}

func getVillainRange(gs *poker.GameState) *poker.Range {
	actions := gs.ActionsForStreet()
	for i := len(actions) - 1; i >= 0; i-- {
		if actions[i].Type == poker.Raise {
			ranges := poker.BaselineOpenRanges()
			if r, ok := ranges[actions[i].Position]; ok {
				return r
			}
		}
	}
	return poker.BaselineOpenRanges()[poker.BTN]
}

func boardString(cards []poker.Card) string {
	strs := make([]string, len(cards))
	for i, c := range cards {
		strs[i] = c.String()
	}
	return strings.Join(strs, " ")
}

func readLine(reader *bufio.Reader) string {
	line, err := reader.ReadString('\n')
	if err != nil {
		if err == io.EOF {
			eof = true
			return strings.TrimSpace(line)
		}
		eof = true
		return ""
	}
	return strings.TrimSpace(line)
}
