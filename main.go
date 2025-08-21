package main

import "github.com/gucio321/zero/pkg/game"

func main() {
	g, err := game.New([]string{"Maciek", "Madzia", "Tata", "Mama"})
	if err != nil {
		panic(err)
	}

	g.Run()
}
