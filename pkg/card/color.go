package card

//go:generate stringer -type=Color -linecomment

type Color byte

const (
	Red    Color = iota // czerwone
	Green               // zielone
	Blue                // niebieskie
	Yellow              // żółte
	Brown               // brązowe
	Gray                // szare
	Pink                // różowe
)
