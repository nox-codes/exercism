package blackjack

var cardMap = map[string]int{
	"ace":   11,
	"king":  10,
	"queen": 10,
	"jack":  10,
	"ten":   10,
	"nine":  9,
	"eight": 8,
	"seven": 7,
	"six":   6,
	"five":  5,
	"four":  4,
	"three": 3,
	"two":   2,
}

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	return cardMap[card]
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	dealer := ParseCard(dealerCard)
	playerScore := ParseCard(card1) + ParseCard(card2)

	switch {
	case playerScore <= 11:
		return "H"
	case playerScore <= 16:
		if dealer < 7 {
			return "S"
		}
		return "H"
	case playerScore <= 20:
		return "S"
	case playerScore == 21:
		if dealer != 11 && dealer != 10 {
			return "W"
		}
		return "S"
	default:
		return "P"
	}
}