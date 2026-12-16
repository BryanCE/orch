package store_test

import (
	"bytes"
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const intervalRowsScript = "scripts/parity/store/interval-rows.ts"

// TestIntervalRowsParity runs both directions. First, the script seeds a store and records what every reader
// returns and what each refused write returns; the Go functions, run on that store, must return the same.
// Second, a fresh store gets the same writes from Go, and the script's read-only run over it must record the
// same calls.
func TestIntervalRowsParity(t *testing.T) {
	ctx := t.Context()

	seeded := t.TempDir()
	calls := parity.Calls(t, intervalRowsScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	for _, call := range calls {
		replayIntervalCall(t, ctx, s, call)
	}

	local := hostOf(t, calls)
	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedIntervalRows(t, written, local)
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	again := parity.Calls(t, intervalRowsScript, fresh, "--read-only")
	if len(again) != len(calls) {
		t.Fatalf("the read-only run recorded %d calls, the seeded run %d", len(again), len(calls))
	}
	for i, call := range calls {
		if again[i].Fn != call.Fn || !bytes.Equal(again[i].Result, call.Result) {
			t.Errorf("call %d (%s) differs over the Go-written store:\nseeded: %s\nread:   %s", i, call.Fn, call.Result, again[i].Result)
		}
	}
}

// replayIntervalCall routes one recorded interval call to the reader or the writer that answers it.
func replayIntervalCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "hostIdentity":
		// The machine's own identity. The second direction takes it from this call and writes it itself.
	case "setAgentPlexer", "recordCallerProcessIn":
		replayIntervalWriteCall(t, ctx, s, call)
	default:
		replayIntervalReadCall(t, ctx, s, call)
	}
}

// replayIntervalReadCall runs a recorded interval reader and checks what it returned.
func replayIntervalReadCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "agentLocation":
		location, err := s.AgentLocation(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, location, err)
	case "agentLocations":
		locations, err := s.AgentLocations(ctx)
		sameOrError(t, call, locations, err)
	case "currentProcess":
		process, err := s.CurrentProcess(ctx, types.HereAgent{ID: types.AgentId(parity.Arg[string](t, call, 0))})
		sameOrError(t, call, process, err)
	case "callerProcess":
		process, err := s.CallerProcess(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, process, err)
	case "currentProcesses":
		processes, err := s.CurrentProcesses(ctx)
		sameOrError(t, call, processes, err)
	case "currentHandle":
		handle, err := s.CurrentHandle(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, handle, err)
	case "currentSpace":
		space, err := s.CurrentSpace(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, space, err)
	case "currentTuning":
		tuning, err := s.CurrentTuning(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, tuning, err)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

// replayIntervalWriteCall runs a recorded interval write that the script refuses, and checks the refusal.
func replayIntervalWriteCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "setAgentPlexer":
		err := s.SetAgentPlexer(ctx, types.HereAgent{ID: types.AgentId(parity.Arg[types.BackendId](t, call, 0))}, parity.Arg[types.BackendId](t, call, 1))
		sameOrError(t, call, nil, err)
	case "recordCallerProcessIn":
		err := s.Atomically(ctx, func(ctx context.Context) error {
			return store.RecordCallerProcess(ctx, s.DB(), parity.Arg[types.AgentId](t, call, 0), 30, orchd.HostedProcess{
				Host: orchd.HostId(parity.Arg[string](t, call, 1)),
				Pid:  parity.Arg[int64](t, call, 2),
			})
		})
		sameOrError(t, call, nil, err)
	}
}

// seedIntervalRows writes the rows the interval script's seed writes, in the same order, with the same ids
// and times. agent-rows.go owns harnesses, plexers, agents and spaces, so those rows are plain INSERTs here,
// and the agent_hosts rows go through openLocation. The interval writes go through the Go writers.
func seedIntervalRows(t *testing.T, s *store.Store, local orchd.HostIdentity) {
	t.Helper()
	ctx := t.Context()
	far := orchd.HostIdentity{Id: "far-host", Name: "far", Os: orchd.HostOsLinux}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := s.DB().Exec(ctx, store.Stmt(query, args...))
		must(err)
	}
	// agent-rows.go owns harnesses, plexers, agents and their hosts.
	exec("INSERT INTO harnesses (id, name, enabled_at) VALUES (?, ?, ?)", "pi", "pi", 1)
	exec("INSERT INTO plexers (id, name, enabled_at) VALUES (?, ?, ?)", "tmux", "tmux", 1)
	agent := func(id string, spawnedBy any, host orchd.HostIdentity, cwd string, createdAt int64) {
		t.Helper()
		must(s.EnsureHost(ctx, host, createdAt))
		exec("INSERT INTO agents (id, spawned_by, root_agent_id, harness_id, name, label, kind, session_token, claimed_at, created_at) VALUES (?, ?, 'lead', 'pi', ?, NULL, 'agent', NULL, NULL, ?)", id, spawnedBy, id, createdAt)
		must(s.Atomically(ctx, func(ctx context.Context) error {
			return store.OpenLocation(ctx, s.DB(), types.AgentId(id), createdAt, host.Id, cwd)
		}))
	}
	agent("lead", nil, local, "/work/lead", 1)
	agent("worker-a", "lead", local, "/work/worker-a", 2)
	agent("remote-b", "lead", far, "/srv/remote-b", 3)
	// agent-rows.go owns spaces.
	exec("INSERT INTO spaces (id, name, created_by, created_at) VALUES (?, ?, NULL, ?)", "space-1", "Main", 4)

	worker := types.HereAgent{ID: "worker-a", Host: local.Id}
	lead := types.HereAgent{ID: "lead", Host: local.Id}
	must(s.RecordProcess(ctx, worker, 5, types.ProcessInstance{Pid: 4242, StartToken: orchd.Some("tok-a")}))
	must(s.SetHandle(ctx, worker, 6, "pane-7"))
	must(s.SetAgentPlexer(ctx, worker, "tmux"))
	must(s.SetSpace(ctx, "worker-a", 7, "space-1"))
	must(s.SetTuning(ctx, "worker-a", 8, types.TuningValues{Model: "m-1", Thinking: orchd.Some("high")}))
	must(s.SetTuning(ctx, "lead", 9, types.TuningValues{Model: "m-2"}))
	must(s.SetTuning(ctx, "lead", 9, types.TuningValues{Model: "m-3", Thinking: orchd.Some("low")}))
	must(s.SetForm(ctx, "worker-a", 10, types.FormIdTui))
	must(s.SetForm(ctx, "worker-a", 11, types.FormIdOneshot))
	must(s.SetSpace(ctx, "lead", 12, "space-1"))
	must(s.ClearSpace(ctx, "lead", 13))
	must(s.SetHandle(ctx, lead, 14, "pane-1"))
	must(s.SetAgentPlexer(ctx, lead, "tmux"))
	must(s.RecordProcess(ctx, lead, 15, types.ProcessInstance{Pid: 111}))
	must(s.RecordProcess(ctx, lead, 17, types.ProcessInstance{Pid: 777, StartToken: orchd.Some("tok-lead")}))
	must(s.EndProcess(ctx, lead, 18))
	must(s.RecordProcess(ctx, lead, 19, types.ProcessInstance{Pid: 778}))
	must(s.Atomically(ctx, func(ctx context.Context) error {
		return store.Relocate(ctx, s.DB(), "worker-a", 20, far.Id, "/srv/worker-a")
	}))
	must(s.Atomically(ctx, func(ctx context.Context) error {
		return store.Relocate(ctx, s.DB(), "lead", 21, local.Id, "/work/lead-moved")
	}))
}
