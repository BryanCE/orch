// Attaching to an agent's screen. The orchd that runs the agent streams it from its terminal
// holder; any other orchd carries it over the link to that one. Keystrokes and resizes go back
// the same way. A viewer letting go never touches the agent.
package handlers

import (
	"context"

	"errors"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/entities"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// exitReason says why a held agent's screen ended.
func exitReason(exit types.PtyExit) string {
	if !exit.Signal.Set {
		return fmt.Sprintf("the agent exited with code %d", exit.ExitCode)
	}
	return fmt.Sprintf("the agent was ended by signal %d", exit.Signal.Value)
}

// screenSnapshotChunk builds a snapshot screen chunk.
func screenSnapshotChunk(text string) (orchd.ScreenChunk, error) {
	return orchd.NewScreenChunkSnapshot(orchd.ScreenChunkSnapshot{Data: text})
}

// screenDataChunk builds a data screen chunk.
func screenDataChunk(text string) (orchd.ScreenChunk, error) {
	return orchd.NewScreenChunkData(orchd.ScreenChunkData{Data: text})
}

// screenEndChunk builds a screen-ending chunk.
func screenEndChunk(reason string) (orchd.ScreenChunk, error) {
	return orchd.NewScreenChunkEnd(orchd.ScreenChunkEnd{Reason: reason})
}

// settled is a channel that already holds the outcome of work done.
func settled(err error) <-chan error {
	out := make(chan error, 1)
	out <- err
	return out
}

// awaitScreen waits for a screen source to finish what it was asked.
func awaitScreen(ctx context.Context, done <-chan error) error {
	if done == nil {
		return nil
	}
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// heldScreenEnding is what a held screen that is not an agent's says when it ends, and does when
// its viewer lets go.
type heldScreenEnding struct {
	Reason  func(exit types.PtyExit) string
	release func()
}

// screenSize is the columns and rows a viewer's screen has.
type screenSize struct {
	Cols int64
	Rows int64
}

// HeldPtys is what a screen viewer reads and drives of the PTYs this orchd holds. A method that names a
// terminal no PTY is held for fails.
type HeldPtys interface {
	Has(terminal types.HeldTerminal) bool
	Snapshot(terminal types.HeldTerminal) (string, error)
	Subscribe(terminal types.HeldTerminal, onData func(data string), onExit func(exit types.PtyExit)) (func(), error)
	Write(terminal types.HeldTerminal, data string) error
	Resize(terminal types.HeldTerminal, cols, rows int64) error
}

// heldScreenSource is the source of a screen this orchd holds.
type heldScreenSource struct {
	holder   HeldPtys
	terminal types.HeldTerminal
	refresh  func()
	release  func()
}

// Input types into the held terminal.
func (s heldScreenSource) Input(data string) <-chan error {
	return settled(s.holder.Write(s.terminal, data))
}

// Resize resizes the held terminal.
func (s heldScreenSource) Resize(cols, rows int64) <-chan error {
	return settled(s.holder.Resize(s.terminal, cols, rows))
}

// Refresh pushes a fresh snapshot.
func (s heldScreenSource) Refresh() { s.refresh() }

// release lets the screen go.
func (s heldScreenSource) Release() { s.release() }

// attachHeld streams a screen this orchd holds to one connection: a snapshot, then every chunk
// after it. An agent's screen outlives its viewer; `ending` is for one that does not.
func attachHeld(holder HeldPtys, screens types.ScreenConnection, terminal types.HeldTerminal, size screenSize, queueBytes int64, ending *heldScreenEnding, logger types.Logger) error {
	key := terminal.HeldId()
	push := func(chunk orchd.ScreenChunk, err error) {
		if err != nil {
			logger.Error("screen.chunk-failed", orchlog.Text("key", key), orchlog.Text("error", err.Error()))
			return
		}
		screens.Push(key, chunk)
	}
	if !holder.Has(terminal) {
		return fmt.Errorf("%s has no terminal held on this machine, so there is no screen to attach to", key)
	}
	var unsubscribe func()
	source := heldScreenSource{
		holder:   holder,
		terminal: terminal,
		refresh: func() {
			snapshot, err := holder.Snapshot(terminal)
			if err != nil {
				push(screenEndChunk(err.Error()))
				return
			}
			push(screenSnapshotChunk(snapshot))
		},
		release: func() {
			if unsubscribe != nil {
				unsubscribe()
			}
			if ending != nil {
				ending.release()
			}
		},
	}
	screens.Open(key, source, queueBytes)
	if err := holder.Resize(terminal, size.Cols, size.Rows); err != nil {
		return err
	}
	// The holder's feed resumes exactly where its snapshot ends, so taken together in one tick
	// they neither miss nor repeat a byte.
	snapshot, err := holder.Snapshot(terminal)
	if err != nil {
		return err
	}
	push(screenSnapshotChunk(snapshot))
	reason := exitReason
	if ending != nil {
		reason = ending.Reason
	}
	unsubscribe, err = holder.Subscribe(
		terminal,
		func(data string) { push(screenDataChunk(data)) },
		func(exit types.PtyExit) { push(screenEndChunk(reason(exit))) },
	)
	return err
}

// heldScreenHandlerSet is the methods that work a screen this connection is attached to, and the
// one a linked host's orchd attaches with: they need only the holder, never another host.
type heldScreenHandlerSet struct {
	PeerAttachScreen func(ctx context.Context, params wire.PeerAttachScreenParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerAttachScreenResult, error)
	ScreenInput      func(ctx context.Context, params wire.ScreenInputParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenInputResult, error)
	ScreenResize     func(ctx context.Context, params wire.ScreenResizeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenResizeResult, error)
	ScreenDetach     func(ctx context.Context, params wire.ScreenDetachParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenDetachResult, error)
}

// heldScreenHandlers builds the methods that need only the holder.
func heldScreenHandlers(state *server.DaemonState, holder func() HeldPtys, queueBytes func() int64) heldScreenHandlerSet {
	return heldScreenHandlerSet{
		PeerAttachScreen: func(ctx context.Context, params wire.PeerAttachScreenParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerAttachScreenResult, error) {
			db := state.Store.Get()
			if _, err := requireOriginPeer(ctx, db, request, types.AgentId(params.Key)); err != nil {
				return wire.PeerAttachScreenResult{}, err
			}
			agent, err := processplace.PlaceHere(ctx, state.Here, db, params.Key)
			if err != nil {
				return wire.PeerAttachScreenResult{}, err
			}
			terminal := types.AgentHeldTerminal{Agent: agent}
			if err := attachHeld(holder(), request.Screens, terminal, screenSize{Cols: params.Cols, Rows: params.Rows}, queueBytes(), nil, state.Services.Logger); err != nil {
				return wire.PeerAttachScreenResult{}, err
			}
			return wire.PeerAttachScreenResult{Ok: true}, nil
		},
		ScreenInput: func(ctx context.Context, params wire.ScreenInputParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenInputResult, error) {
			source, err := request.Screens.Source(params.Key)
			if err != nil {
				return wire.ScreenInputResult{}, err
			}
			if err := awaitScreen(ctx, source.Input(params.Data)); err != nil {
				return wire.ScreenInputResult{}, err
			}
			return wire.ScreenInputResult{Ok: true}, nil
		},
		ScreenResize: func(ctx context.Context, params wire.ScreenResizeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenResizeResult, error) {
			source, err := request.Screens.Source(params.Key)
			if err != nil {
				return wire.ScreenResizeResult{}, err
			}
			if err := awaitScreen(ctx, source.Resize(params.Cols, params.Rows)); err != nil {
				return wire.ScreenResizeResult{}, err
			}
			return wire.ScreenResizeResult{Ok: true}, nil
		},
		ScreenDetach: func(_ context.Context, params wire.ScreenDetachParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenDetachResult, error) {
			request.Screens.Close(params.Key)
			return wire.ScreenDetachResult{Ok: true}, nil
		},
	}
}

// screenHandlerSet is every screen method.
type screenHandlerSet struct {
	heldScreenHandlerSet
	AttachScreen func(ctx context.Context, params wire.AttachScreenParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.AttachScreenResult, error)
}

// ScreenHandlers builds the screen methods: streaming from `holder` when the agent runs here, and
// over its host's link when it runs there.
func ScreenHandlers(state *server.DaemonState, holder func() HeldPtys) screenHandlerSet {
	heldQueueBytes := func() int64 {
		settings, err := state.Services.Settings.Current()
		if err != nil {
			return 0
		}
		return settings.Attach.QueueBytes
	}
	return screenHandlerSet{
		heldScreenHandlerSet: heldScreenHandlers(state, holder, heldQueueBytes),
		AttachScreen: func(ctx context.Context, params wire.AttachScreenParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.AttachScreenResult, error) {
			if request.Peer.Set {
				return wire.AttachScreenResult{}, errors.New("a linked host's orchd attaches with peer-attach-screen")
			}
			settings, err := state.Services.Settings.Current()
			if err != nil {
				return wire.AttachScreenResult{}, err
			}
			queueBytes := settings.Attach.QueueBytes
			if err := entities.RequireCallerMayResolve(ctx, state.Here, state.Store.Get(), params.Caller, params.Key); err != nil {
				return wire.AttachScreenResult{}, err
			}
			size := screenSize{Cols: params.Cols, Rows: params.Rows}
			return atAgentHost(ctx, state, params.Key, agentHostActs[wire.AttachScreenResult]{
				Here: func(_ context.Context, agent types.HereAgent) (wire.AttachScreenResult, error) {
					terminal := types.AgentHeldTerminal{Agent: agent}
					if err := attachHeld(holder(), request.Screens, terminal, size, queueBytes, nil, state.Services.Logger); err != nil {
						return wire.AttachScreenResult{}, err
					}
					identity, err := state.Here.Identity()
					if err != nil {
						return wire.AttachScreenResult{}, err
					}
					return wire.AttachScreenResult{Host: identity.Name, Linked: false}, nil
				},
				There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (wire.AttachScreenResult, error) {
					source, started := hostLink.AttachScreen(ctx, params.Key, size.Cols, size.Rows, func(chunk orchd.ScreenChunk) { request.Screens.Push(params.Key, chunk) })
					request.Screens.Open(params.Key, source, queueBytes)
					if err := awaitScreen(ctx, started); err != nil {
						request.Screens.Close(params.Key)
						return wire.AttachScreenResult{}, err
					}
					return wire.AttachScreenResult{Host: host.Name, Linked: true}, nil
				},
			})
		},
	}
}
