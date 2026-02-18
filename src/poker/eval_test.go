package poker

import "testing"

func cards5(strs ...string) [5]Card {
	var hand [5]Card
	for i, s := range strs {
		c, err := ParseCard(s)
		if err != nil {
			panic(err)
		}
		hand[i] = c
	}
	return hand
}

func cards(strs ...string) []Card {
	out := make([]Card, len(strs))
	for i, s := range strs {
		c, err := ParseCard(s)
		if err != nil {
			panic(err)
		}
		out[i] = c
	}
	return out
}

func TestEvaluate5RoyalFlush(t *testing.T) {
	hand := cards5("As", "Ks", "Qs", "Js", "Ts")
	result := Evaluate5(hand)
	if result.Rank != RoyalFlush {
		t.Errorf("expected Royal Flush, got %v", result.Rank)
	}
}

func TestEvaluate5StraightFlush(t *testing.T) {
	hand := cards5("9h", "8h", "7h", "6h", "5h")
	result := Evaluate5(hand)
	if result.Rank != StraightFlush {
		t.Errorf("expected Straight Flush, got %v", result.Rank)
	}
}

func TestEvaluate5FourOfAKind(t *testing.T) {
	hand := cards5("Ah", "Ad", "Ac", "As", "Kh")
	result := Evaluate5(hand)
	if result.Rank != FourOfAKind {
		t.Errorf("expected Four of a Kind, got %v", result.Rank)
	}
}

func TestEvaluate5FullHouse(t *testing.T) {
	hand := cards5("Ah", "Ad", "Ac", "Ks", "Kh")
	result := Evaluate5(hand)
	if result.Rank != FullHouse {
		t.Errorf("expected Full House, got %v", result.Rank)
	}
}

func TestEvaluate5Flush(t *testing.T) {
	hand := cards5("Ah", "Kh", "9h", "5h", "2h")
	result := Evaluate5(hand)
	if result.Rank != Flush {
		t.Errorf("expected Flush, got %v", result.Rank)
	}
}

func TestEvaluate5Straight(t *testing.T) {
	hand := cards5("Ts", "9h", "8d", "7c", "6s")
	result := Evaluate5(hand)
	if result.Rank != Straight {
		t.Errorf("expected Straight, got %v", result.Rank)
	}
}

func TestEvaluate5Wheel(t *testing.T) {
	hand := cards5("Ah", "2d", "3c", "4s", "5h")
	result := Evaluate5(hand)
	if result.Rank != Straight {
		t.Errorf("expected Straight (wheel), got %v", result.Rank)
	}
}

func TestEvaluate5ThreeOfAKind(t *testing.T) {
	hand := cards5("Ah", "Ad", "Ac", "Ks", "Qh")
	result := Evaluate5(hand)
	if result.Rank != ThreeOfAKind {
		t.Errorf("expected Three of a Kind, got %v", result.Rank)
	}
}

func TestEvaluate5TwoPair(t *testing.T) {
	hand := cards5("Ah", "Ad", "Ks", "Kh", "Qc")
	result := Evaluate5(hand)
	if result.Rank != TwoPair {
		t.Errorf("expected Two Pair, got %v", result.Rank)
	}
}

func TestEvaluate5OnePair(t *testing.T) {
	hand := cards5("Ah", "Ad", "Ks", "Qh", "Jc")
	result := Evaluate5(hand)
	if result.Rank != OnePair {
		t.Errorf("expected One Pair, got %v", result.Rank)
	}
}

func TestEvaluate5HighCard(t *testing.T) {
	hand := cards5("Ah", "Kd", "9s", "5h", "2c")
	result := Evaluate5(hand)
	if result.Rank != HighCard {
		t.Errorf("expected High Card, got %v", result.Rank)
	}
}

func TestHandComparison(t *testing.T) {
	// Royal flush > straight flush
	rf := Evaluate5(cards5("As", "Ks", "Qs", "Js", "Ts"))
	sf := Evaluate5(cards5("9h", "8h", "7h", "6h", "5h"))
	if rf.Score <= sf.Score {
		t.Error("Royal flush should beat straight flush")
	}

	// AA > KK (pair)
	aa := Evaluate5(cards5("Ah", "Ad", "Ks", "Qh", "Jc"))
	kk := Evaluate5(cards5("Kh", "Kd", "As", "Qh", "Jc"))
	if aa.Score <= kk.Score {
		t.Error("Pair of aces should beat pair of kings")
	}

	// Flush > straight
	fl := Evaluate5(cards5("Ah", "Kh", "9h", "5h", "2h"))
	st := Evaluate5(cards5("Ts", "9h", "8d", "7c", "6s"))
	if fl.Score <= st.Score {
		t.Error("Flush should beat straight")
	}
}

func TestBestFive7Cards(t *testing.T) {
	// 7 cards where best hand is a flush
	hand := cards("Ah", "Kh", "9h", "5h", "2h", "Td", "3c")
	result := BestFive(hand)
	if result.Rank != Flush {
		t.Errorf("expected Flush from 7 cards, got %v", result.Rank)
	}

	// 7 cards where best hand is a full house
	hand2 := cards("Ah", "Ad", "Ac", "Ks", "Kh", "2d", "3c")
	result2 := BestFive(hand2)
	if result2.Rank != FullHouse {
		t.Errorf("expected Full House from 7 cards, got %v", result2.Rank)
	}
}

func TestBestFiveFindsStrongest(t *testing.T) {
	// Community makes a straight, but hole cards give a flush
	hand := cards("Ah", "Qh", "Jh", "Th", "2h", "Kd", "9c")
	result := BestFive(hand)
	if result.Rank != Flush {
		t.Errorf("expected Flush (best 5 of 7), got %v", result.Rank)
	}
}
