package poker

import "sort"

// HandRank represents the category of a poker hand.
type HandRank uint8

const (
	HighCard HandRank = iota
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

var handRankNames = [...]string{
	"High Card", "One Pair", "Two Pair", "Three of a Kind",
	"Straight", "Flush", "Full House", "Four of a Kind",
	"Straight Flush", "Royal Flush",
}

func (h HandRank) String() string {
	if int(h) < len(handRankNames) {
		return handRankNames[h]
	}
	return "Unknown"
}

// HandScore encodes the full hand value for comparison.
// Higher is better. Format: HandRank in high bits, then kickers.
type HandScore uint32

// Score returns a comparable score. Higher = better hand.
func Score(rank HandRank, kickers ...Rank) HandScore {
	s := uint32(rank) << 20
	for i, k := range kickers {
		if i >= 5 {
			break
		}
		s |= uint32(k) << (16 - 4*uint(i))
	}
	return HandScore(s)
}

// GetRank extracts the HandRank from a HandScore.
func (s HandScore) GetRank() HandRank {
	return HandRank(uint32(s) >> 20)
}

// EvalResult holds the evaluation of a hand.
type EvalResult struct {
	Score HandScore
	Rank  HandRank
	Name  string
}

// Evaluate5 evaluates exactly 5 cards and returns the result.
func Evaluate5(cards [5]Card) EvalResult {
	// Sort by rank descending
	sorted := cards
	sort.Slice(sorted[:], func(i, j int) bool {
		return sorted[i].Rank > sorted[j].Rank
	})

	// Check flush
	isFlush := true
	for i := 1; i < 5; i++ {
		if sorted[i].Suit != sorted[0].Suit {
			isFlush = false
			break
		}
	}

	// Check straight
	isStraight, straightHigh := checkStraight(sorted)

	// Count ranks
	rankCounts := make(map[Rank]int)
	for _, c := range sorted {
		rankCounts[c.Rank]++
	}

	if isFlush && isStraight {
		if straightHigh == Ace {
			return EvalResult{Score: Score(RoyalFlush, Ace), Rank: RoyalFlush, Name: "Royal Flush"}
		}
		return EvalResult{
			Score: Score(StraightFlush, straightHigh),
			Rank:  StraightFlush,
			Name:  "Straight Flush",
		}
	}

	// Four of a kind
	if quads, kicker, ok := findNOfAKind(rankCounts, 4, sorted); ok {
		return EvalResult{
			Score: Score(FourOfAKind, quads, kicker),
			Rank:  FourOfAKind,
			Name:  "Four of a Kind",
		}
	}

	// Full house
	if trips, pair, ok := findFullHouse(rankCounts, sorted); ok {
		return EvalResult{
			Score: Score(FullHouse, trips, pair),
			Rank:  FullHouse,
			Name:  "Full House",
		}
	}

	if isFlush {
		return EvalResult{
			Score: Score(Flush, sorted[0].Rank, sorted[1].Rank, sorted[2].Rank, sorted[3].Rank, sorted[4].Rank),
			Rank:  Flush,
			Name:  "Flush",
		}
	}

	if isStraight {
		return EvalResult{
			Score: Score(Straight, straightHigh),
			Rank:  Straight,
			Name:  "Straight",
		}
	}

	// Three of a kind
	if trips, ok := findTrips(rankCounts, sorted); ok {
		kickers := kickersExcluding(sorted, trips, 0)
		return EvalResult{
			Score: Score(ThreeOfAKind, trips, kickers[0], kickers[1]),
			Rank:  ThreeOfAKind,
			Name:  "Three of a Kind",
		}
	}

	// Two pair
	if hi, lo, ok := findTwoPair(rankCounts, sorted); ok {
		kicker := kickersExcluding(sorted, hi, lo)
		return EvalResult{
			Score: Score(TwoPair, hi, lo, kicker[0]),
			Rank:  TwoPair,
			Name:  "Two Pair",
		}
	}

	// One pair
	if pair, ok := findOnePair(rankCounts); ok {
		kickers := kickersExcluding(sorted, pair, 0)
		return EvalResult{
			Score: Score(OnePair, pair, kickers[0], kickers[1], kickers[2]),
			Rank:  OnePair,
			Name:  "One Pair",
		}
	}

	// High card
	return EvalResult{
		Score: Score(HighCard, sorted[0].Rank, sorted[1].Rank, sorted[2].Rank, sorted[3].Rank, sorted[4].Rank),
		Rank:  HighCard,
		Name:  "High Card",
	}
}

// BestFive evaluates 7 cards (2 hole + 5 community) and returns the best 5-card hand.
func BestFive(cards []Card) EvalResult {
	if len(cards) < 5 {
		return EvalResult{}
	}
	var best EvalResult
	n := len(cards)
	// Try all C(n,5) combinations
	for i := 0; i < n-4; i++ {
		for j := i + 1; j < n-3; j++ {
			for k := j + 1; k < n-2; k++ {
				for l := k + 1; l < n-1; l++ {
					for m := l + 1; m < n; m++ {
						hand := [5]Card{cards[i], cards[j], cards[k], cards[l], cards[m]}
						result := Evaluate5(hand)
						if result.Score > best.Score {
							best = result
						}
					}
				}
			}
		}
	}
	return best
}

func checkStraight(sorted [5]Card) (bool, Rank) {
	// Normal straight check
	if sorted[0].Rank-sorted[4].Rank == 4 {
		allDiff := true
		for i := 1; i < 5; i++ {
			if sorted[i].Rank == sorted[i-1].Rank {
				allDiff = false
				break
			}
		}
		if allDiff {
			return true, sorted[0].Rank
		}
	}
	// Wheel (A-2-3-4-5)
	if sorted[0].Rank == Ace && sorted[1].Rank == Five && sorted[2].Rank == Four && sorted[3].Rank == Three && sorted[4].Rank == Two {
		return true, Five // 5-high straight
	}
	return false, 0
}

func findNOfAKind(counts map[Rank]int, n int, sorted [5]Card) (Rank, Rank, bool) {
	for _, c := range sorted {
		if counts[c.Rank] == n {
			// Find kicker
			for _, c2 := range sorted {
				if c2.Rank != c.Rank {
					return c.Rank, c2.Rank, true
				}
			}
		}
	}
	return 0, 0, false
}

func findFullHouse(counts map[Rank]int, sorted [5]Card) (Rank, Rank, bool) {
	var trips, pair Rank
	for _, c := range sorted {
		if counts[c.Rank] == 3 && trips == 0 {
			trips = c.Rank
		}
		if counts[c.Rank] == 2 && pair == 0 {
			pair = c.Rank
		}
	}
	if trips != 0 && pair != 0 {
		return trips, pair, true
	}
	return 0, 0, false
}

func findTrips(counts map[Rank]int, sorted [5]Card) (Rank, bool) {
	for _, c := range sorted {
		if counts[c.Rank] == 3 {
			return c.Rank, true
		}
	}
	return 0, false
}

func findTwoPair(counts map[Rank]int, sorted [5]Card) (Rank, Rank, bool) {
	var pairs []Rank
	seen := make(map[Rank]bool)
	for _, c := range sorted {
		if counts[c.Rank] == 2 && !seen[c.Rank] {
			pairs = append(pairs, c.Rank)
			seen[c.Rank] = true
		}
	}
	if len(pairs) == 2 {
		if pairs[0] < pairs[1] {
			pairs[0], pairs[1] = pairs[1], pairs[0]
		}
		return pairs[0], pairs[1], true
	}
	return 0, 0, false
}

func findOnePair(counts map[Rank]int) (Rank, bool) {
	var best Rank
	for r, c := range counts {
		if c == 2 && r > best {
			best = r
		}
	}
	return best, best != 0
}

func kickersExcluding(sorted [5]Card, excl1, excl2 Rank) []Rank {
	var kickers []Rank
	for _, c := range sorted {
		if c.Rank != excl1 && c.Rank != excl2 {
			kickers = append(kickers, c.Rank)
		}
	}
	return kickers
}
