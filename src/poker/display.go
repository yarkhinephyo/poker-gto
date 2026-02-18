package poker

import (
	"fmt"
	"sort"
	"strings"
)

// ANSI color codes — can be disabled with DisableColors()
var (
	colorReset  = "\033[0m"
	colorRed    = "\033[91m" // bright red for raise
	colorGreen  = "\033[92m" // bright green for call
	colorGray   = "\033[90m" // gray for fold
	colorYellow = "\033[93m" // yellow for mixed
	colorBold   = "\033[1m"
	colorBG     = "\033[48;5;236m" // dark background
)

var colorsEnabled = true

// DisableColors removes all ANSI escape codes from output.
func DisableColors() {
	colorsEnabled = false
	colorReset = ""
	colorRed = ""
	colorGreen = ""
	colorGray = ""
	colorYellow = ""
	colorBold = ""
	colorBG = ""
}

// DisplayRange prints the 13x13 range chart to stdout.
func DisplayRange(r *Range, title string) {
	fmt.Println()
	fmt.Printf("%s%s %s%s\n", colorBold, colorReset, title, colorReset)
	fmt.Println(strings.Repeat("─", 58))

	// Header row
	fmt.Printf("     ")
	for _, rank := range AllRanks {
		fmt.Printf("%-4s", rank.String())
	}
	fmt.Println()
	fmt.Println(strings.Repeat("─", 58))

	for row := 0; row < 13; row++ {
		rowRank := indexToRank(row)
		fmt.Printf(" %s  ", rowRank.String())

		for col := 0; col < 13; col++ {
			entry := r.Entries[row][col]
			colRank := indexToRank(col)

			var label string
			if row == col {
				label = rowRank.String() + colRank.String()
			} else if row < col {
				label = rowRank.String() + colRank.String() + "s"
			} else {
				label = colRank.String() + rowRank.String() + "o"
			}

			color := formatEntry(entry, label)
			fmt.Print(color)
		}
		fmt.Println()
	}

	fmt.Println(strings.Repeat("─", 58))
	printLegend()
	fmt.Println()

	// Print stats
	printRangeStats(r)
	printMixedBreakdown(r)
	printDisclaimer()
}

func formatEntry(entry RangeEntry, label string) string {
	totalFreq := entry.RaiseFreq + entry.CallFreq

	// Hide hands with <=15% frequency — they're effectively folds in the grid
	if totalFreq <= 0.15 {
		return fmt.Sprintf("%s·   %s", colorGray, colorReset)
	}

	// Pad label to 3 chars
	for len(label) < 3 {
		label += " "
	}

	action := entry.PrimaryAction()
	// Mixed = both raise+call, or any partial frequency (not 100% one action)
	isMixed := (entry.RaiseFreq > 0 && entry.CallFreq > 0) || (totalFreq > 0 && totalFreq < 0.95)

	// In no-color mode, prefix with action letter for readability
	if !colorsEnabled {
		var prefix string
		if isMixed {
			prefix = "M"
		} else if action == RangeRaise {
			prefix = "R"
		} else {
			prefix = "C"
		}
		// Truncate label to fit with prefix in 4-char cell
		if len(label) > 3 {
			label = label[:3]
		}
		return fmt.Sprintf("%s%-3s", prefix, label)
	}

	if isMixed {
		return fmt.Sprintf("%s%s %s", colorYellow, label, colorReset)
	}

	switch action {
	case RangeRaise:
		return fmt.Sprintf("%s%s %s", colorRed, label, colorReset)
	case RangeCall:
		return fmt.Sprintf("%s%s %s", colorGreen, label, colorReset)
	default:
		return fmt.Sprintf("%s·   %s", colorGray, colorReset)
	}
}

func printLegend() {
	fmt.Printf("  %sR = Raise%s  %sC = Call%s  %sM = Mixed%s  %s· = Fold%s\n",
		colorRed, colorReset,
		colorGreen, colorReset,
		colorYellow, colorReset,
		colorGray, colorReset,
	)
}

func printRangeStats(r *Range) {
	var raiseCombos, callCombos, mixedCombos, effectiveCombos float64
	for _, combo := range All169Combos() {
		entry := r.Get(combo)
		n := float64(combo.NumCombos())
		totalFreq := entry.RaiseFreq + entry.CallFreq
		if totalFreq <= 0 {
			continue
		}
		effectiveCombos += totalFreq * n
		if totalFreq < 0.95 {
			mixedCombos += totalFreq * n
		} else {
			raiseCombos += entry.RaiseFreq * n
			callCombos += entry.CallFreq * n
		}
	}

	totalPossible := 1326.0 // C(52,2)
	fmt.Printf("  Range: %.0f effective combos (%.1f%%)  |  Raise: %.0f  Call: %.0f  Mixed: %.0f\n",
		effectiveCombos, effectiveCombos/totalPossible*100,
		raiseCombos, callCombos, mixedCombos)
}

func printMixedBreakdown(r *Range) {
	type mixedHand struct {
		name      string
		raiseFreq float64
		callFreq  float64
		totalFreq float64
	}

	// Collect raise/call mixed hands (100% in range, split between raise and call)
	var raiseCallMixed []mixedHand
	for _, combo := range All169Combos() {
		entry := r.Get(combo)
		totalFreq := entry.RaiseFreq + entry.CallFreq
		if totalFreq >= 0.95 && entry.RaiseFreq > 0.01 && entry.CallFreq > 0.01 {
			raiseCallMixed = append(raiseCallMixed, mixedHand{combo.String(), entry.RaiseFreq, entry.CallFreq, totalFreq})
		}
	}

	// Collect call/fold mixed hands (partial frequency)
	var callFoldMixed []mixedHand
	for _, combo := range All169Combos() {
		entry := r.Get(combo)
		totalFreq := entry.RaiseFreq + entry.CallFreq
		if totalFreq > 0.01 && totalFreq < 0.95 {
			callFoldMixed = append(callFoldMixed, mixedHand{combo.String(), entry.RaiseFreq, entry.CallFreq, totalFreq})
		}
	}

	// Print raise/call mixed section
	if len(raiseCallMixed) > 0 {
		sort.Slice(raiseCallMixed, func(i, j int) bool {
			return raiseCallMixed[i].raiseFreq > raiseCallMixed[j].raiseFreq
		})
		fmt.Println()
		fmt.Printf("  %sRaise/call split:%s\n", colorYellow, colorReset)
		for _, h := range raiseCallMixed {
			fmt.Printf("    %-4s raise %.0f%%, call %.0f%%\n",
				h.name, h.raiseFreq*100, h.callFreq*100)
		}
	}

	// Print call/fold mixed section — show top 20 actionable hands, summarize rest
	if len(callFoldMixed) > 0 {
		sort.Slice(callFoldMixed, func(i, j int) bool {
			return callFoldMixed[i].totalFreq > callFoldMixed[j].totalFreq
		})
		fmt.Println()
		fmt.Printf("  %sMixed hands (play at listed frequency):%s\n", colorYellow, colorReset)
		const maxShown = 20
		shown := 0
		belowThreshold := 0
		belowCutoff := 0
		for _, h := range callFoldMixed {
			if h.totalFreq <= 0.15 {
				belowThreshold++
				continue
			}
			if shown >= maxShown {
				belowCutoff++
				continue
			}
			shown++
			foldPct := 100 - h.totalFreq*100
			if h.raiseFreq > 0 && h.callFreq > 0 {
				fmt.Printf("    %-4s raise %.0f%%, call %.0f%%, fold %.0f%%\n",
					h.name, h.raiseFreq*100, h.callFreq*100, foldPct)
			} else if h.raiseFreq > 0 {
				fmt.Printf("    %-4s raise %.0f%%, fold %.0f%%\n", h.name, h.raiseFreq*100, foldPct)
			} else {
				fmt.Printf("    %-4s call %.0f%%, fold %.0f%%\n", h.name, h.callFreq*100, foldPct)
			}
		}
		if belowCutoff > 0 {
			fmt.Printf("    %s(+ %d more marginal hands not shown)%s\n",
				colorGray, belowCutoff, colorReset)
		}
		if belowThreshold > 0 {
			fmt.Printf("    %s(+ %d more hands below 15%% — effectively fold all)%s\n",
				colorGray, belowThreshold, colorReset)
		}
	}
	fmt.Println()
}

func printDisclaimer() {
	fmt.Printf("  %sNote: Mixed frequencies are equity-gradient approximations, not true GTO.%s\n", colorGray, colorReset)
	fmt.Printf("  %sTrue GTO requires CFR (Counterfactual Regret Minimization) solving.%s\n", colorGray, colorReset)
	fmt.Println()
}

// DisplayEquityTable prints an equity comparison table for key hands.
func DisplayEquityTable(hands []HandCombo, equities []float64) {
	fmt.Println()
	fmt.Printf("  %-6s  %s\n", "Hand", "Equity")
	fmt.Println("  " + strings.Repeat("─", 20))
	for i, hand := range hands {
		bar := equityBar(equities[i], 20)
		fmt.Printf("  %-6s  %5.1f%%  %s\n", hand.String(), equities[i]*100, bar)
	}
	fmt.Println()
}

func equityBar(equity float64, width int) string {
	filled := int(equity * float64(width))
	if filled > width {
		filled = width
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	if equity >= 0.65 {
		return colorRed + bar + colorReset
	}
	if equity >= 0.50 {
		return colorYellow + bar + colorReset
	}
	if equity >= 0.35 {
		return colorGreen + bar + colorReset
	}
	return colorGray + bar + colorReset
}
