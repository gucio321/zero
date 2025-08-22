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

var (
	ErrInvalidPlayersCount = errors.New(fmt.Sprintf("invalid players count, must be between %d and %d", MinPlayers, MaxPlayers))
	ErrCallbackNotSet      = errors.New("a callback is not configured, please set it.")
)

type Game struct {
	// filled by New()
	deck    []card.Card
	players []player.Player

	// filled by Handle()
	Pool [PoolSize]*card.Card

	// used during the turn. reset after
	currentPlayerIdx int
	passCount        int
	passPlayerIdx    int // player who passed the final pass.

	// callbacks
	playerActionCb PlayerActionCallback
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

func (g *Game) PlayerActionCallback(cb PlayerActionCallback) {
	g.playerActionCb = cb
}

func (g *Game) Run() error {
	if err := g.Validate(); err != nil {
		return fmt.Errorf("game is not valid (ready to start): check if all callbacks are set: %w", err)
	}

	numberOfTurns := len(g.players)
	for turn := 0; turn < numberOfTurns; turn++ {
		g.passCount = 0
		if err := g.Shuffle(); err != nil {
			return err
		}
		g.currentPlayerIdx = turn
		for {
			currentPlayer := g.players[g.currentPlayerIdx]

			move, pass := g.playerActionCb(&currentPlayer, g.Pool)
			if pass {
				g.passCount++
				g.passPlayerIdx = g.currentPlayerIdx
			}

			fmt.Println(move)

			g.currentPlayerIdx++
			if g.currentPlayerIdx >= len(g.players) {
				g.currentPlayerIdx = 0
			}

			break
		}
	}

	return nil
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

func (g *Game) Validate() error {
	if g.playerActionCb == nil {
		return fmt.Errorf("player action callback is not set: %w", ErrCallbackNotSet)
	}

	return nil
}
