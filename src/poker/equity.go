package poker

import (
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"
)

// EquityResult holds the equity calculation result.
type EquityResult struct {
	Equity float64 // 0.0-1.0, hero's share of pot
	Wins   int64
	Ties   int64
	Total  int64
}

// CalculateEquity runs a Monte Carlo simulation of hero's hand vs a villain range.
// heroCards: hero's 2 hole cards
// board: 0-5 community cards already dealt
// villainRange: the range of hands villain might have
// numSims: number of simulations to run
func CalculateEquity(heroCards [2]Card, board []Card, villainRange *Range, numSims int) EquityResult {
	numWorkers := runtime.NumCPU()
	if numWorkers < 1 {
		numWorkers = 1
	}
	simsPerWorker := numSims / numWorkers

	var totalWins, totalTies, totalRuns int64
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(seed int64) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(seed))
			wins, ties, runs := equityWorker(heroCards, board, villainRange, simsPerWorker, rng)
			atomic.AddInt64(&totalWins, wins)
			atomic.AddInt64(&totalTies, ties)
			atomic.AddInt64(&totalRuns, runs)
		}(int64(w) * 1000003) // different seed per worker
	}
	wg.Wait()

	total := totalWins + totalTies + (totalRuns - totalWins - totalTies)
	equity := (float64(totalWins) + float64(totalTies)*0.5) / float64(total)

	return EquityResult{
		Equity: equity,
		Wins:   totalWins,
		Ties:   totalTies,
		Total:  total,
	}
}

func equityWorker(heroCards [2]Card, board []Card, villainRange *Range, numSims int, rng *rand.Rand) (wins, ties, runs int64) {
	// Build list of cards to exclude (hero + board)
	excluded := make(map[int]bool)
	excluded[heroCards[0].Index()] = true
	excluded[heroCards[1].Index()] = true
	for _, c := range board {
		excluded[c.Index()] = true
	}

	// Build available card pool
	available := make([]Card, 0, 52-len(excluded))
	for i := 0; i < 52; i++ {
		if !excluded[i] {
			available = append(available, CardFromIndex(i))
		}
	}

	// Precompute villain hand combos with their weights
	type villainHand struct {
		c1, c2 Card
		weight float64
	}
	var villainHands []villainHand
	for i := 0; i < len(available); i++ {
		for j := i + 1; j < len(available); j++ {
			c1, c2 := available[i], available[j]
			entry := villainRange.GetByCards(c1, c2)
			w := entry.RaiseFreq + entry.CallFreq
			if w > 0 {
				villainHands = append(villainHands, villainHand{c1, c2, w})
			}
		}
	}

	if len(villainHands) == 0 {
		return 0, 0, 0
	}

	// Build cumulative weights for weighted random selection
	cumWeights := make([]float64, len(villainHands))
	cumWeights[0] = villainHands[0].weight
	for i := 1; i < len(villainHands); i++ {
		cumWeights[i] = cumWeights[i-1] + villainHands[i].weight
	}
	totalWeight := cumWeights[len(cumWeights)-1]

	cardsNeeded := 5 - len(board) // community cards still to come

	for sim := 0; sim < numSims; sim++ {
		// Pick a random villain hand (weighted)
		r := rng.Float64() * totalWeight
		vIdx := binarySearch(cumWeights, r)
		vh := villainHands[vIdx]

		// Build remaining deck (exclude hero, board, villain)
		remaining := make([]Card, 0, len(available)-2)
		for _, c := range available {
			if c.Index() != vh.c1.Index() && c.Index() != vh.c2.Index() {
				remaining = append(remaining, c)
			}
		}

		// Shuffle and deal remaining community cards
		shuffleN(remaining, cardsNeeded, rng)

		// Build full boards
		fullBoard := make([]Card, len(board), 5)
		copy(fullBoard, board)
		fullBoard = append(fullBoard, remaining[:cardsNeeded]...)

		// Evaluate both hands
		heroAll := make([]Card, 0, 7)
		heroAll = append(heroAll, heroCards[0], heroCards[1])
		heroAll = append(heroAll, fullBoard...)

		villainAll := make([]Card, 0, 7)
		villainAll = append(villainAll, vh.c1, vh.c2)
		villainAll = append(villainAll, fullBoard...)

		heroScore := BestFive(heroAll).Score
		villainScore := BestFive(villainAll).Score

		runs++
		if heroScore > villainScore {
			wins++
		} else if heroScore == villainScore {
			ties++
		}
	}
	return
}

// shuffleN partially shuffles the first n elements using Fisher-Yates.
func shuffleN(cards []Card, n int, rng *rand.Rand) {
	for i := 0; i < n && i < len(cards); i++ {
		j := i + rng.Intn(len(cards)-i)
		cards[i], cards[j] = cards[j], cards[i]
	}
}

func binarySearch(cumWeights []float64, target float64) int {
	lo, hi := 0, len(cumWeights)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if cumWeights[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// CalculateHandEquity calculates equity of a specific hand vs a range with no board.
// This is a convenience wrapper for pre-flop equity.
func CalculateHandEquity(c1, c2 Card, villainRange *Range, numSims int) EquityResult {
	return CalculateEquity([2]Card{c1, c2}, nil, villainRange, numSims)
}
