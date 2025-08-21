package game

import (
	"errors"
	"fmt"

	"github.com/gucio321/zero/pkg/card"
	"github.com/gucio321/zero/pkg/player"
)

const (
	MinPlayers  = 3
	MaxPlayers  = 6
	PoolSize    = 5
	NumOfPasses = 2
)

var ErrInvalidPlayersCount = errors.New(fmt.Sprintf("invalid players count, must be between %d and %d", MinPlayers, MaxPlayers))

type Game struct {
	// filled by New()
	deck    []card.Card
	players []player.Player

	// filled by Handle()
	Pool [PoolSize]*card.Card

	// used during the turn. reset after
	currentPlayer int
	pass          int
	passPlayer    *player.Player // player who passed the final pass.
}

func New(playerNames []string) (*Game, error) {
	playersCount := len(playerNames)

	if playersCount < MinPlayers || playersCount > MaxPlayers {
		return nil, ErrInvalidPlayersCount
	}

	result := &Game{
		deck:    card.Deck(),
		players: make([]player.Player, playersCount),
	}

	for i, name := range playerNames {
		result.players[i].Name = name
	}

	return result, nil
}

func (g *Game) Run() {
	numberOfTurns := len(g.players)
	for turn := 1; turn <= numberOfTurns; turn++ {
		g.pass = 0
		if err := g.Shuffle(); err != nil {
			fmt.Println("Error during shuffle:", err)
			return
		}
		for {
			currentPlayer := g.players[g.currentPlayer]
			fmt.Printf(`Runda %d
Karty Na Stole:
%s%d Pass

Ruch Gracza %s:
%s`, turn, func() string {
				var result string
				for i := 1; i <= PoolSize; i++ {
					result += fmt.Sprintf("%d: %s\n", i, g.Pool[i-1].String())
				}

				return result
			}(), PoolSize+1,
				currentPlayer.Name,
				func() string {
					result := ""
					for i, c := range currentPlayer.Hand {
						result += fmt.Sprintf("%d: %s\n", i+1, c.String())
					}

					return result
				}(),
			)
			break
		}
	}
}

func (g *Game) Shuffle() error {
	numberOfCards := len(g.players)*player.CardsPerPlayer + PoolSize
	shuffleDeck, err := RandomUniqueShuffle(len(g.deck)-1, numberOfCards)
	if err != nil {
		return fmt.Errorf("failed to shuffle correctly: %w", err)
	}

	idx := 0
	for p := range g.players {
		for i := 0; i < player.CardsPerPlayer; i++ {
			cardIdx := shuffleDeck[idx]
			g.players[p].Hand[i] = &g.deck[cardIdx]
			idx++
		}
	}

	for i := 0; i < PoolSize; i++ {
		cardIdx := shuffleDeck[idx]
		g.Pool[i] = &g.deck[cardIdx]
		idx++
	}

	return nil
}
