package main

import (
	"fmt"

	"github.com/gucio321/zero/pkg/app"
	"github.com/gucio321/zero/pkg/card"
	"github.com/gucio321/zero/pkg/game"
	"github.com/gucio321/zero/pkg/player"
)

func main() {
	g, err := game.New([]string{"Maciek", "Madzia", "Tata", "Mama"})
	if err != nil {
		panic(err)
	}

	g.PlayerActionCallback(func(p *player.Player, pool [game.PoolSize]*card.Card) (action game.Move, pass bool) {
		fmt.Println(p, pool)
		return game.Move{}, true
	})

	if err := g.Run(); err != nil {
		panic(err)
	}

	a := app.New()
	if err := a.Run(); err != nil {
		panic(err)
	}
}
