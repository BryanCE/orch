//go:build linux || darwin

package pty

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// NodePtyProvider is the PTY provider of this operating system.
func NodePtyProvider() types.PtyProvider { return unixProvider{} }

type unixProvider struct{}

func (unixProvider) Spawn(ctx context.Context, request types.PtySpawnRequest) (types.PtyProcess, error) {
	return spawn(ctx, request)
}

// process is one running pseudo-terminal: its controlling end and the program on the other end.
type process struct {
	master *os.File
	cmd    *exec.Cmd
	listeners
}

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

func setSize(file *os.File, cols, rows int64) error {
	size := winsize{Rows: uint16(rows), Cols: uint16(cols)}
	return ioctl(file.Fd(), syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size)))
}

func spawn(_ context.Context, request types.PtySpawnRequest) (types.PtyProcess, error) {
	master, slaveName, err := openPty()
	if err != nil {
		return nil, err
	}
	if err := setSize(master, request.Cols, request.Rows); err != nil {
		_ = master.Close()
		return nil, err
	}
	slave, err := os.OpenFile(slaveName, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		_ = master.Close()
		return nil, err
	}
	cmd := exec.Command(request.File, request.Args...)
	cmd.Dir = request.Cwd
	// TERM names the terminal; set last, it wins over a TERM in the request.
	cmd.Env = append(ptyEnvironment(request.Env), "TERM="+request.Term)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	// The program leads its own session with the PTY as its controlling terminal: its standard
	// input, descriptor 0 in the child.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	err = cmd.Start()
	_ = slave.Close()
	if err != nil {
		_ = master.Close()
		return nil, err
	}
	child := &process{master: master, cmd: cmd}
	go child.run()
	return child, nil
}

// run reads what the program prints until the PTY closes, then reports how the program ended.
func (p *process) run() {
	buffer := make([]byte, readChunk)
	for {
		n, err := p.master.Read(buffer)
		if n > 0 {
			p.emit(buffer[:n])
		}
		if err != nil {
			break
		}
	}
	exit := types.PtyExit{}
	var failed *exec.ExitError
	if err := p.cmd.Wait(); errors.As(err, &failed) {
		status, _ := failed.Sys().(syscall.WaitStatus)
		if status.Signaled() {
			signal := int64(status.Signal())
			exit.Signal = &signal
		} else {
			exit.ExitCode = int64(status.ExitStatus())
		}
	}
	_ = p.master.Close()
	p.finish(exit)
}

func (p *process) Pid() int64 { return int64(p.cmd.Process.Pid) }

func (p *process) Write(data string) { _, _ = p.master.WriteString(data) }

func (p *process) Resize(cols, rows int64) { _ = setSize(p.master, cols, rows) }

// Kill hangs the terminal up, which is how a terminal tells its program to end.
func (p *process) Kill() { _ = p.cmd.Process.Signal(syscall.SIGHUP) }

func (p *process) OnData(listener func(data string)) { p.onData(listener) }

func (p *process) OnExit(listener func(exit types.PtyExit)) { p.onExit(listener) }
