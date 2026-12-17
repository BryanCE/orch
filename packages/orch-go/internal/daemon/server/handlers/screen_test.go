package handlers_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// emptyHolder is a terminal holder that holds no terminal.
type emptyHolder struct{}

func (emptyHolder) Start(context.Context, string, types.HeldStartRequest) (int64, error) {
	return 0, nil
}
func (emptyHolder) Has(types.HeldTerminal) bool                    { return false }
func (emptyHolder) Snapshot(types.HeldTerminal) (string, error)    { return "", nil }
func (emptyHolder) Text(types.HeldTerminal, int64) (string, error) { return "", nil }
func (emptyHolder) Write(types.HeldTerminal, string) error         { return nil }
func (emptyHolder) Resize(types.HeldTerminal, int64, int64) error  { return nil }
func (emptyHolder) Kill(string) error                              { return nil }
func (emptyHolder) Count() int64                                   { return 0 }
func (emptyHolder) Ids() []string                                  { return nil }
func (emptyHolder) KillAll()                                       {}
func (emptyHolder) Subscribe(types.HeldTerminal, func(string), func(types.PtyExit)) (func(), error) {
	return func() {}, nil
}

func TestExitReason(t *testing.T) {
	signal := int64(9)
	if got := handlers.XExitReason(types.PtyExit{ExitCode: 3}); got != "the agent exited with code 3" {
		t.Errorf("exit code reason = %q", got)
	}
	if got := handlers.XExitReason(types.PtyExit{Signal: orchd.Some(signal)}); got != "the agent was ended by signal 9" {
		t.Errorf("signal reason = %q", got)
	}
}

type brokenSettings struct {
	types.GlobalSettingsManager
	err error
}

func (settings brokenSettings) Current() (types.GlobalSettings, error) {
	return types.GlobalSettings{}, settings.err
}

func (settings brokenSettings) CurrentOrNull() (*types.GlobalSettings, error) {
	return nil, settings.err
}

func TestAttachScreenReturnsSettingsReadError(t *testing.T) {
	want := errors.New("settings unavailable")
	state := &server.DaemonState{Services: types.DaemonServices{Settings: brokenSettings{err: want}}}
	methods := handlers.ScreenHandlers(state, func() handlers.HeldPtys { return nil })
	_, err := methods.AttachScreen(context.Background(), wire.AttachScreenParams{}, nil, types.RpcRequestContext{})
	if !errors.Is(err, want) {
		t.Fatalf("AttachScreen error = %v, want %v", err, want)
	}
}

func TestScreenHandlersAttachRefusesPeer(t *testing.T) {
	handlers := handlers.ScreenHandlers(&server.DaemonState{}, func() handlers.HeldPtys { return nil })
	peer := orchd.HostId("far")
	_, err := handlers.AttachScreen(context.Background(), wire.AttachScreenParams{Key: "a"}, nil, types.RpcRequestContext{Peer: orchd.Some(peer)})
	if err == nil || err.Error() != "a linked host's orchd attaches with peer-attach-screen" {
		t.Errorf("err = %v", err)
	}
}

func TestHeldScreenHandlersBuilds(t *testing.T) {
	handlers := handlers.XHeldScreenHandlers(&server.DaemonState{}, func() handlers.HeldPtys { return nil }, func() int64 { return 0 })
	if handlers.PeerAttachScreen == nil || handlers.ScreenInput == nil || handlers.ScreenResize == nil || handlers.ScreenDetach == nil {
		t.Error("a held screen method has no handler")
	}
}

func TestAttachHeldRefusesWhenNothingHeld(t *testing.T) {
	holder := emptyHolder{}
	err := handlers.AttachHeld(holder, nil, types.LoginHeldTerminal{ID: "k"}, handlers.XScreenSize{Cols: 80, Rows: 24}, 1024, nil, logtest.NewRecorder())
	if err == nil {
		t.Error("attaching a terminal nobody holds returned no error")
	}
}

// recordedScreens is a screen connection that holds no screen and records each one closed.
type recordedScreens struct{ closed []string }

func (*recordedScreens) Open(string, types.ScreenSource, int64) {}
func (*recordedScreens) Push(string, orchd.ScreenChunk)         {}
func (*recordedScreens) Source(key string) (types.ScreenSource, error) {
	return nil, fmt.Errorf("no screen %s is attached", key)
}
func (s *recordedScreens) Close(key string) { s.closed = append(s.closed, key) }
func (*recordedScreens) CloseAll()          {}

func TestScreenDetachClosesTheViewersScreen(t *testing.T) {
	screens := &recordedScreens{}
	handlers := handlers.XHeldScreenHandlers(&server.DaemonState{}, func() handlers.HeldPtys { return emptyHolder{} }, func() int64 { return 0 })
	result, err := handlers.ScreenDetach(t.Context(), wire.ScreenDetachParams{Key: "a"}, nil, types.RpcRequestContext{Screens: screens})
	if err != nil || !result.Ok || len(screens.closed) != 1 || screens.closed[0] != "a" {
		t.Fatalf("result %+v err %v closed %v", result, err, screens.closed)
	}
}

func TestScreenInputToAScreenNotAttachedIsRefused(t *testing.T) {
	handlers := handlers.XHeldScreenHandlers(&server.DaemonState{}, func() handlers.HeldPtys { return emptyHolder{} }, func() int64 { return 0 })
	_, err := handlers.ScreenInput(t.Context(), wire.ScreenInputParams{Key: "a", Data: "x"}, nil, types.RpcRequestContext{Screens: &recordedScreens{}})
	if err == nil || err.Error() != "no screen a is attached" {
		t.Fatalf("err = %v", err)
	}
}
