package registration

import (
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func ptrTo[T any](value T) *T {
	return &value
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
		id := parity.Arg[string](t, call, 0)
		switch call.Fn {
		case "environmentOf":
			got, err := s.EnvironmentOf(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "originOf":
			got, err := s.OriginOf(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "projectOf":
			got, err := s.ProjectOf(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "laneOf":
			got, err := s.LaneOf(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "isWorkerAgent":
			got, err := s.IsWorkerAgent(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "readOnlyOf":
			got, err := s.ReadOnlyOf(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "holderOf":
			got, err := s.HolderOf(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		case "worktreeOf":
			here, err := processplace.PlaceHere(ctx, s, id)
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.WorktreeOf(ctx, here)
			if err != nil {
				t.Fatal(err)
			}
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity call %q", call.Fn)
		}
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
	if err := goStore.InsertSpace(ctx, "space-a", "alpha", "", 1); err != nil {
		t.Fatal(err)
	}
	if err := goStore.EnsureHost(ctx, hostB, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := goStore.BindHostName(ctx, "beta", hostB, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterSpawnedAgent(ctx, goStore, types.SpawnRegistration{
		Form: types.FormIdTui, Key: "agent-one", HarnessID: "claude", BackendID: orchd.Some("tmux"), Placed: true, Handle: orchd.Some("%1"),
		Cwd: "/work/one", Project: orchd.Some("/work/one-proj"), Name: "one", Space: "space-a", Model: "opus", Thinking: orchd.Some(types.ThinkingLevel("high")),
		Extension: orchd.Some("pi-ext"), Worktree: &types.AgentWorktree{Path: "/work/one-wt", Branch: "one-branch", Base: "main", Provider: orchd.Git},
		ReadOnly: &types.ReadOnly{Out: ptrTo("/work/out-one")}, Worker: true, Lane: orchd.Some(types.Lane("build")),
		Origin: &types.AgentOrigin{AskedBy: orchd.HostId(hostB.Id)}, Process: orchd.HostedProcess{Host: here.Id, Pid: 4242, StartToken: ptrTo("tok-1")}, Now: orchd.Some(10.0),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterSpawnedAgent(ctx, goStore, types.SpawnRegistration{
		Form: types.FormIdOneshot, Key: "agent-two", HarnessID: "claude", Placed: false, Cwd: "/work/two", Name: "two", Model: "sonnet",
		Spawner: orchd.Some("agent-one"), Process: orchd.HostedProcess{Host: here.Id, Pid: 4243, StartToken: nil}, Now: orchd.Some(11.0),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterSpawnedAgent(ctx, goStore, types.SpawnRegistration{
		Form: types.FormIdServer, Key: "agent-three", HarnessID: "claude", Placed: false, Cwd: "/work/three", Name: "three", Model: "opus",
		Owner: "agent-one", ReadOnly: &types.ReadOnly{Out: nil},
		Process: orchd.HostedProcess{Host: here.Id, Pid: 4244, StartToken: nil}, Now: orchd.Some(12.0),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := RegisterHostedAgent(ctx, goStore, types.HostedSpawnRegistration{
		Form: types.FormIdAcp, Key: "agent-b", HarnessID: "claude", Cwd: "/work/b", Project: "/work/b-proj", Name: "b",
		Model: "sonnet", Thinking: orchd.Some(types.ThinkingLevel("low")), Spawner: orchd.Some("agent-one"), Now: orchd.Some(13.0),
		Host: hostB,
	}); err != nil {
		t.Fatal(err)
	}
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}

	goCalls := parity.Calls(t, "scripts/parity/store/spawn-registration.ts", goDir, "--read-only")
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
