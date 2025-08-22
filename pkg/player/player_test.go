package player

import (
	"testing"

	"github.com/gucio321/zero/pkg/card"
	"github.com/stretchr/testify/assert"
)

func Test_HasZero(t *testing.T) {
	cases := []struct {
		name     string
		player   Player
		expected bool
	}{
		{"no zero", Player{
			Hand: [CardsPerPlayer]*card.Card{
				{0, 1},
				{1, 2},
				{2, 3},
				{3, 4},
				{4, 5},
				{5, 6},
				{6, 7},
				{6, 8},
				{2, 8},
			},
		}, false},
		{"zero", Player{
			Hand: [CardsPerPlayer]*card.Card{
				{0, 1},
				{0, 2},
				{0, 3},
				{0, 4},
				{0, 5},
				{1, 5},
				{2, 5},
				{3, 5},
				{4, 5},
			},
		}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.player.HasZero()
			assert.Equal(t, tc.expected, result, "Expected HasZero to return %v, got %v", tc.expected, result)
		})
	}
}
