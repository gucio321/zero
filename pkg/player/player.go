package player

import "github.com/gucio321/zero/pkg/card"

const CardsPerPlayer = 9

type Player struct {
	Name string
	Hand [CardsPerPlayer]*card.Card
}
