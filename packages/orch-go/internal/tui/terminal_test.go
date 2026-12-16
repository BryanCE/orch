package tui

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func keysOf(t *testing.T, input string) []Key {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(input))
	keys := []Key{}
	for {
		key, err := readKey(reader)
		if errors.Is(err, io.EOF) {
			return keys
		}
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key)
	}
}

func TestReadKeyDecodesTerminalInput(t *testing.T) {
	cases := []struct {
		input string
		want  []Key
	}{
		{"aé", []Key{{Char: "a"}, {Char: "é"}}},
		{" ", []Key{{Name: "space", Char: " "}}},
		{"\r\n", []Key{{Name: "return"}, {Name: "return"}}},
		{"\t\x7f\x08", []Key{{Name: "tab"}, {Name: "backspace"}, {Name: "backspace"}}},
		{"\x03\x04\x15", []Key{{Name: "ctrl+c"}, {Name: "ctrl+d"}, {Name: "ctrl+u"}}},
		{"\x1b[A\x1b[B\x1b[C\x1b[D", []Key{{Name: "up"}, {Name: "down"}, {Name: "right"}, {Name: "left"}}},
		{"\x1b[H\x1b[F\x1b[1~\x1b[4~", []Key{{Name: "home"}, {Name: "end"}, {Name: "home"}, {Name: "end"}}},
		{"\x1b[3~\x1b[5~\x1b[6~\x1b[Z", []Key{{Name: "delete"}, {Name: "pageup"}, {Name: "pagedown"}, {Name: "shift+tab"}}},
		{"\x1bOA\x1bOH", []Key{{Name: "up"}, {Name: "home"}}},
		{"\x1b[1;5A", []Key{{Name: "up"}}},
		{"\x1b", []Key{{Name: "escape"}}},
		{"\x1bx", []Key{{Name: "escape"}, {Char: "x"}}},
		{"\x1b[99~z\x00", []Key{{Char: "z"}}},
	}
	for _, c := range cases {
		got := keysOf(t, c.input)
		if len(got) != len(c.want) {
			t.Fatalf("%q = %v, want %v", c.input, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%q = %v, want %v", c.input, got, c.want)
			}
		}
	}
}

func TestOpenTerminalNeedsATerminal(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "stdin"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()
	previous := os.Stdin
	os.Stdin = file
	defer func() { os.Stdin = previous }()
	terminal, restore, err := OpenTerminal()
	if err == nil || terminal != nil {
		t.Fatalf("OpenTerminal on a plain file = %v, %v", terminal, err)
	}
	if err := restore(); err != nil {
		t.Fatal(err)
	}
}
