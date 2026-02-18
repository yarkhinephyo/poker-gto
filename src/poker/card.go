package poker

import (
	"fmt"
	"math/rand"
	"strings"
)

// Rank represents a card rank (2-Ace).
type Rank uint8

const (
	Two   Rank = 2
	Three Rank = 3
	Four  Rank = 4
	Five  Rank = 5
	Six   Rank = 6
	Seven Rank = 7
	Eight Rank = 8
	Nine  Rank = 9
	Ten   Rank = 10
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
	Ace   Rank = 14
)

var rankNames = map[Rank]string{
	Two: "2", Three: "3", Four: "4", Five: "5", Six: "6",
	Seven: "7", Eight: "8", Nine: "9", Ten: "T", Jack: "J",
	Queen: "Q", King: "K", Ace: "A",
}

var rankFromChar = map[byte]Rank{
	'2': Two, '3': Three, '4': Four, '5': Five, '6': Six,
	'7': Seven, '8': Eight, '9': Nine, 'T': Ten, 'J': Jack,
	'Q': Queen, 'K': King, 'A': Ace,
}

// AllRanks in descending order (Ace first).
var AllRanks = []Rank{Ace, King, Queen, Jack, Ten, Nine, Eight, Seven, Six, Five, Four, Three, Two}

func (r Rank) String() string {
	if s, ok := rankNames[r]; ok {
		return s
	}
	return "?"
}

// Suit represents a card suit.
type Suit uint8

const (
	Clubs    Suit = 0
	Diamonds Suit = 1
	Hearts   Suit = 2
	Spades   Suit = 3
)

var suitSymbols = map[Suit]string{
	Clubs: "c", Diamonds: "d", Hearts: "h", Spades: "s",
}

var suitFromChar = map[byte]Suit{
	'c': Clubs, 'd': Diamonds, 'h': Hearts, 's': Spades,
}

func (s Suit) String() string {
	if sym, ok := suitSymbols[s]; ok {
		return sym
	}
	return "?"
}

// Card represents a single playing card.
type Card struct {
	Rank Rank
	Suit Suit
}

func NewCard(rank Rank, suit Suit) Card {
	return Card{Rank: rank, Suit: suit}
}

func (c Card) String() string {
	return c.Rank.String() + c.Suit.String()
}

// ParseCard parses a card from a string like "Ah", "Td", "2c".
func ParseCard(s string) (Card, error) {
	s = strings.TrimSpace(s)
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card string: %q", s)
	}
	rank, ok := rankFromChar[s[0]]
	if !ok {
		return Card{}, fmt.Errorf("invalid rank: %c", s[0])
	}
	suit, ok := suitFromChar[s[1]]
	if !ok {
		return Card{}, fmt.Errorf("invalid suit: %c", s[1])
	}
	return NewCard(rank, suit), nil
}

// Index returns a unique 0-51 index for the card.
func (c Card) Index() int {
	return int(c.Rank-2)*4 + int(c.Suit)
}

// CardFromIndex creates a card from a 0-51 index.
func CardFromIndex(i int) Card {
	return Card{Rank: Rank(i/4 + 2), Suit: Suit(i % 4)}
}

// Deck represents a standard 52-card deck.
type Deck struct {
	cards []Card
	pos   int
}

// NewDeck creates a fresh, ordered 52-card deck.
func NewDeck() *Deck {
	cards := make([]Card, 52)
	for i := 0; i < 52; i++ {
		cards[i] = CardFromIndex(i)
	}
	return &Deck{cards: cards, pos: 0}
}

// Shuffle randomizes the deck using the provided random source.
func (d *Deck) Shuffle(rng *rand.Rand) {
	d.pos = 0
	for i := len(d.cards) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	}
}

// Remove removes specific cards from the deck (for dealing known cards).
func (d *Deck) Remove(cards ...Card) {
	removed := make(map[int]bool)
	for _, c := range cards {
		removed[c.Index()] = true
	}
	filtered := d.cards[:0]
	for _, c := range d.cards {
		if !removed[c.Index()] {
			filtered = append(filtered, c)
		}
	}
	d.cards = filtered
	d.pos = 0
}

// Deal returns the next card from the deck.
func (d *Deck) Deal() (Card, error) {
	if d.pos >= len(d.cards) {
		return Card{}, fmt.Errorf("deck is empty")
	}
	c := d.cards[d.pos]
	d.pos++
	return c, nil
}

// DealN returns the next n cards from the deck.
func (d *Deck) DealN(n int) ([]Card, error) {
	if d.pos+n > len(d.cards) {
		return nil, fmt.Errorf("not enough cards in deck: need %d, have %d", n, len(d.cards)-d.pos)
	}
	cards := make([]Card, n)
	copy(cards, d.cards[d.pos:d.pos+n])
	d.pos += n
	return cards, nil
}

// Remaining returns how many cards are left to deal.
func (d *Deck) Remaining() int {
	return len(d.cards) - d.pos
}
