package poker

import (
	"math/rand"
	"testing"
)

func TestCardString(t *testing.T) {
	tests := []struct {
		card Card
		want string
	}{
		{NewCard(Ace, Spades), "As"},
		{NewCard(King, Hearts), "Kh"},
		{NewCard(Ten, Diamonds), "Td"},
		{NewCard(Two, Clubs), "2c"},
	}
	for _, tt := range tests {
		if got := tt.card.String(); got != tt.want {
			t.Errorf("Card.String() = %q, want %q", got, tt.want)
		}
	}
}

func TestParseCard(t *testing.T) {
	tests := []struct {
		input string
		want  Card
	}{
		{"As", NewCard(Ace, Spades)},
		{"Kh", NewCard(King, Hearts)},
		{"Td", NewCard(Ten, Diamonds)},
		{"2c", NewCard(Two, Clubs)},
	}
	for _, tt := range tests {
		got, err := ParseCard(tt.input)
		if err != nil {
			t.Errorf("ParseCard(%q) error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseCard(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseCardErrors(t *testing.T) {
	badInputs := []string{"", "A", "Ax", "1s", "hello"}
	for _, s := range badInputs {
		if _, err := ParseCard(s); err == nil {
			t.Errorf("ParseCard(%q) should return error", s)
		}
	}
}

func TestCardIndex(t *testing.T) {
	// Every card should have a unique index 0-51
	seen := make(map[int]bool)
	for i := 0; i < 52; i++ {
		c := CardFromIndex(i)
		idx := c.Index()
		if idx != i {
			t.Errorf("CardFromIndex(%d).Index() = %d", i, idx)
		}
		if seen[idx] {
			t.Errorf("duplicate index %d", idx)
		}
		seen[idx] = true
	}
}

func TestDeckDealAll(t *testing.T) {
	d := NewDeck()
	d.Shuffle(rand.New(rand.NewSource(42)))

	seen := make(map[int]bool)
	for i := 0; i < 52; i++ {
		c, err := d.Deal()
		if err != nil {
			t.Fatalf("Deal() error on card %d: %v", i, err)
		}
		if seen[c.Index()] {
			t.Fatalf("duplicate card dealt: %v", c)
		}
		seen[c.Index()] = true
	}
	if _, err := d.Deal(); err == nil {
		t.Error("Deal() should error on empty deck")
	}
}

func TestDeckRemove(t *testing.T) {
	d := NewDeck()
	d.Remove(NewCard(Ace, Spades), NewCard(King, Hearts))
	if d.Remaining() != 50 {
		t.Errorf("Remaining() = %d, want 50", d.Remaining())
	}
}
