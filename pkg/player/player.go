package player

import "github.com/gucio321/zero/pkg/card"

const CardsPerPlayer = 9

type Player struct {
	Name string
	Hand [CardsPerPlayer]*card.Card
}

func (p *Player) HasZero() bool {
	color, value := make(map[card.Color]int), make(map[card.Value]int)
	for _, c := range p.Hand {
		color[c.Color]++
		value[c.Value]++
	}

	for _, count := range color {
		if count >= card.Zero {
			for _, count := range value {
				if count >= card.Zero {
					return true
				}
			}
		}
	}

	return false
}
