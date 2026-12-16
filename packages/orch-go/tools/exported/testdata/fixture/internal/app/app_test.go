package app

import (
	"testing"

	"example.test/fixture/internal/lib"
	"example.test/fixture/internal/support"
)

func TestRun(t *testing.T) {
	if lib.TestOnlyFunc() == 0 || Run() == 0 {
		t.Fatal("zero")
	}
}

func TestFixture(t *testing.T) {
	if support.Fixture() == 0 {
		t.Fatal("zero")
	}
}
