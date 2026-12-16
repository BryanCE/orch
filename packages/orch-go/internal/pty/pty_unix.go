//go:build linux || darwin

package pty

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// NodePtyProvider is the PTY provider of this operating system.
type NodePtyProvider struct {
	// Logger gets what no caller can act on: a failure while a program ends.
	Logger types.Logger `json:"-"`
}

func (provider NodePtyProvider) Spawn(ctx context.Context, request types.PtySpawnRequest) (*types.PtyProcess, error) {
	child, err := spawn(ctx, request, provider.Logger)
	if err != nil {
		return nil, err
	}
	return child.handle(), nil
}

// process is one running pseudo-terminal: its controlling end and the program on the other end.
type process struct {
	master *os.File
	cmd    *exec.Cmd
	logger types.Logger
	listeners
}

func setSize(file *os.File, cols, rows int64) error {
	size := util.Winsize{Rows: uint16(rows), Cols: uint16(cols)}
	return util.Ioctl(file.Fd(), syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size)))
}

func spawn(_ context.Context, request types.PtySpawnRequest, logger types.Logger) (*process, error) {
	master, slaveName, err := openPty()
	if err != nil {
		return nil, err
	}
	if err := setSize(master, request.Cols, request.Rows); err != nil {
		return nil, errors.Join(err, master.Close())
	}
	slave, err := os.OpenFile(slaveName, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, errors.Join(err, master.Close())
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
	slaveErr := slave.Close()
	if err != nil {
		return nil, errors.Join(err, slaveErr, master.Close())
	}
	if slaveErr != nil {
		return nil, errors.Join(slaveErr, cmd.Process.Kill(), cmd.Wait(), master.Close())
	}
	child := &process{master: master, cmd: cmd, logger: logger}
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
		switch status := failed.Sys().(type) {
		case syscall.WaitStatus:
			if status.Signaled() {
				exit.Signal = orchd.Some(int64(status.Signal()))
			} else {
				exit.ExitCode = int64(status.ExitStatus())
			}
		default:
			exit.ExitCode = int64(failed.ExitCode())
		}
	}
	if err := p.master.Close(); err != nil {
		p.logger.Warn("pty.master-close-failed", orchlog.Text("error", err.Error()))
	}
	p.finish(exit)
}

func (p *process) Pid() int64 { return int64(p.cmd.Process.Pid) }

func (p *process) Write(data string) error {
	_, err := p.master.WriteString(data)
	return err
}

func (p *process) Resize(cols, rows int64) error { return setSize(p.master, cols, rows) }

// Kill hangs the terminal up, which is how a terminal tells its program to end. A program that
// already ended is not an error.
func (p *process) Kill() error {
	if err := p.cmd.Process.Signal(syscall.SIGHUP); !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}

func (p *process) OnData(listener func(data string)) { p.onData(listener) }

func (p *process) OnExit(listener func(exit types.PtyExit)) { p.onExit(listener) }

// handle lends the process's operations as a types.PtyProcess.
func (p *process) handle() *types.PtyProcess {
	return &types.PtyProcess{Pid: p.Pid, Write: p.Write, Resize: p.Resize, Kill: p.Kill, OnData: p.OnData, OnExit: p.OnExit}
}
