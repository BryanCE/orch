package tui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Key is one key press a prompt reads. Name is the key's name when it has one: return, escape, up,
// down, left, right, backspace, delete, home, end, pageup, pagedown, insert, tab, shift+tab, space,
// or ctrl and a letter, such as ctrl+c, ctrl+d or ctrl+u. A key that types text has no name and
// carries it in Char; space has both.
type Key struct {
	Name string
	Char string
}

// Terminal is the screen and the keyboard a prompt runs on, which the TypeScript reads from
// process.stdout and process.stdin through @clack/core. Columns and Rows are the size of the
// screen, DefaultColumns and DefaultRows when it has none. ReadKey blocks for the next key and
// returns io.EOF when the input ends.
type Terminal interface {
	Columns() int
	Rows() int
	Write(text string)
	ReadKey() (Key, error)
	// Plain runs run with the keyboard in the mode it had before the terminal was opened, for a
	// program that reads it as a plain terminal, and puts the terminal's own mode back after.
	Plain(run func() error) error
}

// DefaultColumns and DefaultRows are the size @clack/core assumes for a screen that reports none.
const (
	DefaultColumns = 80
	DefaultRows    = 20
)

// The bytes a terminal sends for the keys that have no text.
const (
	keyEscape    = 0x1b
	keyDelete    = 0x7f
	keyBackspace = 0x08
	keyTab       = '\t'
	keyLineFeed  = '\n'
	keyReturn    = '\r'
	keyCtrlA     = 0x01
	keyCtrlZ     = 0x1a
	firstText    = 0x20
	lastC1       = 0x9f
)

// longestSequence bounds how many bytes an escape sequence is read for before it is dropped.
const longestSequence = 32

// OpenTerminal is the terminal on os.Stdin and os.Stdout, with stdin in raw mode so each key arrives
// as it is pressed. The returned func puts the terminal back as it was.
func OpenTerminal() (*ConsoleTerminal, func() error, error) {
	restore, err := SetRawMode(os.Stdin)
	if err != nil {
		return nil, func() error { return nil }, err
	}
	terminal := &ConsoleTerminal{in: bufio.NewReader(os.Stdin), out: os.Stdout, restore: restore}
	return terminal, func() error { return errors.Join(terminal.restore(), terminal.written) }, nil
}

// ConsoleTerminal reads keys from a raw-mode input and writes to the screen.
type ConsoleTerminal struct {
	in  *bufio.Reader
	out *os.File
	// restore puts the keyboard back in the mode it had before the terminal took it.
	restore func() error
	// written is the first write to the screen that failed. Closing the terminal returns it.
	written error
}

func (c *ConsoleTerminal) size() (int, int) {
	cols, rows, err := TerminalSize(c.out)
	if err != nil || cols <= 0 || rows <= 0 {
		return DefaultColumns, DefaultRows
	}
	return cols, rows
}

func (c *ConsoleTerminal) Columns() int {
	cols, _ := c.size()
	return cols
}

func (c *ConsoleTerminal) Rows() int {
	_, rows := c.size()
	return rows
}

// Write writes text to the screen. The first failed write is kept, and closing the terminal returns it.
func (c *ConsoleTerminal) Write(text string) {
	if _, err := io.WriteString(c.out, text); err != nil && c.written == nil {
		c.written = fmt.Errorf("write to terminal: %w", err)
	}
}

func (c *ConsoleTerminal) ReadKey() (Key, error) { return readKey(c.in) }

func (c *ConsoleTerminal) Plain(run func() error) error {
	if err := c.restore(); err != nil {
		return err
	}
	c.restore = func() error { return nil }
	err := run()
	restore, rawErr := SetRawMode(os.Stdin)
	if rawErr != nil {
		return rawErr
	}
	c.restore = restore
	return err
}

// readKey decodes the next key from raw terminal input, skipping bytes that make no key.
func readKey(reader *bufio.Reader) (Key, error) {
	for {
		r, size, err := reader.ReadRune()
		if err != nil {
			return Key{}, err
		}
		if r == utf8.RuneError && size <= 1 {
			continue
		}
		key, ok, err := decodeKey(reader, r)
		if err != nil {
			return Key{}, err
		}
		if ok {
			return key, nil
		}
	}
}

// decodeKey is the key r starts, reading the rest of an escape sequence from reader.
func decodeKey(reader *bufio.Reader, r rune) (Key, bool, error) {
	if r == keyEscape {
		return escapeKey(reader)
	}
	if key, ok := controlKey(r); ok {
		return key, true, nil
	}
	if r < firstText || (r >= keyDelete && r <= lastC1) {
		return Key{}, false, nil
	}
	return Key{Char: string(r)}, true, nil
}

// controlKey is the named key a rune other than escape stands for: return, tab, backspace, space or
// a control letter. ok is false for every other rune.
func controlKey(r rune) (key Key, ok bool) {
	switch {
	case r == keyReturn || r == keyLineFeed:
		return Key{Name: "return"}, true
	case r == keyTab:
		return Key{Name: "tab"}, true
	case r == keyDelete || r == keyBackspace:
		return Key{Name: "backspace"}, true
	case r == ' ':
		return Key{Name: "space", Char: " "}, true
	case r >= keyCtrlA && r <= keyCtrlZ:
		return Key{Name: "ctrl+" + string(rune('a'+r-keyCtrlA))}, true
	}
	return Key{}, false
}

// escapeKey is the key an escape byte starts: escape alone, or the key a CSI or SS3 sequence names.
// A sequence arrives in one read, so an escape with nothing buffered behind it is the escape key.
func escapeKey(reader *bufio.Reader) (Key, bool, error) {
	if reader.Buffered() == 0 {
		return Key{Name: "escape"}, true, nil
	}
	next, err := reader.ReadByte()
	if err != nil {
		return Key{Name: "escape"}, true, nil
	}
	switch next {
	case '[':
		key, ok := csiKey(reader)
		return key, ok, nil
	case 'O':
		key, ok := ss3Key(reader)
		return key, ok, nil
	}
	if err := reader.UnreadByte(); err != nil {
		return Key{}, false, fmt.Errorf("restore byte after escape: %w", err)
	}
	return Key{Name: "escape"}, true, nil
}

// csiKey reads a control sequence to its final byte and names the key it stands for.
func csiKey(reader *bufio.Reader) (Key, bool) {
	var params strings.Builder
	for range longestSequence {
		b, err := reader.ReadByte()
		if err != nil {
			return Key{}, false
		}
		if b >= 0x40 && b <= 0x7e {
			return csiName(params.String(), b)
		}
		params.WriteByte(b)
	}
	return Key{}, false
}

// csiName is the key a control sequence with these parameters and this final byte stands for.
func csiName(params string, final byte) (Key, bool) {
	switch final {
	case 'A':
		return Key{Name: "up"}, true
	case 'B':
		return Key{Name: "down"}, true
	case 'C':
		return Key{Name: "right"}, true
	case 'D':
		return Key{Name: "left"}, true
	case 'H':
		return Key{Name: "home"}, true
	case 'F':
		return Key{Name: "end"}, true
	case 'Z':
		return Key{Name: "shift+tab"}, true
	case '~':
		return tildeName(params)
	}
	return Key{}, false
}

// tildeName is the key a CSI sequence ending in ~ with these parameters stands for.
func tildeName(params string) (Key, bool) {
	first, _, _ := strings.Cut(params, ";")
	number, err := strconv.Atoi(first)
	if err != nil {
		return Key{}, false
	}
	name := tildeKey(number)
	if name == "" {
		return Key{}, false
	}
	return Key{Name: name}, true
}

// tildeKey names the key a CSI sequence ending in ~ stands for, by its first parameter.
func tildeKey(number int) string {
	switch number {
	case 1, 7:
		return "home"
	case 2:
		return "insert"
	case 3:
		return "delete"
	case 4, 8:
		return "end"
	case 5:
		return "pageup"
	case 6:
		return "pagedown"
	}
	return ""
}

// ss3Key names the key a single-shift sequence stands for, as terminals in application mode send them.
func ss3Key(reader *bufio.Reader) (Key, bool) {
	b, err := reader.ReadByte()
	if err != nil {
		return Key{}, false
	}
	return csiName("", b)
}
