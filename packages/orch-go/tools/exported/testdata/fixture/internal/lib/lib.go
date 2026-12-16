package lib

func UsedFunc() int { return 1 }

func TestOnlyFunc() int { return 2 }

func UnusedFunc() int { return 3 }

type Shape interface{ Area() int }

type Square struct {
	Side int `json:"side"`
	Raw  int
}

func (Square) Area() int { return 4 }

func (Square) Hidden() int { return 5 }

func Measure(shape Shape) int { return shape.Area() }

type source[T any] interface{ Value() T }

func Collect[T any](from source[T]) T { return from.Value() }
