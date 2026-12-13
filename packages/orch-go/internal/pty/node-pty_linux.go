//go:build linux

package pty

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	tioCGPTN   = 0x80045430
	tioCSPTLCK = 0x40045431
	tioCSWINSZ = 0x5414
)

type winsize struct{ Rows, Cols, Xpixel, Ypixel uint16 }
type linuxPtyProvider struct{}
type linuxPtyProcess struct {
	master     *os.File
	cmd        *exec.Cmd
	mu         sync.Mutex
	data       []func(string)
	exit       []func(types.PtyExit)
	exitResult *types.PtyExit
}

// NodePtyProvider opens the host OS's native PTY device.
func NodePtyProvider() types.PtyProvider { return linuxPtyProvider{} }

func (linuxPtyProvider) Spawn(ctx context.Context, request types.PtySpawnRequest) (types.PtyProcess, error) {
	masterFD, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	master := os.NewFile(uintptr(masterFD), "/dev/ptmx")
	deferClose := true
	defer func() {
		if deferClose {
			_ = master.Close()
		}
	}()
	var unlock int32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(masterFD), tioCSPTLCK, uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		return nil, errno
	}
	var number uint32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(masterFD), tioCGPTN, uintptr(unsafe.Pointer(&number))); errno != 0 {
		return nil, errno
	}
	slave, err := os.OpenFile("/dev/pts/"+strconv.FormatUint(uint64(number), 10), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, request.File, request.Args...)
	cmd.Dir = request.Cwd
	cmd.Env = ptyEnvironment(request.Env)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		_ = slave.Close()
		return nil, err
	}
	_ = slave.Close()
	process := &linuxPtyProcess{master: master, cmd: cmd}
	deferClose = false
	if request.Cols > 0 && request.Rows > 0 {
		process.Resize(request.Cols, request.Rows)
	}
	go process.readOutput()
	go process.wait()
	return process, nil
}

func (p *linuxPtyProcess) Write(data string) { _, _ = p.master.Write([]byte(data)) }
func (p *linuxPtyProcess) Resize(cols, rows int64) {
	size := winsize{Rows: uint16(rows), Cols: uint16(cols)}
	_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, p.master.Fd(), tioCSWINSZ, uintptr(unsafe.Pointer(&size)))
}
func (p *linuxPtyProcess) Kill() {
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}
func (p *linuxPtyProcess) OnData(listener func(string)) {
	p.mu.Lock()
	p.data = append(p.data, listener)
	p.mu.Unlock()
}
func (p *linuxPtyProcess) OnExit(listener func(types.PtyExit)) {
	p.mu.Lock()
	if p.exitResult != nil {
		result := *p.exitResult
		p.mu.Unlock()
		listener(result)
		return
	}
	p.exit = append(p.exit, listener)
	p.mu.Unlock()
}
func (p *linuxPtyProcess) readOutput() {
	buffer := make([]byte, 4096)
	for {
		n, err := p.master.Read(buffer)
		if n > 0 {
			p.mu.Lock()
			listeners := append([]func(string){}, p.data...)
			p.mu.Unlock()
			text := string(buffer[:n])
			for _, listener := range listeners {
				listener(text)
			}
		}
		if err != nil {
			return
		}
	}
}
func (p *linuxPtyProcess) wait() {
	err := p.cmd.Wait()
	result := types.PtyExit{}
	if p.cmd.ProcessState != nil {
		result.ExitCode = int64(p.cmd.ProcessState.ExitCode())
		if status, ok := p.cmd.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			signal := int64(status.Signal())
			result.Signal = &signal
		}
	}
	_ = p.master.Close()
	p.mu.Lock()
	copyResult := result
	p.exitResult = &copyResult
	listeners := append([]func(types.PtyExit){}, p.exit...)
	p.mu.Unlock()
	for _, listener := range listeners {
		listener(result)
	}
	_ = err
}

var _ types.PtyProvider = linuxPtyProvider{}
var _ types.PtyProcess = (*linuxPtyProcess)(nil)
