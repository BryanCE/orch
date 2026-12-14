package app

import "example.test/fixture/internal/lib"

func Run() int {
	square := lib.Square{}
	var shape lib.Shape = square
	return lib.UsedFunc() + lib.Measure(shape)
}
