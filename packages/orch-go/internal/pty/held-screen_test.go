package pty

import (
	"strings"
	"testing"
)

func TestHeldScreenKeepsItsSize(t *testing.T) {
	screen := HeldScreens(20, 3, 10)
	defer screen.Dispose()
	if screen.Cols() != 20 || screen.Rows() != 3 {
		t.Fatalf("size = %dx%d, want 20x3", screen.Cols(), screen.Rows())
	}
	screen.Resize(30, 5)
	if screen.Cols() != 30 || screen.Rows() != 5 {
		t.Fatalf("size after resize = %dx%d, want 30x5", screen.Cols(), screen.Rows())
	}
}

func TestHeldScreenLastLinesReadsTheScreen(t *testing.T) {
	screen := HeldScreens(20, 3, 10)
	defer screen.Dispose()
	screen.Write("hello   \r\nworld")
	if got := screen.LastLines(3); got != "hello\nworld\n" {
		t.Fatalf("last lines = %q", got)
	}
	if got := screen.LastLines(2); got != "world\n" {
		t.Fatalf("last two lines = %q", got)
	}
}

func TestHeldScreenLastLinesReachesIntoScrollback(t *testing.T) {
	screen := HeldScreens(20, 2, 10)
	defer screen.Dispose()
	screen.Write("one\r\ntwo\r\nthree\r\nfour")
	if got := screen.LastLines(10); got != "one\ntwo\nthree\nfour" {
		t.Fatalf("last lines = %q", got)
	}
}

func TestHeldScreenSerializeRedrawsOnAnotherScreen(t *testing.T) {
	screen := HeldScreens(20, 2, 10)
	defer screen.Dispose()
	screen.Write("one\r\ntwo\r\nthree\r\n\x1b[1mfour\x1b[0m")
	copyOf := HeldScreens(20, 2, 10)
	defer copyOf.Dispose()
	copyOf.Write(screen.Serialize(10))
	if got, want := copyOf.LastLines(10), screen.LastLines(10); got != want {
		t.Fatalf("redrawn = %q, want %q", got, want)
	}
	if limited := screen.Serialize(0); strings.Contains(limited, "one") {
		t.Fatalf("serialize with no scrollback kept history: %q", limited)
	}
}

func TestHeldScreenAnswersNoQuery(t *testing.T) {
	screen := HeldScreens(20, 2, 10)
	defer screen.Dispose()
	// A cursor position query: the emulator's answer is dropped, and the write returns.
	screen.Write("\x1b[6n")
	screen.Write("after")
	if got := screen.LastLines(2); got != "after\n" {
		t.Fatalf("last lines = %q", got)
	}
}
