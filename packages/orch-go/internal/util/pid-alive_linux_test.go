package util_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"os/exec"
	"syscall"
	"testing"
	"unsafe"
)

// A child that has exited and has not been waited for is a zombie: it has a pid and is not alive.
func TestPIDAliveReadsAZombieAsDead(t *testing.T) {
	child := exec.Command("true")
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	pid := child.Process.Pid
	t.Cleanup(func() {
		if err := child.Wait(); err != nil {
			t.Errorf("wait for child: %v", err)
		}
	})
	// waitid with WNOWAIT returns when the child has exited and leaves it a zombie.
	const pPid, wExited, wNoWait = 1, 4, 0x01000000
	var info [128]byte
	if _, _, errno := syscall.Syscall6(syscall.SYS_WAITID, pPid, uintptr(pid), uintptr(unsafe.Pointer(&info[0])), wExited|wNoWait, 0, 0); errno != 0 {
		t.Fatal(errno)
	}
	if util.PIDAlive(pid) {
		t.Fatalf("PIDAlive(%d) = true for a zombie", pid)
	}
}
