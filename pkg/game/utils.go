package game

import (
	"fmt"
	"time"

	"golang.org/x/exp/rand"
)

// RandomUniqueShuffle returns N distinct integers from 0..X inclusive.
// Returns error if N > X+1.
func RandomUniqueShuffle(X, N int) ([]int, error) {
	if X < 0 {
		return nil, fmt.Errorf("X must be >= 0")
	}
	if N < 0 || N > X+1 {
		return nil, fmt.Errorf("N must be between 0 and X+1")
	}
	if N == 0 {
		return []int{}, nil
	}

	// create array 0..X
	arr := make([]int, X+1)
	for i := 0; i <= X; i++ {
		arr[i] = i
	}

	// shuffle
	rand.Seed(uint64(time.Now().UnixNano()))
	rand.Shuffle(len(arr), func(i, j int) { arr[i], arr[j] = arr[j], arr[i] })

	// take first N
	out := make([]int, N)
	copy(out, arr[:N])
	return out, nil
}
