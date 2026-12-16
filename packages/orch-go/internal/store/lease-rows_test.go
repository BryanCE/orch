package store_test

import (
	"bytes"
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

const leaseRowsScript = "scripts/parity/store/lease-rows.ts"

// leaseHost is the host the lease script's agents run on.
var leaseHost = orchd.HostIdentity{Id: "lease-host", Name: "lease", Os: orchd.HostOsLinux}

// TestLeaseRowsParity runs both directions. First, the script seeds a store and records what every reader
// returns and what each refused write returns; the Go functions, run on that store, must return the same.
// Second, a fresh store gets the same writes from Go, and the script's read-only run over it must record
// the same calls.
func TestLeaseRowsParity(t *testing.T) {
	ctx := t.Context()

	seeded := t.TempDir()
	calls := parity.Calls(t, leaseRowsScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	for _, call := range calls {
		replayLeaseCall(t, ctx, s, call)
	}

	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedLeaseRows(t, written)
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	again := parity.Calls(t, leaseRowsScript, fresh, "--read-only")
	if len(again) != len(calls) {
		t.Fatalf("the read-only run recorded %d calls, the seeded run %d", len(again), len(calls))
	}
	for i, call := range calls {
		if again[i].Fn != call.Fn || !bytes.Equal(again[i].Result, call.Result) {
			t.Errorf("call %d (%s) differs over the Go-written store:\nseeded: %s\nread:   %s", i, call.Fn, call.Result, again[i].Result)
		}
	}
}

// replayLeaseCall routes one recorded lease call to the reader or the writer that answers it.
func replayLeaseCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "openLeaseId", "currentLease", "leaseHistory", "leasesByOrch", "holdsLease":
		replayLeaseReadCall(t, ctx, s, call)
	case "acquireLease", "releaseLease", "expireLease", "handoffLease", "adoptLease":
		replayLeaseWriteCall(t, ctx, s, call)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

// replayLeaseReadCall runs a recorded lease reader and checks what it returned.
func replayLeaseReadCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "openLeaseId":
		id, err := s.OpenLeaseID(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, id, err)
	case "currentLease":
		lease, err := s.CurrentLease(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, lease, err)
	case "leaseHistory":
		leases, err := s.LeaseHistory(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, leases, err)
	case "leasesByOrch":
		leases, err := s.LeasesByOrch(ctx, parity.Arg[types.OrchId](t, call, 0))
		sameOrError(t, call, leases, err)
	case "holdsLease":
		held, err := s.HoldsLease(ctx, parity.Arg[types.AgentId](t, call, 0), parity.Arg[string](t, call, 1))
		sameOrError(t, call, held, err)
	}
}

// replayLeaseWriteCall runs a recorded lease write and checks what it returned or refused.
func replayLeaseWriteCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "acquireLease":
		id, err := s.AcquireLease(ctx, parity.Arg[types.AgentId](t, call, 0), types.OrchId(parity.Arg[string](t, call, 1)), parity.Arg[int64](t, call, 2))
		sameOrError(t, call, id, err)
	case "releaseLease":
		err := s.ReleaseLease(ctx, parity.Arg[types.AgentId](t, call, 0), types.OrchId(parity.Arg[string](t, call, 1)), parity.Arg[int64](t, call, 2), optionalArg[int64](t, call, 3))
		sameOrError(t, call, nil, err)
	case "expireLease":
		err := s.ExpireLease(ctx, parity.Arg[types.AgentId](t, call, 0), parity.Arg[int64](t, call, 1))
		sameOrError(t, call, nil, err)
	case "handoffLease":
		id, err := s.HandoffLease(ctx, parity.Arg[types.AgentId](t, call, 0), types.OrchId(parity.Arg[string](t, call, 1)), types.OrchId(parity.Arg[string](t, call, 2)), parity.Arg[int64](t, call, 3), optionalArg[int64](t, call, 4))
		sameOrError(t, call, id, err)
	case "adoptLease":
		id, err := s.AdoptLease(ctx, parity.Arg[types.AgentId](t, call, 0), types.OrchId(parity.Arg[string](t, call, 1)), parity.Arg[int64](t, call, 2))
		sameOrError(t, call, id, err)
	}
}

// optionalArg reads the argument at index when the call passed one, and answers nil when it left it out.
func optionalArg[T any](t *testing.T, call parity.Call, index int) *T {
	t.Helper()
	if index >= len(call.Args) {
		return nil
	}
	value := parity.Arg[T](t, call, index)
	return &value
}

// seedLeaseRows writes the rows the lease script's seed writes, in the same order, with the same ids and
// times. agent-rows.go owns harnesses, agents and their hosts, so those rows are plain INSERTs here, and
// the agent_hosts row goes through openLocation. The lease writes go through the Go writers.
func seedLeaseRows(t *testing.T, s *store.Store) {
	t.Helper()
	ctx := t.Context()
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
	// agent-rows.go owns harnesses and agents.
	exec("INSERT INTO harnesses (id, name, enabled_at) VALUES (?, ?, ?)", "pi", "pi", 1)
	must(s.EnsureHost(ctx, leaseHost, 1))
	agent := func(id string, spawnedBy any, createdAt int64) {
		t.Helper()
		exec("INSERT INTO agents (id, spawned_by, root_agent_id, harness_id, name, label, kind, session_token, claimed_at, created_at) VALUES (?, ?, 'lead', 'pi', ?, NULL, 'agent', NULL, NULL, ?)", id, spawnedBy, id, createdAt)
		must(s.Atomically(ctx, func(ctx context.Context) error {
			return store.OpenLocation(ctx, s.DB(), types.AgentId(id), createdAt, leaseHost.Id, "/work/"+id)
		}))
	}
	agent("lead", nil, 1)
	agent("worker-a", "lead", 2)
	agent("worker-b", "lead", 3)

	acquire := func(agentID types.AgentId, orchID types.OrchId, since int64) {
		t.Helper()
		_, err := s.AcquireLease(ctx, agentID, orchID, since)
		must(err)
	}
	fence := func(id int64) *int64 { return &id }
	acquire("worker-a", "lead", 10)
	acquire("worker-b", "lead", 11)
	_, err := s.HandoffLease(ctx, "worker-a", "lead", "worker-b", 12, fence(1))
	must(err)
	must(s.ReleaseLease(ctx, "worker-b", "lead", 20, nil))
	_, err = s.AdoptLease(ctx, "worker-a", "lead", 25)
	must(err)
	must(s.ExpireLease(ctx, "worker-a", 30))
	acquire("worker-a", "worker-b", 40)
	must(s.ReleaseLease(ctx, "worker-a", "worker-b", 45, fence(5)))
	acquire("worker-a", "lead", 50)
	acquire("worker-b", "worker-a", 51)
}
