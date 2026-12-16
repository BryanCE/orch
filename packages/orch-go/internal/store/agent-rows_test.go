package store_test

import (
	"bytes"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const agentRowsScript = "scripts/parity/store/agent-rows.ts"

// TestAgentRowsParity runs both directions. First, the script seeds a store and records what every reader returns
// and what each refused write returns; the Go functions, run on that store, must return the same. Second, a fresh
// store gets the same writes from Go, and the script's read-only run over it must record the same calls.
func TestAgentRowsParity(t *testing.T) {
	ctx := t.Context()

	seeded := t.TempDir()
	calls := parity.Calls(t, agentRowsScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	for _, call := range calls {
		checkAgentRowsCall(t, s, call)
	}
	replayAgentRowsOverGo(t, calls)
}

// checkAgentRowsCall runs the Go reader or writer that one recorded call names, and compares its result with the call.
func checkAgentRowsCall(t *testing.T, s *store.Store, call parity.Call) {
	t.Helper()
	if checkAgentLookup(t, s, call) || checkAgentHostLookup(t, s, call) || checkAgentWrite(t, s, call) {
		return
	}
	t.Fatalf("unknown parity function %q", call.Fn)
}

// checkAgentLookup runs a recorded read of one agent or of a set of agents, and reports whether it named one.
func checkAgentLookup(t *testing.T, s *store.Store, call parity.Call) bool {
	t.Helper()
	ctx := t.Context()
	switch call.Fn {
	case "hostIdentity":
		// The machine's own identity. The second direction takes it from this call and writes it itself.
	case "agentById":
		row, err := s.AgentByID(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, row, err)
	case "agentHost":
		location, err := s.AgentHost(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, location, err)
	case "originOf":
		origin, err := s.OriginOf(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, origin, err)
	case "projectOf":
		project, err := s.ProjectOf(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, project, err)
	case "childrenOf":
		rows, err := s.ChildrenOf(ctx, parity.Arg[string](t, call, 0))
		sameOrError(t, call, rows, err)
	case "packMembers":
		rows, err := s.PackMembers(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, rows, err)
	case "worktreeOf":
		worktree, err := s.WorktreeOf(ctx, parity.Arg[types.HereAgent](t, call, 0))
		sameOrError(t, call, worktree, err)
	case "liveAgents":
		rows, err := s.LiveAgents(ctx)
		sameOrError(t, call, rows, err)
	default:
		return false
	}
	return true
}

// checkAgentHostLookup runs a recorded read by host, process or identity, and reports whether it named one.
func checkAgentHostLookup(t *testing.T, s *store.Store, call parity.Call) bool {
	t.Helper()
	ctx := t.Context()
	switch call.Fn {
	case "askingHostNames":
		names, err := s.AskingHostNames(ctx)
		sameOrError(t, call, names, err)
	case "hostsRunningLiveAgents":
		hosts, err := s.HostsRunningLiveAgents(ctx, parity.Arg[orchd.HostId](t, call, 0))
		sameOrError(t, call, hosts, err)
	case "liveProcessPids":
		pids, err := s.LiveProcessPids(ctx, parity.Arg[orchd.HostId](t, call, 0))
		sameOrError(t, call, pids, err)
	case "hostById":
		host, err := s.HostByID(ctx, parity.Arg[orchd.HostId](t, call, 0))
		sameOrError(t, call, host, err)
	case "agentIdBySessionToken":
		id, err := s.AgentIDBySessionToken(ctx, parity.Arg[string](t, call, 0))
		sameOrError(t, call, id, err)
	case "agentIdByProcess":
		id, err := s.AgentIDByProcess(ctx, parity.Arg[orchd.HostedProcess](t, call, 0))
		sameOrError(t, call, id, err)
	case "isLiveAgentIdentity":
		live, err := s.IsLiveAgentIdentity(ctx, parity.Arg[json.RawMessage](t, call, 0))
		sameOrError(t, call, live, err)
	default:
		return false
	}
	return true
}

// checkAgentWrite runs a recorded writer of agent rows, and reports whether it named one.
func checkAgentWrite(t *testing.T, s *store.Store, call parity.Call) bool {
	t.Helper()
	ctx := t.Context()
	switch call.Fn {
	case "insertAgent":
		row, err := s.InsertAgent(ctx, parity.Arg[types.AgentInput](t, call, 0))
		sameOrError(t, call, row, err)
	case "claimAgent":
		claim, err := s.ClaimAgent(ctx, parity.Arg[types.AgentId](t, call, 0), parity.Arg[string](t, call, 1), parity.Arg[int64](t, call, 2))
		sameOrError(t, call, claim, err)
	case "reclaimAgent":
		sameOrError(t, call, nil, s.ReclaimAgent(ctx, parity.Arg[types.AgentId](t, call, 0)))
	case "setHarness":
		sameOrError(t, call, nil, s.SetHarness(ctx, parity.Arg[types.AgentId](t, call, 0), parity.Arg[types.AdapterId](t, call, 1), parity.Arg[int64](t, call, 2)))
	case "renameAgent":
		renamed, err := s.RenameAgent(ctx, parity.Arg[types.AgentId](t, call, 0), parity.Arg[string](t, call, 1))
		sameOrError(t, call, renamed, err)
	case "getOrCreateSessionAgent":
		registration, err := s.GetOrCreateSessionAgent(ctx, parity.Arg[types.SessionAgentInput](t, call, 0))
		sameOrError(t, call, registration, err)
	default:
		return false
	}
	return true
}

// replayAgentRowsOverGo writes the seed through the Go writers into a fresh store, and checks that the script's
// read-only run over that store records the same calls.
func replayAgentRowsOverGo(t *testing.T, calls []parity.Call) {
	t.Helper()
	ctx := t.Context()
	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedAgentRows(t, written, hostOf(t, calls))
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	again := parity.Calls(t, agentRowsScript, fresh, "--read-only")
	if len(again) != len(calls) {
		t.Fatalf("the read-only run recorded %d calls, the seeded run %d", len(again), len(calls))
	}
	for i, call := range calls {
		if again[i].Fn != call.Fn || !bytes.Equal(again[i].Result, call.Result) {
			t.Errorf("call %d (%s) differs over the Go-written store:\nseeded: %s\nread:   %s", i, call.Fn, call.Result, again[i].Result)
		}
	}
}

// seedAgentRows writes the rows the script's seed writes, in the same order, with the same ids and times, through
// the Go writers. The session registrations mint their ids here, so the script never prints one: each session is
// ended before the readers run.
func seedAgentRows(t *testing.T, s *store.Store, local orchd.HostIdentity) {
	t.Helper()
	ctx := t.Context()
	// agentRowsFar is the host the script's remote agent and session run on.
	agentRowsFar := orchd.HostIdentity{Id: "far-host", Name: "far", Os: orchd.HostOsLinux}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	int64Ptr := func(value int64) *int64 { return &value }
	insert := func(input types.AgentInput) {
		t.Helper()
		_, err := s.InsertAgent(ctx, input)
		must(err)
	}
	register := func(input types.SessionAgentInput) string {
		t.Helper()
		registration, err := s.GetOrCreateSessionAgent(ctx, input)
		must(err)
		return string(registration.ID)
	}

	must(s.EnsureHarness(ctx, "pi", "pi", int64Ptr(1)))
	must(s.EnsurePlexer(ctx, "tmux", "tmux", int64Ptr(1)))
	insert(types.AgentInput{ID: "lead", HarnessID: "pi", Host: local, Cwd: "/work/lead", Name: "lead", Label: orchd.Some("Lead"), CreatedAt: 1})
	insert(types.AgentInput{ID: "worker-a", SpawnedBy: orchd.Some("lead"), HarnessID: "pi", Host: local, Cwd: "/work/worker-a", Name: "worker-a", CreatedAt: 2})
	insert(types.AgentInput{ID: "worker-b", SpawnedBy: orchd.Some("lead"), HarnessID: "pi", Host: local, Cwd: "/work/worker-b", Name: "worker-b", CreatedAt: 3})
	insert(types.AgentInput{ID: "worker-c", SpawnedBy: orchd.Some("lead"), HarnessID: "pi", Host: agentRowsFar, Cwd: "/srv/worker-c", Name: "worker-c", CreatedAt: 4})
	_, err := s.ClaimAgent(ctx, "worker-a", "token-a", 5)
	must(err)
	_, err = s.ClaimAgent(ctx, "worker-b", "token-b", 6)
	must(err)
	must(s.ReclaimAgent(ctx, "worker-b"))
	must(s.SetHarness(ctx, "worker-b", "claude", 7))
	must(s.SetWorktree(ctx, types.HereAgent{ID: "worker-a", Host: local.Id}, types.AgentWorktree{
		Path: "/work/wt-a", Branch: "orch/worker-a", Base: "main", Provider: orchd.Git,
	}))
	must(s.SetOrigin(ctx, "worker-b", types.AgentOrigin{AskedBy: orchd.HostId(agentRowsFar.Id), Spawner: orchd.Some("lead")}))
	must(s.SetProject(ctx, "worker-a", "/work/project-1"))
	must(s.SetProject(ctx, "worker-a", "/work/project-2"))
	_, err = s.RenameAgent(ctx, "worker-b", "worker-bee")
	must(err)
	must(s.EndAgent(ctx, "worker-b", 20, "lead"))

	first := register(types.SessionAgentInput{
		Pid: 100, StartToken: "start-100", SessionToken: orchd.Some("sess-1"), HarnessID: "pi", Cwd: "/work/session", Label: "Session",
		Host: local, PlexerID: orchd.Some("tmux"), PlexerVersion: orchd.Some("3.4"), Now: 30,
	})
	register(types.SessionAgentInput{Pid: 101, StartToken: "start-101", SessionToken: orchd.Some("sess-1"), HarnessID: "pi", Cwd: "/work/session", Label: "Session 2", Host: local, Now: 31})
	register(types.SessionAgentInput{Pid: 101, StartToken: "start-101", SessionToken: orchd.Some("sess-2"), HarnessID: "pi", Cwd: "/work/session", Label: "Session 3", Host: local, Now: 32})
	register(types.SessionAgentInput{Pid: 7, StartToken: "start-r", SessionToken: orchd.Some("sess-2"), HarnessID: "pi", Cwd: "/srv/session", Label: "Session 3", Host: agentRowsFar, Now: 33})
	bare := register(types.SessionAgentInput{Pid: 200, StartToken: "start-200", HarnessID: "pi", Cwd: "/work/bare", Label: "Bare", Host: local, Now: 34})
	operator := register(types.SessionAgentInput{Pid: 300, StartToken: "start-300", HarnessID: "cli", Cwd: "/work/op", Label: "Operator", Host: local, Now: 35})
	must(s.EndAgent(ctx, types.AgentId(first), 40, ""))
	must(s.EndAgent(ctx, types.AgentId(bare), 41, ""))
	must(s.EndAgent(ctx, types.AgentId(operator), 42, ""))
}

func TestEndingAnAgentClosesItsOpenQuestion(t *testing.T) {
	ctx := t.Context()
	s, err := store.Open(ctx, t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	version := int64(1)
	host := orchd.HostIdentity{Id: "here", Name: "here", Os: orchd.HostOsLinux}
	steps := []func() error{
		func() error { return s.EnsureHarness(ctx, "pi", "pi", &version) },
		func() error {
			_, err := s.InsertAgent(ctx, types.AgentInput{ID: "asker", HarnessID: "pi", Host: host, Cwd: "/work", Name: "asker", CreatedAt: 1})
			return err
		},
		func() error {
			return s.RecordQuestion(ctx, store.QuestionInput{ID: "q-open", AgentID: "asker", Question: "Continue?", AskedAt: 2}, false)
		},
		func() error { return s.EndAgent(ctx, "asker", 3, "") },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	pending, err := s.PendingQuestions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Errorf("an ended agent still asks: %+v", pending)
	}
}
