package kinds

// Color is closed: two constants of it.
type Color string

const (
	Red   Color = "red"
	Green Color = "green"
	Blue  Color = "blue"
	// Scarlet is another name for Red.
	Scarlet = Red
)

// Lone has one constant, so it is open.
type Lone int

const OnlyOne Lone = 1

// Level is a closed integer kind.
type Level int

const (
	Low Level = iota
	High
)

func AllNamed(c Color) int {
	switch c {
	case Red:
		return 1
	case Green, Blue:
		return 2
	}
	return 0
}

func AliasCounts(c Color) int {
	switch c {
	case Scarlet, Green:
		return 1
	case Blue:
		return 2
	}
	return 0
}

func MissingBlue(c Color) int {
	switch c {
	case Red:
		return 1
	case Green:
		return 2
	}
	return 0
}

func DefaultDoesNotExcuse(l Level) int {
	switch l {
	case Low:
		return 1
	default:
		return 0
	}
}

func LoneIgnored(l Lone) int {
	switch l {
	case OnlyOne:
		return 1
	}
	return 0
}

func TaglessIgnored(c Color) int {
	switch {
	case c == Red:
		return 1
	}
	return 0
}
