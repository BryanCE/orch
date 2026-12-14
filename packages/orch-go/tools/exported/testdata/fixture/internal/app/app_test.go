package app

import (
	"testing"

	"example.test/fixture/internal/lib"
)

func TestRun(t *testing.T) {
	if lib.TestOnlyFunc() == 0 || Run() == 0 {
		t.Fatal("zero")
	}
}
