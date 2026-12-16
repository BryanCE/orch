package server_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fakeHeldPty is a PTY whose program exits when the test says so, with nothing on a terminal.
type fakeHeldPty struct {
	pid    int64
	onExit func(exit types.PtyExit)
}

func (p *fakeHeldPty) Pid() int64 { return p.pid }

func (p *fakeHeldPty) Write(string) error { return nil }

func (p *fakeHeldPty) Resize(int64, int64) error { return nil }

func (p *fakeHeldPty) OnData(func(data string)) {}

func (p *fakeHeldPty) OnExit(listener func(exit types.PtyExit)) { p.onExit = listener }

// Kill ends the program the way a PTY does when it is killed: the exit listener hears it.
func (p *fakeHeldPty) Kill() error {
	p.finish(types.PtyExit{ExitCode: 0})
	return nil
}

// finish ends the program with exit, and the exit listener hears it.
func (p *fakeHeldPty) finish(exit types.PtyExit) {
	if p.onExit != nil {
		p.onExit(exit)
	}
}

// fakeHeldProvider starts fakeHeldPtys, keeping each one, newest last.
type fakeHeldProvider struct {
	ptys []*fakeHeldPty
}

func (f *fakeHeldProvider) Spawn(_ context.Context, _ types.PtySpawnRequest) (*types.PtyProcess, error) {
	p := &fakeHeldPty{pid: int64(1000 + len(f.ptys))}
	f.ptys = append(f.ptys, p)
	return p.handle(), nil
}

// handle lends the fake's operations as a types.PtyProcess.
func (p *fakeHeldPty) handle() *types.PtyProcess {
	return &types.PtyProcess{Pid: p.Pid, Write: p.Write, Resize: p.Resize, Kill: p.Kill, OnData: p.OnData, OnExit: p.OnExit}
}

func (f *fakeHeldProvider) last() *fakeHeldPty { return f.ptys[len(f.ptys)-1] }

func TestHeldProgramExitCallsExitedOnce(t *testing.T) {
	provider := &fakeHeldProvider{}
	exits := 0
	hold := server.NewPtyHold(provider, pty.HeldScreens, func() types.HeldPtySettings {
		return types.HeldPtySettings{ScrollbackLines: 100, Cols: 80, Rows: 24, Term: "xterm-256color"}
	}, nil, func() { exits++ }, logtest.NewRecorder())
	if _, err := hold.Start(context.Background(), "agent-a", types.HeldStartRequest{File: "sh"}); err != nil {
		t.Fatal(err)
	}
	if exits != 0 {
		t.Fatalf("exited called %d times before the program ended", exits)
	}
	provider.last().finish(types.PtyExit{ExitCode: 3})
	if exits != 1 {
		t.Fatalf("exited called %d times after the program exited, want 1", exits)
	}
}

func TestHeldRelaunchDoesNotCallExited(t *testing.T) {
	provider := &fakeHeldProvider{}
	exits := 0
	hold := server.NewPtyHold(provider, pty.HeldScreens, func() types.HeldPtySettings {
		return types.HeldPtySettings{ScrollbackLines: 100, Cols: 80, Rows: 24, Term: "xterm-256color"}
	}, nil, func() { exits++ }, logtest.NewRecorder())
	started, err := hold.Start(context.Background(), "agent-a", types.HeldStartRequest{File: "sh"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hold.RelaunchPid(context.Background(), started, []string{"-c", "new"}, nil); err != nil {
		t.Fatal(err)
	}
	if exits != 0 {
		t.Fatalf("exited called %d times for the relaunch's old program, want 0", exits)
	}
	provider.last().finish(types.PtyExit{ExitCode: 0})
	if exits != 1 {
		t.Fatalf("exited called %d times after the relaunched program exited, want 1", exits)
	}
}
