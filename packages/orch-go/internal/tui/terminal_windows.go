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
	x int16
	y int16
}

type consoleSmallRect struct {
	left   int16
	top    int16
	right  int16
	bottom int16
}

type consoleScreenBufferInfo struct {
	size              consoleCoord
	cursorPosition    consoleCoord
	attributes        uint16
	window            consoleSmallRect
	maximumWindowSize consoleCoord
}

// errWindowsTerminal is returned when a Windows console operation fails.
var errWindowsTerminal = errors.New("Windows console operation failed")

// SetRawMode disables line processing and echo while preserving the original console mode.
func SetRawMode(file *os.File) (func() error, error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getConsoleMode := kernel32.NewProc("GetConsoleMode")
	setConsoleMode := kernel32.NewProc("SetConsoleMode")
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
	var restoreErr error
	return func() error {
		once.Do(func() {
			if ok, _, callErr := setConsoleMode.Call(handle, uintptr(saved)); ok == 0 {
				restoreErr = windowsConsoleError("SetConsoleMode", callErr)
			}
		})
		return restoreErr
	}, nil
}

// TerminalSize returns the visible console window dimensions.
func TerminalSize(file *os.File) (cols, rows int, err error) {
	getConsoleScreenBufferInfo := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleScreenBufferInfo")
	var info consoleScreenBufferInfo
	ok, _, callErr := getConsoleScreenBufferInfo.Call(file.Fd(), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0, 0, windowsConsoleError("GetConsoleScreenBufferInfo", callErr)
	}
	return int(info.window.right-info.window.left) + 1, int(info.window.bottom-info.window.top) + 1, nil
}

// OnResize is unimplemented because Windows sends no resize signal and orch does not poll.
func OnResize(_ func()) (stop func()) { return func() {} }

func windowsConsoleError(name string, err error) error {
	if err == syscall.Errno(0) {
		return fmt.Errorf("%s: %w", name, errWindowsTerminal)
	}
	return fmt.Errorf("%s: %w: %v", name, errWindowsTerminal, err)
}
