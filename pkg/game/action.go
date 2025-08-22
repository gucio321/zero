package game

import (
	"github.com/gucio321/zero/pkg/card"
	"github.com/gucio321/zero/pkg/player"
)

// PlayerActionCallback called by the Game when it needs player input.
// If pass is true, move is ignored.
// Move should be changed for valid values, because the game will return an error otherwise.
type PlayerActionCallback func(currentPlayer *player.Player, pool [PoolSize]*card.Card) (move Move, pass bool)

type Move struct {
	PlayerCardIdx int
	PoolCardIdx   int
}
