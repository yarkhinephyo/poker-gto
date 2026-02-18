package poker

// BaselineOpenRanges returns standard GTO opening ranges for 6-max NL Hold'em.
// These are calibrated for 6-max play (wider than full-ring).
func BaselineOpenRanges() map[Position]*Range {
	ranges := make(map[Position]*Range)
	raise := RangeEntry{RaiseFreq: 1.0}

	// UTG 6-max (~17% of hands, ~220 combos)
	utg := NewRange()
	utg.SetHands(raise,
		// Pairs: 66+
		"AA", "KK", "QQ", "JJ", "TT", "99", "88", "77", "66",
		// Suited aces
		"AKs", "AQs", "AJs", "ATs", "A9s",
		// Suited broadways
		"KQs", "KJs", "KTs",
		"QJs", "QTs",
		"JTs",
		// Suited connectors
		"T9s", "98s", "87s", "76s",
		// Offsuit broadways
		"AKo", "AQo", "AJo",
		"KQo",
	)
	// Mixed: varied frequencies based on hand strength
	utg.SetHands(RangeEntry{RaiseFreq: 0.65}, "55")
	utg.SetHands(RangeEntry{RaiseFreq: 0.35}, "44")
	utg.SetHands(RangeEntry{RaiseFreq: 0.80}, "A8s")
	utg.SetHands(RangeEntry{RaiseFreq: 0.70}, "A5s") // blocker value
	utg.SetHands(RangeEntry{RaiseFreq: 0.75}, "K9s")
	utg.SetHands(RangeEntry{RaiseFreq: 0.35}, "65s")
	utg.SetHands(RangeEntry{RaiseFreq: 0.70}, "ATo")
	ranges[UTG] = utg

	// HJ 6-max (~21% of hands, ~280 combos)
	hj := NewRange()
	hj.SetHands(raise,
		"AA", "KK", "QQ", "JJ", "TT", "99", "88", "77", "66",
		"AKs", "AQs", "AJs", "ATs", "A9s", "A8s",
		"KQs", "KJs", "KTs", "K9s",
		"QJs", "QTs", "Q9s",
		"JTs", "J9s",
		"T9s",
		"98s", "87s", "76s",
		"AKo", "AQo", "AJo", "ATo",
		"KQo",
	)
	hj.SetHands(RangeEntry{RaiseFreq: 0.70}, "55")
	hj.SetHands(RangeEntry{RaiseFreq: 0.45}, "44")
	hj.SetHands(RangeEntry{RaiseFreq: 0.80}, "A7s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.65}, "A6s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.75}, "A5s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.55}, "A4s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.60}, "K8s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.50}, "J8s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.55}, "T8s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.45}, "65s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.40}, "54s")
	hj.SetHands(RangeEntry{RaiseFreq: 0.65}, "KJo")
	hj.SetHands(RangeEntry{RaiseFreq: 0.55}, "QJo")
	ranges[HJ] = hj

	// CO 6-max (~28% of hands, ~370 combos)
	co := NewRange()
	co.SetHands(raise,
		"AA", "KK", "QQ", "JJ", "TT", "99", "88", "77", "66", "55",
		"AKs", "AQs", "AJs", "ATs", "A9s", "A8s", "A7s", "A6s", "A5s", "A4s",
		"KQs", "KJs", "KTs", "K9s", "K8s",
		"QJs", "QTs", "Q9s",
		"JTs", "J9s",
		"T9s", "T8s",
		"98s", "97s",
		"87s", "86s",
		"76s", "75s",
		"65s", "64s",
		"54s",
		"AKo", "AQo", "AJo", "ATo",
		"KQo", "KJo", "KTo",
		"QJo",
	)
	co.SetHands(RangeEntry{RaiseFreq: 0.75}, "44")
	co.SetHands(RangeEntry{RaiseFreq: 0.50}, "33")
	co.SetHands(RangeEntry{RaiseFreq: 0.60}, "A3s")
	co.SetHands(RangeEntry{RaiseFreq: 0.40}, "A2s")
	co.SetHands(RangeEntry{RaiseFreq: 0.55}, "K7s")
	co.SetHands(RangeEntry{RaiseFreq: 0.45}, "K6s")
	co.SetHands(RangeEntry{RaiseFreq: 0.55}, "Q8s")
	co.SetHands(RangeEntry{RaiseFreq: 0.50}, "J8s")
	co.SetHands(RangeEntry{RaiseFreq: 0.40}, "T7s")
	co.SetHands(RangeEntry{RaiseFreq: 0.30}, "53s")
	co.SetHands(RangeEntry{RaiseFreq: 0.25}, "43s")
	co.SetHands(RangeEntry{RaiseFreq: 0.65}, "QTo")
	co.SetHands(RangeEntry{RaiseFreq: 0.55}, "JTo")
	co.SetHands(RangeEntry{RaiseFreq: 0.70}, "A9o")
	ranges[CO] = co

	// BTN 6-max (~43% of hands, ~570 combos)
	btn := NewRange()
	btn.SetHands(raise,
		"AA", "KK", "QQ", "JJ", "TT", "99", "88", "77", "66", "55", "44", "33", "22",
		"AKs", "AQs", "AJs", "ATs", "A9s", "A8s", "A7s", "A6s", "A5s", "A4s", "A3s", "A2s",
		"KQs", "KJs", "KTs", "K9s", "K8s", "K7s", "K6s", "K5s", "K4s",
		"QJs", "QTs", "Q9s", "Q8s", "Q7s",
		"JTs", "J9s", "J8s", "J7s",
		"T9s", "T8s", "T7s",
		"98s", "97s", "96s",
		"87s", "86s", "85s",
		"76s", "75s", "74s",
		"65s", "64s",
		"54s", "53s",
		"43s",
		"AKo", "AQo", "AJo", "ATo", "A9o", "A8o", "A7o",
		"KQo", "KJo", "KTo", "K9o",
		"QJo", "QTo", "Q9o",
		"JTo", "J9o",
		"T9o",
	)
	btn.SetHands(RangeEntry{RaiseFreq: 0.70}, "K3s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.55}, "K2s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.60}, "Q6s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.45}, "Q5s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.35}, "J6s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.30}, "T6s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.25}, "95s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.20}, "84s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.20}, "73s")
	btn.SetHands(RangeEntry{RaiseFreq: 0.65}, "A6o")
	btn.SetHands(RangeEntry{RaiseFreq: 0.55}, "A5o")
	btn.SetHands(RangeEntry{RaiseFreq: 0.50}, "K8o")
	btn.SetHands(RangeEntry{RaiseFreq: 0.40}, "Q8o")
	btn.SetHands(RangeEntry{RaiseFreq: 0.30}, "J8o")
	btn.SetHands(RangeEntry{RaiseFreq: 0.25}, "T8o")
	btn.SetHands(RangeEntry{RaiseFreq: 0.35}, "98o")
	ranges[BTN] = btn

	// SB 6-max (~40% of hands) - raise or fold, no open-limping
	sb := NewRange()
	sb.SetHands(raise,
		"AA", "KK", "QQ", "JJ", "TT", "99", "88", "77", "66", "55", "44",
		"AKs", "AQs", "AJs", "ATs", "A9s", "A8s", "A7s", "A6s", "A5s", "A4s", "A3s", "A2s",
		"KQs", "KJs", "KTs", "K9s", "K8s", "K7s", "K6s",
		"QJs", "QTs", "Q9s", "Q8s", "Q7s",
		"JTs", "J9s", "J8s", "J7s",
		"T9s", "T8s", "T7s",
		"98s", "97s", "96s",
		"87s", "86s", "85s",
		"76s", "75s",
		"65s", "64s",
		"54s", "53s",
		"43s",
		"AKo", "AQo", "AJo", "ATo", "A9o", "A8o",
		"KQo", "KJo", "KTo", "K9o",
		"QJo", "QTo",
		"JTo",
	)
	sb.SetHands(RangeEntry{RaiseFreq: 0.60}, "33")
	sb.SetHands(RangeEntry{RaiseFreq: 0.40}, "22")
	sb.SetHands(RangeEntry{RaiseFreq: 0.55}, "K5s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.45}, "K4s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.45}, "Q6s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.35}, "J6s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.30}, "T6s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.25}, "95s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.20}, "84s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.20}, "74s")
	sb.SetHands(RangeEntry{RaiseFreq: 0.60}, "A7o")
	sb.SetHands(RangeEntry{RaiseFreq: 0.50}, "A6o")
	sb.SetHands(RangeEntry{RaiseFreq: 0.40}, "A5o")
	sb.SetHands(RangeEntry{RaiseFreq: 0.45}, "Q9o")
	sb.SetHands(RangeEntry{RaiseFreq: 0.35}, "J9o")
	sb.SetHands(RangeEntry{RaiseFreq: 0.30}, "T9o")
	sb.SetHands(RangeEntry{RaiseFreq: 0.25}, "98o")
	ranges[SB] = sb

	return ranges
}

// Baseline3BetRanges returns estimated 3-bet ranges by position.
// Used as the villain range when hero faces a 3-bet.
func Baseline3BetRanges(threeBettor Position, opener Position) *Range {
	r := NewRange()
	raise := RangeEntry{RaiseFreq: 1.0}
	mixed := RangeEntry{RaiseFreq: 0.5}

	// 3-bet range depends on position of both opener and 3-bettor
	switch {
	// Vs UTG open: very tight 3-bet
	case opener == UTG:
		r.SetHands(raise, "AA", "KK", "QQ", "AKs")
		r.SetHands(mixed, "JJ", "AKo", "AQs")

	// Vs HJ/CO open: moderate 3-bet
	case opener == HJ || opener == CO:
		r.SetHands(raise, "AA", "KK", "QQ", "JJ", "AKs", "AKo")
		r.SetHands(mixed, "TT", "AQs", "AQo")
		// Bluffs from IP positions
		if !isOutOfPosition(threeBettor, opener) {
			r.SetHands(mixed, "A5s", "A4s", "K9s")
		}

	// Vs BTN open: widest 3-bet (especially from blinds)
	case opener == BTN:
		r.SetHands(raise,
			"AA", "KK", "QQ", "JJ", "TT",
			"AKs", "AKo", "AQs",
		)
		r.SetHands(mixed,
			"99", "AQo", "AJs", "ATs",
			"KQs", "KJs",
			// Bluffs
			"A5s", "A4s", "A3s", "K5s", "Q9s",
		)

	// Vs SB open: BB 3-bets wider
	case opener == SB:
		r.SetHands(raise,
			"AA", "KK", "QQ", "JJ", "TT", "99",
			"AKs", "AKo", "AQs", "AQo", "AJs",
		)
		r.SetHands(mixed,
			"88", "77", "ATs", "A9s",
			"KQs", "KJs", "KTs",
			"QJs",
			"A5s", "A4s", "A3s", "A2s",
			"AJo", "KQo",
		)

	default:
		r.SetHands(raise, "AA", "KK", "QQ", "AKs")
		r.SetHands(mixed, "JJ", "AKo", "AQs")
	}

	return r
}

// BaselineVsRaiseRanges returns calling/3-bet ranges vs an open raise.
func BaselineVsRaiseRanges() map[Position]*Range {
	ranges := make(map[Position]*Range)
	threebet := RangeEntry{RaiseFreq: 1.0}
	call := RangeEntry{CallFreq: 1.0}

	// BB vs UTG open - tight defense
	bbVsUtg := NewRange()
	bbVsUtg.SetHands(threebet,
		"AA", "KK", "QQ", "AKs",
	)
	bbVsUtg.SetHands(RangeEntry{RaiseFreq: 0.5},
		"JJ", "AQs", "AKo",
	)
	bbVsUtg.SetHands(call,
		"TT", "99", "88", "77", "66", "55", "44", "33", "22",
		"AJs", "ATs", "A9s", "A8s", "A7s", "A6s", "A5s", "A4s", "A3s", "A2s",
		"KQs", "KJs", "KTs", "K9s",
		"QJs", "QTs", "Q9s",
		"JTs", "J9s",
		"T9s", "T8s",
		"98s", "97s",
		"87s", "86s",
		"76s", "75s",
		"65s", "64s",
		"54s", "53s",
		"43s",
		"AQo", "AJo", "ATo",
		"KQo", "KJo",
		"QJo",
	)
	ranges[BB] = bbVsUtg

	return ranges
}
