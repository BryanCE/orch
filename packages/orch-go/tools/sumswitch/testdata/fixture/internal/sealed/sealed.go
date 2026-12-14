package sealed

// Shape is closed: it has an unexported method.
type Shape interface{ isShape() }

// Round is a closed variant of Shape and of Curved.
type Round struct{}

// Square is a variant of Shape.
type Square struct{}

// Triangle is a variant of Shape.
type Triangle struct{}

func (Round) isShape()    {}
func (*Square) isShape()  {}
func (Triangle) isShape() {}

// Curved is a narrower closed interface: only Round is curved.
type Curved interface {
	Shape
	isCurved()
}

func (Round) isCurved() {}

// Wrapper carries Shape along by embedding it and is not a variant.
type Wrapper struct{ Shape }

// Open has no unexported method, so a switch over it is not checked.
type Open interface{ Name() string }

func (Round) Name() string { return "round" }

func AllCases(s Shape) int {
	switch s.(type) {
	case Round:
		return 1
	case *Square:
		return 2
	case Triangle:
		return 3
	}
	return 0
}

func DefaultWithAll(s Shape) int {
	switch v := s.(type) {
	case Round, *Square:
		_ = v
		return 1
	case Triangle:
		return 2
	default:
		return 0
	}
}

func MissingTriangle(s Shape) int {
	switch s.(type) {
	case Round:
		return 1
	case *Square:
		return 2
	}
	return 0
}

func DefaultDoesNotExcuse(s Shape) int {
	switch s.(type) {
	case Round:
		return 1
	default:
		return 0
	}
}

func NestedCovers(s Shape) int {
	switch s.(type) {
	case Curved:
		return 1
	case *Square, Triangle:
		return 2
	}
	return 0
}

func OpenIgnored(o Open) int {
	switch o.(type) {
	case Round:
		return 1
	}
	return 0
}
