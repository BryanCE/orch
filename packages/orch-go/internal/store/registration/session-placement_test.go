package registration_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/registration"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// sessionFor is the session input the TypeScript parity script builds: its process, harness, cwd and label are
// fixed, and only the placement fields and the time change.
func sessionFor(here orchd.HostIdentity, now float64, plexerID, handle, space orchd.Optional[string]) types.SessionAgentInput {
	return types.SessionAgentInput{
		Pid: 1, StartToken: "tok-1", HarnessID: "claude", Cwd: "/work", Label: "session", Host: here,
		PlexerID: plexerID, Handle: handle, Space: space, Now: now,
	}
}

// checkSessionPlacementCall reads one recorded call back from the store and compares it with what TypeScript recorded.
func checkSessionPlacementCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	switch call.Fn {
	case "environmentOf":
		id := parity.Arg[string](t, call, 0)
		got, err := s.EnvironmentOf(ctx, types.AgentId(id))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	case "paneOf":
		id := parity.Arg[string](t, call, 0)
		here, err := processplace.PlaceHere(ctx, s, id)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.PaneOf(ctx, here)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
	default:
		t.Fatalf("unknown parity call %q", call.Fn)
	}
}

// seedSessionPlacementStore registers the harness, plexer, spaces and agents the placement steps run against.
func seedSessionPlacementStore(t *testing.T, ctx context.Context, s *store.Store, here orchd.HostIdentity) {
	hostB := orchd.HostIdentity{Id: "host-b", Name: "beta", Os: "linux"}
	if err := s.EnsureHarness(ctx, "claude", "claude", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsurePlexer(ctx, "tmux", "tmux", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertSpace(ctx, "space-a", "alpha", "", 1); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertSpace(ctx, "space-b", "beta", "", 2); err != nil {
		t.Fatal(err)
	}
	for _, agent := range []struct {
		id   types.AgentId
		host orchd.HostIdentity
		cwd  string
		name string
		at   float64
	}{
		{"agent-one", here, "/work/one", "one", 3},
		{"agent-two", here, "/work/two", "two", 4},
		{"agent-b", hostB, "/work/b", "b", 5},
	} {
		if _, err := s.InsertAgent(ctx, types.AgentInput{ID: agent.id, HarnessID: "claude", Host: agent.host, Cwd: agent.cwd, Name: agent.name, CreatedAt: agent.at}); err != nil {
			t.Fatal(err)
		}
	}
}

// placeSessionPlacementSteps runs the session placements the TypeScript parity script records, in order.
func placeSessionPlacementSteps(t *testing.T, ctx context.Context, s *store.Store, here orchd.HostIdentity) {
	for _, step := range []struct {
		id      types.AgentId
		session types.SessionAgentInput
	}{
		{"agent-one", sessionFor(here, 10, orchd.Some("tmux"), orchd.Some("%1"), orchd.Some("space-a"))},
		{"agent-one", sessionFor(here, 11, orchd.Some("zellij"), orchd.Some("%2"), orchd.Some("space-b"))},
		{"agent-two", sessionFor(here, 12, orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.Some("space-a"))},
		{"agent-two", sessionFor(here, 13, orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.Some("space-a"))},
		{"agent-b", sessionFor(here, 14, orchd.Some("tmux"), orchd.Some("%9"), orchd.Some("space-b"))},
		{"agent-two", sessionFor(here, 15, orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.Optional[string]{})},
	} {
		if err := registration.PlaceSession(ctx, s, step.id, step.session); err != nil {
			t.Fatal(err)
		}
	}
}

// compareSessionPlacementCalls checks the Go store's recorded calls against the TypeScript store's, call for call.
func compareSessionPlacementCalls(t *testing.T, calls []parity.Call, goCalls []parity.Call) {
	if len(goCalls) != len(calls) {
		t.Fatalf("Go store returned %d calls; TypeScript store returned %d", len(goCalls), len(calls))
	}
	for i := range calls {
		if calls[i].Fn != goCalls[i].Fn {
			t.Fatalf("call %d = %q, want %q", i, goCalls[i].Fn, calls[i].Fn)
		}
		parity.Same(t, calls[i], goCalls[i].Result)
	}
}

func TestSessionPlacementParity(t *testing.T) {
	ctx := t.Context()
	tsDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/session-placement.ts", tsDir)
	s, err := store.Open(ctx, tsDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		checkSessionPlacementCall(t, ctx, s, call)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	goStore, err := store.Open(ctx, goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	here, err := hosts.HostIdentity()
	if err != nil {
		t.Fatal(err)
	}
	seedSessionPlacementStore(t, ctx, goStore, here)
	placeSessionPlacementSteps(t, ctx, goStore, here)
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}

	goCalls := parity.Calls(t, "scripts/parity/store/session-placement.ts", goDir, "--read-only")
	compareSessionPlacementCalls(t, calls, goCalls)
}
