package card

const Zero = 5

type Card struct {
	Color Color
	Value Value
}

func Deck() []Card {
	var deck []Card
	for color := Red; color <= Pink; color++ {
		for value := Min; value <= Max; value++ {
			deck = append(deck, Card{Color: color, Value: value})
		}
	}

	return deck
}

func (c Card) String() string {
	return c.Color.String() + " " + c.Value.String()
}
