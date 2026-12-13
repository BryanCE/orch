//go:build linux || darwin

package tui

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
	"unsafe"
)

// winsize is the kernel's terminal size record.
type winsize struct {
	Rows, Cols, XPixel, YPixel uint16
}

func ioctl(fd, request, argument uintptr) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, request, argument); errno != 0 {
		return errno
	}
	return nil
}

func termiosOf(file *os.File) (syscall.Termios, error) {
	var state syscall.Termios
	err := ioctl(file.Fd(), ioctlGetTermios, uintptr(unsafe.Pointer(&state)))
	return state, err
}

func setTermios(file *os.File, state *syscall.Termios) error {
	return ioctl(file.Fd(), ioctlSetTermios, uintptr(unsafe.Pointer(state)))
}

// SetRawMode puts the terminal file is on in raw mode, the mode Node's setRawMode(true) sets: every
// key arrives as it is pressed, unechoed, and ctrl+c is a key rather than a signal. Output keeps its
// newline translation. The returned func puts the terminal back as it was; calling it again does nothing.
func SetRawMode(file *os.File) (func(), error) {
	original, err := termiosOf(file)
	if err != nil {
		return nil, err
	}
	raw := original
	raw.Iflag &^= syscall.BRKINT | syscall.ICRNL | syscall.INPCK | syscall.ISTRIP | syscall.IXON
	raw.Oflag |= syscall.ONLCR
	raw.Cflag |= syscall.CS8
	raw.Lflag &^= syscall.ECHO | syscall.ICANON | syscall.IEXTEN | syscall.ISIG
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := setTermios(file, &raw); err != nil {
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() { _ = setTermios(file, &original) })
	}, nil
}

// TerminalSize is the columns and rows of the terminal file is on.
func TerminalSize(file *os.File) (cols, rows int, err error) {
	var size winsize
	if err := ioctl(file.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size))); err != nil {
		return 0, 0, err
	}
	return int(size.Cols), int(size.Rows), nil
}

// OnResize calls handler each time the terminal changes size, on SIGWINCH, until stop is called.
func OnResize(handler func()) (stop func()) {
	signals := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(signals, syscall.SIGWINCH)
	go func() {
		for {
			select {
			case <-signals:
				handler()
			case <-done:
				return
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			signal.Stop(signals)
			close(done)
		})
	}
}
