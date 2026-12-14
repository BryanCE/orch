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
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// exitReason says why a held agent's screen ended.
func exitReason(exit types.PtyExit) string {
	if exit.Signal == nil {
		return fmt.Sprintf("the agent exited with code %d", exit.ExitCode)
	}
	return fmt.Sprintf("the agent was ended by signal %d", *exit.Signal)
}

// screenTextChunk builds a snapshot or data screen chunk.
func screenTextChunk(kind orchd.ScreenChunkKind, data string) orchd.ScreenChunk {
	var chunk orchd.ScreenChunk
	var err error
	switch kind {
	case orchd.ScreenChunkKindSnapshot:
		chunk, err = orchd.NewScreenChunkSnapshot(orchd.ScreenChunkSnapshot{Data: data})
	case orchd.ScreenChunkKindData:
		chunk, err = orchd.NewScreenChunkData(orchd.ScreenChunkData{Data: data})
	default:
		panic(fmt.Sprintf("unknown text screen chunk kind %q", kind))
	}
	if err != nil {
		panic(fmt.Sprintf("a screen chunk of strings cannot fail to encode: %v", err))
	}
	return chunk
}

// screenEndChunk builds a screen-ending chunk.
func screenEndChunk(reason string) orchd.ScreenChunk {
	chunk, err := orchd.NewScreenChunkEnd(orchd.ScreenChunkEnd{Reason: reason})
	if err != nil {
		panic(fmt.Sprintf("a screen chunk of strings cannot fail to encode: %v", err))
	}
	return chunk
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

// attachedSource is the source of a screen this connection is attached to; it refuses one it is not.
func attachedSource(screens types.ScreenConnection, key string) (types.ScreenSource, error) {
	if !screens.Attached(key) {
		return nil, fmt.Errorf("this connection is not attached to %s's screen", key)
	}
	return screens.Source(key), nil
}

// HeldScreenEnding is what a held screen that is not an agent's says when it ends, and does when
// its viewer lets go.
type HeldScreenEnding struct {
	Reason  func(exit types.PtyExit) string
	Release func()
}

// ScreenSize is the columns and rows a viewer's screen has.
type ScreenSize struct {
	Cols int64
	Rows int64
}

// heldScreenSource is the source of a screen this orchd holds.
type heldScreenSource struct {
	holder   types.PtyHolder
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

// Release lets the screen go.
func (s heldScreenSource) Release() { s.release() }

// AttachHeld streams a screen this orchd holds to one connection: a snapshot, then every chunk
// after it. An agent's screen outlives its viewer; `ending` is for one that does not.
func AttachHeld(holder types.PtyHolder, screens types.ScreenConnection, terminal types.HeldTerminal, size ScreenSize, queueBytes int64, ending *HeldScreenEnding) error {
	key := types.HeldId(terminal)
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
				screens.Push(key, screenEndChunk(err.Error()))
				return
			}
			screens.Push(key, screenTextChunk(orchd.ScreenChunkKindSnapshot, snapshot))
		},
		release: func() {
			if unsubscribe != nil {
				unsubscribe()
			}
			if ending != nil {
				ending.Release()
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
	screens.Push(key, screenTextChunk(orchd.ScreenChunkKindSnapshot, snapshot))
	reason := exitReason
	if ending != nil {
		reason = ending.Reason
	}
	unsubscribe, err = holder.Subscribe(
		terminal,
		func(data string) { screens.Push(key, screenTextChunk(orchd.ScreenChunkKindData, data)) },
		func(exit types.PtyExit) { screens.Push(key, screenEndChunk(reason(exit))) },
	)
	return err
}

// HeldScreenHandlerSet is the methods that work a screen this connection is attached to, and the
// one a linked host's orchd attaches with: they need only the holder, never another host.
type HeldScreenHandlerSet struct {
	PeerAttachScreen func(ctx context.Context, params wire.PeerAttachScreenParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerAttachScreenResult, error)
	ScreenInput      func(ctx context.Context, params wire.ScreenInputParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenInputResult, error)
	ScreenResize     func(ctx context.Context, params wire.ScreenResizeParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenResizeResult, error)
	ScreenDetach     func(ctx context.Context, params wire.ScreenDetachParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenDetachResult, error)
}

// HeldScreenHandlers builds the methods that need only the holder.
func HeldScreenHandlers(state *server.DaemonState, holder func() types.PtyHolder, queueBytes func() int64) HeldScreenHandlerSet {
	return HeldScreenHandlerSet{
		PeerAttachScreen: func(ctx context.Context, params wire.PeerAttachScreenParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.PeerAttachScreenResult, error) {
			db := state.Store.Get()
			if _, err := RequireOriginPeer(ctx, db, request, params.Key); err != nil {
				return wire.PeerAttachScreenResult{}, err
			}
			agent, err := processplace.PlaceHere(ctx, db, params.Key)
			if err != nil {
				return wire.PeerAttachScreenResult{}, err
			}
			terminal := types.AgentHeldTerminal{Agent: agent}
			if err := AttachHeld(holder(), request.Screens, terminal, ScreenSize{Cols: params.Cols, Rows: params.Rows}, queueBytes(), nil); err != nil {
				return wire.PeerAttachScreenResult{}, err
			}
			return wire.PeerAttachScreenResult{Ok: true}, nil
		},
		ScreenInput: func(ctx context.Context, params wire.ScreenInputParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenInputResult, error) {
			source, err := attachedSource(request.Screens, params.Key)
			if err != nil {
				return wire.ScreenInputResult{}, err
			}
			if err := awaitScreen(ctx, source.Input(params.Data)); err != nil {
				return wire.ScreenInputResult{}, err
			}
			return wire.ScreenInputResult{Ok: true}, nil
		},
		ScreenResize: func(ctx context.Context, params wire.ScreenResizeParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.ScreenResizeResult, error) {
			source, err := attachedSource(request.Screens, params.Key)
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

// ScreenHandlerSet is every screen method.
type ScreenHandlerSet struct {
	HeldScreenHandlerSet
	AttachScreen func(ctx context.Context, params wire.AttachScreenParams, emit types.RpcEventEmitter, request types.RpcRequestContext) (wire.AttachScreenResult, error)
}

// ScreenHandlers builds the screen methods: streaming from `holder` when the agent runs here, and
// over its host's link when it runs there.
func ScreenHandlers(state *server.DaemonState, holder func() types.PtyHolder) ScreenHandlerSet {
	queueBytes := func() int64 {
		settings, err := state.Services.Settings.Current()
		if err != nil {
			return 0
		}
		return settings.Attach.QueueBytes
	}
	return ScreenHandlerSet{
		HeldScreenHandlerSet: HeldScreenHandlers(state, holder, queueBytes),
		AttachScreen: func(ctx context.Context, params wire.AttachScreenParams, _ types.RpcEventEmitter, request types.RpcRequestContext) (wire.AttachScreenResult, error) {
			if request.Peer != nil {
				return wire.AttachScreenResult{}, errors.New("a linked host's orchd attaches with peer-attach-screen")
			}
			db := state.Store.Get()
			may, err := entities.CallerMayResolveFor(ctx, db, params.Caller, orchd.Entity{Key: params.Key})
			if err != nil {
				return wire.AttachScreenResult{}, err
			}
			if !may {
				return wire.AttachScreenResult{}, entities.RefuseForeignTarget(params.Key)
			}
			size := ScreenSize{Cols: params.Cols, Rows: params.Rows}
			return AtAgentHost(ctx, state, params.Key, AgentHostActs[wire.AttachScreenResult]{
				Here: func(_ context.Context, agent types.HereAgent) (wire.AttachScreenResult, error) {
					terminal := types.AgentHeldTerminal{Agent: agent}
					if err := AttachHeld(holder(), request.Screens, terminal, size, queueBytes(), nil); err != nil {
						return wire.AttachScreenResult{}, err
					}
					identity, err := hosts.HostIdentity()
					if err != nil {
						return wire.AttachScreenResult{}, err
					}
					return wire.AttachScreenResult{Host: identity.Name, Linked: false}, nil
				},
				There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (wire.AttachScreenResult, error) {
					source, started := hostLink.AttachScreen(ctx, params.Key, size.Cols, size.Rows, func(chunk orchd.ScreenChunk) { request.Screens.Push(params.Key, chunk) })
					request.Screens.Open(params.Key, source, queueBytes())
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
