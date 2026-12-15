package pty

import (
	"bytes"
	"errors"
	"os"
	"syscall"
	"unsafe"

	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// The ioctls macOS grants, unlocks and names a pseudo-terminal with, from <sys/ttycom.h>.
const (
	ioctlPtyGrant  = 0x20007454
	ioctlPtyUnlock = 0x20007452
	ioctlPtyName   = 0x40807453
	ptyNameSize    = 128
)

// openPty opens a new pseudo-terminal and returns its controlling end and the path of the end
// the program runs on.
func openPty() (*os.File, string, error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", err
	}
	name := make([]byte, ptyNameSize)
	for _, call := range []struct{ request, argument uintptr }{
		{ioctlPtyGrant, 0},
		{ioctlPtyUnlock, 0},
		{ioctlPtyName, uintptr(unsafe.Pointer(&name[0]))},
	} {
		if err := util.Ioctl(master.Fd(), call.request, call.argument); err != nil {
			return nil, "", errors.Join(err, master.Close())
		}
	}
	if end := bytes.IndexByte(name, 0); end >= 0 {
		name = name[:end]
	}
	return master, string(name), nil
}
