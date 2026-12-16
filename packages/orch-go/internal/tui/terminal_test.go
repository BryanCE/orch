package tui_test

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
)

func keysOf(t *testing.T, input string) []tui.Key {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(input))
	keys := []tui.Key{}
	for {
		key, err := tui.ReadKey(reader)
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
		want  []tui.Key
	}{
		{"aé", []tui.Key{{Char: "a"}, {Char: "é"}}},
		{" ", []tui.Key{{Name: "space", Char: " "}}},
		{"\r\n", []tui.Key{{Name: "return"}, {Name: "return"}}},
		{"\t\x7f\x08", []tui.Key{{Name: "tab"}, {Name: "backspace"}, {Name: "backspace"}}},
		{"\x03\x04\x15", []tui.Key{{Name: "ctrl+c"}, {Name: "ctrl+d"}, {Name: "ctrl+u"}}},
		{"\x1b[A\x1b[B\x1b[C\x1b[D", []tui.Key{{Name: "up"}, {Name: "down"}, {Name: "right"}, {Name: "left"}}},
		{"\x1b[H\x1b[F\x1b[1~\x1b[4~", []tui.Key{{Name: "home"}, {Name: "end"}, {Name: "home"}, {Name: "end"}}},
		{"\x1b[3~\x1b[5~\x1b[6~\x1b[Z", []tui.Key{{Name: "delete"}, {Name: "pageup"}, {Name: "pagedown"}, {Name: "shift+tab"}}},
		{"\x1bOA\x1bOH", []tui.Key{{Name: "up"}, {Name: "home"}}},
		{"\x1b[1;5A", []tui.Key{{Name: "up"}}},
		{"\x1b", []tui.Key{{Name: "escape"}}},
		{"\x1bx", []tui.Key{{Name: "escape"}, {Char: "x"}}},
		{"\x1b[99~z\x00", []tui.Key{{Char: "z"}}},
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
	terminal, restore, err := tui.OpenTerminal()
	if err == nil || terminal != nil {
		t.Fatalf("OpenTerminal on a plain file = %v, %v", terminal, err)
	}
	if err := restore(); err != nil {
		t.Fatal(err)
	}
}
