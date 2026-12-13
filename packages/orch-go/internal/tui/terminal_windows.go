package tui

import (
	"errors"
	"os"
)

// ErrWindowsTerminal is what the terminal calls return on Windows, which orch does not drive yet.
var ErrWindowsTerminal = errors.New("raw terminal input is not supported on Windows yet")

// SetRawMode is not supported on Windows yet.
func SetRawMode(_ *os.File) (func(), error) { return nil, ErrWindowsTerminal }

// TerminalSize is not supported on Windows yet.
func TerminalSize(_ *os.File) (cols, rows int, err error) { return 0, 0, ErrWindowsTerminal }

// OnResize is not supported on Windows yet: handler is never called.
func OnResize(_ func()) (stop func()) { return func() {} }
