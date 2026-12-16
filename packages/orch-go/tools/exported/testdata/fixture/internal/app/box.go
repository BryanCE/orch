package app

import "example.test/fixture/internal/lib"

type box struct{}

func (box) Value() int { return 6 }

func Unbox() int { return lib.Collect[int](box{}) }
