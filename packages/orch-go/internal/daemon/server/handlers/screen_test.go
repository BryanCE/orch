package handlers

import (
	"context"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// emptyHolder is a screen holder that holds no terminal.
type emptyHolder struct{}

func (emptyHolder) Has(types.HeldTerminal) bool                   { return false }
func (emptyHolder) Write(types.HeldTerminal, string) error        { return nil }
func (emptyHolder) Resize(types.HeldTerminal, int64, int64) error { return nil }
func (emptyHolder) Snapshot(types.HeldTerminal) string            { return "" }
func (emptyHolder) Subscribe(types.HeldTerminal, func(string), func(types.PtyExit)) func() {
	return func() {}
}

func TestExitReason(t *testing.T) {
	signal := "SIGKILL"
	if got := exitReason(types.PtyExit{ExitCode: 3}); got != "the agent exited with code 3" {
		t.Errorf("exit code reason = %q", got)
	}
	if got := exitReason(types.PtyExit{Signal: &signal}); got != "the agent was ended by signal SIGKILL" {
		t.Errorf("signal reason = %q", got)
	}
}

func TestScreenHandlersAttachRefusesPeer(t *testing.T) {
	handlers := ScreenHandlers(&server.DaemonState{}, func() types.ScreenHolder { return nil })
	peer := types.HostId("far")
	_, err := handlers.AttachScreen(context.Background(), wire.AttachScreenParams{Key: "a"}, nil, types.RpcRequestContext{Peer: &peer})
	if err == nil || err.Error() != "a linked host's orchd attaches with peer-attach-screen" {
		t.Errorf("err = %v", err)
	}
}

func TestHeldScreenHandlersBuilds(t *testing.T) {
	handlers := HeldScreenHandlers(&server.DaemonState{}, func() types.ScreenHolder { return nil }, func() int64 { return 0 })
	if handlers.PeerAttachScreen == nil || handlers.ScreenInput == nil || handlers.ScreenResize == nil || handlers.ScreenDetach == nil {
		t.Error("a held screen method has no handler")
	}
}

func TestAttachHeldRefusesWhenNothingHeld(t *testing.T) {
	holder := emptyHolder{}
	err := AttachHeld(holder, nil, types.HeldTerminal{Kind: "login", Id: "k"}, ScreenSize{Cols: 80, Rows: 24}, 1024, nil)
	if err == nil {
		t.Error("attaching a terminal nobody holds returned no error")
	}
}
