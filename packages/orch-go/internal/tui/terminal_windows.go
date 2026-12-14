//go:build windows

package tui

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

const (
	enableProcessedInput       = 0x0001
	enableLineInput            = 0x0002
	enableEchoInput            = 0x0004
	enableVirtualTerminalInput = 0x0200
)

type consoleCoord struct {
	X int16
	Y int16
}

type consoleSmallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              consoleCoord
	CursorPosition    consoleCoord
	Attributes        uint16
	Window            consoleSmallRect
	MaximumWindowSize consoleCoord
}

var (
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	getConsoleMode             = kernel32.NewProc("GetConsoleMode")
	setConsoleMode             = kernel32.NewProc("SetConsoleMode")
	getConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

// ErrWindowsTerminal is returned when a Windows console operation fails.
var ErrWindowsTerminal = errors.New("Windows console operation failed")

// SetRawMode disables line processing and echo while preserving the original console mode.
func SetRawMode(file *os.File) (func(), error) {
	handle := file.Fd()
	var saved uint32
	ok, _, callErr := getConsoleMode.Call(handle, uintptr(unsafe.Pointer(&saved)))
	if ok == 0 {
		return nil, windowsConsoleError("GetConsoleMode", callErr)
	}
	mode := saved &^ (enableEchoInput | enableLineInput | enableProcessedInput)
	mode |= enableVirtualTerminalInput
	ok, _, callErr = setConsoleMode.Call(handle, uintptr(mode))
	if ok == 0 {
		return nil, windowsConsoleError("SetConsoleMode", callErr)
	}
	var once sync.Once
	return func() {
		once.Do(func() { _, _, _ = setConsoleMode.Call(handle, uintptr(saved)) })
	}, nil
}

// TerminalSize returns the visible console window dimensions.
func TerminalSize(file *os.File) (cols, rows int, err error) {
	var info consoleScreenBufferInfo
	ok, _, callErr := getConsoleScreenBufferInfo.Call(file.Fd(), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0, 0, windowsConsoleError("GetConsoleScreenBufferInfo", callErr)
	}
	return int(info.Window.Right-info.Window.Left) + 1, int(info.Window.Bottom-info.Window.Top) + 1, nil
}

// OnResize is unimplemented because Windows sends no resize signal and orch does not poll.
func OnResize(_ func()) (stop func()) { return func() {} }

func windowsConsoleError(name string, err error) error {
	if err == syscall.Errno(0) {
		return fmt.Errorf("%s: %w", name, ErrWindowsTerminal)
	}
	return fmt.Errorf("%s: %w", name, err)
}
