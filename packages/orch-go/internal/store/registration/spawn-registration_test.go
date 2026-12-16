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

// readSpawnRegistrationFact reads the fact one recorded call asks for back from the store.
func readSpawnRegistrationFact(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) (any, error) {
	id := parity.Arg[string](t, call, 0)
	switch call.Fn {
	case "environmentOf":
		return s.EnvironmentOf(ctx, types.AgentId(id))
	case "originOf":
		return s.OriginOf(ctx, types.AgentId(id))
	case "projectOf":
		return s.ProjectOf(ctx, types.AgentId(id))
	case "laneOf":
		return s.LaneOf(ctx, types.AgentId(id))
	case "isWorkerAgent":
		return s.IsWorkerAgent(ctx, types.AgentId(id))
	case "readOnlyOf":
		return s.ReadOnlyOf(ctx, types.AgentId(id))
	case "holderOf":
		return s.HolderOf(ctx, types.AgentId(id))
	case "worktreeOf":
		here, err := processplace.PlaceHere(ctx, s, id)
		if err != nil {
			return nil, err
		}
		return s.WorktreeOf(ctx, here)
	default:
		t.Fatalf("unknown parity call %q", call.Fn)
		return nil, nil
	}
}

// seedSpawnHosts gives the Go store the space and the linked host the spawn registrations refer to.
func seedSpawnHosts(t *testing.T, ctx context.Context, s *store.Store, hostB orchd.HostIdentity) {
	if err := s.InsertSpace(ctx, "space-a", "alpha", "", 1); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureHost(ctx, hostB, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BindHostName(ctx, "beta", hostB, 3); err != nil {
		t.Fatal(err)
	}
}

// registerSpawnFixtures writes the spawn and hosted registrations the TypeScript parity script records.
func registerSpawnFixtures(t *testing.T, ctx context.Context, s *store.Store, here, hostB orchd.HostIdentity) {
	if _, err := registration.RegisterSpawnedAgent(ctx, s, types.SpawnRegistration{
		Form: types.FormIdTui, Key: "agent-one", HarnessID: "claude", BackendID: orchd.Some("tmux"), Placed: true, Handle: orchd.Some("%1"),
		Cwd: "/work/one", Project: orchd.Some("/work/one-proj"), Name: "one", Space: "space-a", Model: "opus", Thinking: orchd.Some(types.ThinkingLevel("high")),
		Extension: orchd.Some("pi-ext"), Worktree: &types.AgentWorktree{Path: "/work/one-wt", Branch: "one-branch", Base: "main", Provider: orchd.Git},
		ReadOnly: &types.ReadOnly{Out: orchd.Some("/work/out-one")}, Worker: true, Lane: orchd.Some(types.Lane("build")),
		Origin: &types.AgentOrigin{AskedBy: orchd.HostId(hostB.Id)}, Process: orchd.HostedProcess{Host: here.Id, Pid: 4242, StartToken: orchd.Some("tok-1")}, Now: orchd.Some(10.0),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := registration.RegisterSpawnedAgent(ctx, s, types.SpawnRegistration{
		Form: types.FormIdOneshot, Key: "agent-two", HarnessID: "claude", Placed: false, Cwd: "/work/two", Name: "two", Model: "sonnet",
		Spawner: orchd.Some("agent-one"), Process: orchd.HostedProcess{Host: here.Id, Pid: 4243}, Now: orchd.Some(11.0),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := registration.RegisterSpawnedAgent(ctx, s, types.SpawnRegistration{
		Form: types.FormIdServer, Key: "agent-three", HarnessID: "claude", Placed: false, Cwd: "/work/three", Name: "three", Model: "opus",
		Owner: "agent-one", ReadOnly: &types.ReadOnly{},
		Process: orchd.HostedProcess{Host: here.Id, Pid: 4244}, Now: orchd.Some(12.0),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := registration.RegisterHostedAgent(ctx, s, types.HostedSpawnRegistration{
		Form: types.FormIdAcp, Key: "agent-b", HarnessID: "claude", Cwd: "/work/b", Project: "/work/b-proj", Name: "b",
		Model: "sonnet", Thinking: orchd.Some(types.ThinkingLevel("low")), Spawner: orchd.Some("agent-one"), Now: orchd.Some(13.0),
		Host: hostB,
	}); err != nil {
		t.Fatal(err)
	}
}

// compareSpawnRegistrationCalls checks the Go store's recorded calls against the TypeScript store's, call for call.
func compareSpawnRegistrationCalls(t *testing.T, calls []parity.Call, goCalls []parity.Call) {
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

func TestSpawnRegistrationParity(t *testing.T) {
	ctx := t.Context()
	tsDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/store/spawn-registration.ts", tsDir)
	s, err := store.Open(ctx, tsDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		got, err := readSpawnRegistrationFact(t, ctx, s, call)
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, got)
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
	hostB := orchd.HostIdentity{Id: "host-b", Name: "beta", Os: "linux"}
	seedSpawnHosts(t, ctx, goStore, hostB)
	registerSpawnFixtures(t, ctx, goStore, here, hostB)
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}

	goCalls := parity.Calls(t, "scripts/parity/store/spawn-registration.ts", goDir, "--read-only")
	compareSpawnRegistrationCalls(t, calls, goCalls)
}
