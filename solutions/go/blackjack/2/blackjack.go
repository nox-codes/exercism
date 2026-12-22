package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	switch card {
		case "ace":
			return 11
		case "two":
			return 2
		case "three":
			return 3
		case "four":
			return 4
		case "five":
			return 5
		case "six":
			return 6
		case "seven":
			return 7
		case "eight":
			return 8
		case "nine":
			return 9
		case "ten", "queen", "king", "jack":
			return 10
		default:
			return 0
	}
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1, card2, dealerCard string) string {
	sCard := ParseCard(card1)
	fCard := ParseCard(card2)
	dealer := ParseCard(dealerCard)
	pScore := fCard + sCard

	switch{
		case pScore <= 11:
			return "H"
		case pScore <= 16:
			if dealer < 7 {
				return "S"
			}
			return "H"			
		case pScore <= 20 :
			return "S"
		case pScore == 21 :
			if dealer != 11 && dealer != 10 {
				return "W"
			}
			return "S"
		case pScore == 22:
			return "P"
		default:
			return "" 
	}
}
