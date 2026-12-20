package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	switch {
		case card == "ace":
			return 11
		case card == "two":
			return 2
		case card == "three":
			return 3
		case card == "four":
			return 4
		case card == "five":
			return 5
		case card == "six":
			return 6
		case card == "seven":
			return 7
		case card == "eight":
			return 8
		case card == "nine":
			return 9
		case card == "ten":
			return 10
		case card == "jack":
			return 10
		case card == "queen":
			return 10
		case card == "king":
			return 10
		default:
			return 0
	}
	// panic("Please implement the ParseCard function")
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	sCard := ParseCard(card1)
	fCard := ParseCard(card2)

	dealer := ParseCard(dealerCard)

	pScore := fCard + sCard

	switch{
		case pScore == 22:
			return "P"
			
		case pScore == 21 :
			if dealer != 11 && dealer != 10 {
				return "W"
			}	else {
				return "S"
			}
			
		case pScore >= 17 && pScore <= 20 :
			return "S"
			
		case pScore >= 12 && pScore <= 16:
			if dealer < 7 {
				return "S"
			}	else {
				return "H"
			}
		case pScore <= 11:
			return "H"
			
		default:
			return "" 
	}
	// panic("Please implement the FirstTurn function")
}
