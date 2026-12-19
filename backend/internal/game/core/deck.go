package core

// Suit : Represent one of the four standard playing card suits.
type Suit string

const (
	SuitSpades   Suit = "SPADES"
	SuitHearts   Suit = "HEARTS"
	SuitDiamonds Suit = "DIAMONDS"
	SuitClubs    Suit = "CLUBS"
)

// Card : Represent a single playing card with its suit and rank (2-14, where 14 is Ace).
type Card struct {
	Suit Suit   `json:"suit"`
	Rank int    `json:"rank"`
	Code string `json:"code"`
}

// NewStandardDeck : Create an ordered 52-card standard playing deck.
func NewStandardDeck() []Card {
	suits := []struct {
		suit   Suit
		symbol string
	}{
		{SuitSpades, "S"},
		{SuitHearts, "H"},
		{SuitDiamonds, "D"},
		{SuitClubs, "C"},
	}

	rankNames := map[int]string{
		2: "2", 3: "3", 4: "4", 5: "5", 6: "6", 7: "7", 8: "8", 9: "9", 10: "10",
		11: "J", 12: "Q", 13: "K", 14: "A",
	}

	deck := make([]Card, 0, 52)
	for _, s := range suits {
		for rank := 2; rank <= 14; rank++ {
			deck = append(deck, Card{
				Suit: s.suit,
				Rank: rank,
				Code: rankNames[rank] + s.symbol,
			})
		}
	}
	return deck
}

// ShuffleDeck : Shuffle a slice of cards deterministically using Fisher-Yates and provably fair seeds.
func ShuffleDeck(cards []Card, serverSeed, clientSeed string, nonce int64) []Card {
	shuffled := make([]Card, len(cards))
	copy(shuffled, cards)

	step := 0
	for i := len(shuffled) - 1; i > 0; i-- {
		j := ComputeRandomInt(serverSeed, clientSeed, nonce, step, i+1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		step++
	}
	return shuffled
}
