package card

import "fmt"

type Value int

const (
	Min Value = 1
	Max Value = 8
)

func (v Value) String() string {
	return fmt.Sprintf("%d", v)
}
