package handlers_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestReportedStateOfAnAgentThatReportedNothing(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	got, err := handlers.XReportedState(ctx, state, "agent-a")
	if err != nil || got.Set {
		t.Fatalf("reportedState = %v, %v", got, err)
	}
}

// waitTestLink is an agent link that takes nothing and does nothing when pushed to.
type waitTestLink struct{}

func (*waitTestLink) Takes() []types.BridgeAction { return nil }
func (*waitTestLink) Push(orchd.BridgeDelivery)   {}
func (*waitTestLink) Abort() func()               { return nil }
func (*waitTestLink) Reset() func() error         { return nil }
func (*waitTestLink) Close()                      {}

// waitOutcome is what a held wait answered.
type waitOutcome struct {
	result wire.AgentWaitResult
	err    error
}

// waitAsync holds waitHere in its own goroutine, so a test can change what it waits on while it holds.
func waitAsync(ctx context.Context, state *server.DaemonState, key string, until orchd.WaitUntil, timeoutMs int64) <-chan waitOutcome {
	outcome := make(chan waitOutcome, 1)
	go func() {
		result, err := handlers.XWaitHere(ctx, state, key, until, timeoutMs)
		outcome <- waitOutcome{result: result, err: err}
	}()
	return outcome
}

// untilResult is the wait for a stored result of an agent.
func untilResult(t *testing.T) orchd.WaitUntil {
	t.Helper()
	until, err := orchd.NewWaitUntilResult(orchd.WaitUntilResult{Kind: orchd.WaitUntilResultKindResult})
	if err != nil {
		t.Fatal(err)
	}
	return until
}

// untilRegistered is the wait for an agent's row to exist.
func untilRegistered(t *testing.T) orchd.WaitUntil {
	t.Helper()
	until, err := orchd.NewWaitUntilRegistered(orchd.WaitUntilRegistered{Kind: orchd.Registered})
	if err != nil {
		t.Fatal(err)
	}
	return until
}

// untilBridgeUp is the wait for an agent whose bridge is attached.
func untilBridgeUp(t *testing.T) orchd.WaitUntil {
	t.Helper()
	until, err := orchd.NewWaitUntilUp(orchd.WaitUntilUp{Kind: orchd.WaitUntilUpKindUp, Startup: orchd.Bridge})
	if err != nil {
		t.Fatal(err)
	}
	return until
}

func TestWaitHereResultResolvesOnceAResultIsStored(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	leaseTestAgent(ctx, t, state.Store.Get(), "agent-result", orchd.Optional[string]{})
	waited := waitAsync(ctx, state, "agent-result", untilResult(t), 2000)
	dispatchID := "dispatch-1"
	if _, err := server.AcceptResultReport(ctx, state, state.Directory, state.Store.Get(), "agent-result", types.ResultReport{Text: "done", FinishedAt: 1, DispatchId: orchd.PatchSet(dispatchID)}, 1); err != nil {
		t.Fatal(err)
	}
	if got := <-waited; got.err != nil || !got.result.Reached {
		t.Fatalf("WaitHere(result) = %+v, %v; want reached", got.result, got.err)
	}
}

func TestWaitHereRegisteredResolvesForAnAgentThatExistsOnly(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	leaseTestAgent(ctx, t, state.Store.Get(), "agent-registered", orchd.Optional[string]{})
	got, err := handlers.XWaitHere(ctx, state, "agent-registered", untilRegistered(t), 2000)
	if err != nil || !got.Reached {
		t.Fatalf("WaitHere(registered) for an agent that exists = %+v, %v; want reached", got, err)
	}
	got, err = handlers.XWaitHere(ctx, state, "agent-missing", untilRegistered(t), 0)
	if err != nil || got.Reached {
		t.Fatalf("WaitHere(registered) for an agent that does not exist = %+v, %v; want not reached", got, err)
	}
}

func TestWaitAnywhereRegisteredAnswersWithoutACallerCheck(t *testing.T) {
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	leaseTestAgent(ctx, t, state.Store.Get(), "agent-anywhere", orchd.Optional[string]{})
	got, err := handlers.WaitAnywhere(ctx, state, wire.AgentWaitParams{Caller: orchd.Caller{Pid: 1}, Target: "agent-anywhere", Until: untilRegistered(t), TimeoutMs: 2000})
	if err != nil || !got.Reached {
		t.Fatalf("WaitAnywhere(registered) = %+v, %v; want reached", got, err)
	}
}

func TestWaitHereBridgeUpResolvesOnceALinkAttaches(t *testing.T) {
	dir := t.TempDir()
	reg, err := settings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	ctx, state := servertest.IdleState(t.Context(), t, dir)
	version := float64(settings.SETTINGS_SCHEMA)
	runtime := string(orchd.Node)
	textBytes, err := json.Marshal(types.SettingsFile{SchemaVersion: orchd.Some(version), Runtime: orchd.Some(runtime)})
	if err != nil {
		t.Fatal(err)
	}
	text := string(textBytes)
	manager := settings.InMemorySettingsManager(reg, orchd.Some(text), settings.SettingsPath(dir))
	state.Services.Settings = settings.GlobalSettingsView(manager)
	state.Services.SettingsHandler = settings.CreateSettingsHandler(reg, manager, func(string) {})
	state.Services.SettingsFor = state.Services.SettingsHandler.ForProject
	state.Services.Logger = logtest.Discard{}
	db := state.Store.Get()
	leaseTestAgent(ctx, t, db, "agent-bridge", orchd.Optional[string]{})
	link := &waitTestLink{}
	t.Cleanup(func() { state.Links.DetachLink(ctx, db, state.Presence, "agent-bridge", link) })
	waited := waitAsync(ctx, state, "agent-bridge", untilBridgeUp(t), 2000)
	attached, err := state.Links.AttachLink(ctx, db, state.Presence, "agent-bridge", link)
	if err != nil {
		t.Fatal(err)
	}
	server.AgentStatusChanged(state, attached)
	if got := <-waited; got.err != nil || !got.result.Reached {
		t.Fatalf("WaitHere(up, bridge) = %+v, %v; want reached", got.result, got.err)
	}
}
