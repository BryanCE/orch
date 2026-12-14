package pty

import (
	"os"
	"strconv"
	"syscall"
	"unsafe"

	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// openPty opens a new pseudo-terminal and returns its controlling end and the path of the end
// the program runs on.
func openPty() (*os.File, string, error) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", err
	}
	var unlock int32
	if err := util.Ioctl(master.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); err != nil {
		_ = master.Close()
		return nil, "", err
	}
	var number uint32
	if err := util.Ioctl(master.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&number))); err != nil {
		_ = master.Close()
		return nil, "", err
	}
	return master, "/dev/pts/" + strconv.FormatUint(uint64(number), 10), nil
}
