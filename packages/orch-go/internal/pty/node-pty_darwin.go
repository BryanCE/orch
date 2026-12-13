//go:build darwin

package pty

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type darwinPtyProvider struct{}
type winsize struct{ Rows, Cols, Xpixel, Ypixel uint16 }
type darwinPtyProcess struct {
	master     *os.File
	cmd        *exec.Cmd
	mu         sync.Mutex
	data       []func(string)
	exit       []func(types.PtyExit)
	exitResult *types.PtyExit
}

// NodePtyProvider opens the host OS's native PTY device.
func NodePtyProvider() types.PtyProvider { return darwinPtyProvider{} }

func (darwinPtyProvider) Spawn(ctx context.Context, request types.PtySpawnRequest) (types.PtyProcess, error) {
	masterFD, err := syscall.Open("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY, 0)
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
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(masterFD), syscall.TIOCPTYGRANT, uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		return nil, errno
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(masterFD), syscall.TIOCPTYUNLK, uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		return nil, errno
	}
	var slaveName [128]byte
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(masterFD), syscall.TIOCPTYGNAME, uintptr(unsafe.Pointer(&slaveName[0]))); errno != 0 {
		return nil, errno
	}
	nameEnd := strings.IndexByte(string(slaveName[:]), 0)
	if nameEnd < 0 {
		return nil, syscall.EINVAL
	}
	name := string(slaveName[:nameEnd])
	slave, err := os.OpenFile(name, os.O_RDWR|syscall.O_NOCTTY, 0)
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
	process := &darwinPtyProcess{master: master, cmd: cmd}
	deferClose = false
	if request.Cols > 0 && request.Rows > 0 {
		process.Resize(request.Cols, request.Rows)
	}
	go process.readOutput()
	go process.wait()
	return process, nil
}

func (p *darwinPtyProcess) Write(data string) { _, _ = p.master.Write([]byte(data)) }
func (p *darwinPtyProcess) Resize(cols, rows int64) {
	size := winsize{Rows: uint16(rows), Cols: uint16(cols)}
	_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, p.master.Fd(), syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size)))
}
func (p *darwinPtyProcess) Kill() {
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}
func (p *darwinPtyProcess) OnData(listener func(string)) {
	p.mu.Lock()
	p.data = append(p.data, listener)
	p.mu.Unlock()
}
func (p *darwinPtyProcess) OnExit(listener func(types.PtyExit)) {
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
func (p *darwinPtyProcess) readOutput() {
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
func (p *darwinPtyProcess) wait() {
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

var _ types.PtyProvider = darwinPtyProvider{}
var _ types.PtyProcess = (*darwinPtyProcess)(nil)
