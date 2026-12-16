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

const agentViewScript = "scripts/parity/store/agent-view.ts"

// TestAgentViewParity runs both directions. First, the script seeds a store and records what every
// reader returns; the Go readers, run on that store, must return the same. Second, a fresh store
// gets the same writes from Go, and the script's read-only run over it must record the same calls.
func TestAgentViewParity(t *testing.T) {
	ctx := t.Context()

	seeded := t.TempDir()
	calls := parity.Calls(t, agentViewScript, seeded)
	s, err := store.Open(ctx, seeded, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	var heard []string
	s.OnAgentRefreshed(func(agentID types.AgentId) { heard = append(heard, string(agentID)) })

	for _, call := range calls {
		checkAgentViewCall(t, s, &heard, call)
	}
	replayAgentViewOverGo(t, calls)
}

// checkAgentViewCall runs the Go reader that one recorded call names, and compares its result with the call. heard
// collects the agent ids the refresh hook reports.
func checkAgentViewCall(t *testing.T, s *store.Store, heard *[]string, call parity.Call) {
	t.Helper()
	ctx := t.Context()
	switch call.Fn {
	case "hostIdentity":
		// The machine's own identity. The second direction takes it from this call and writes it itself.
	case "agentViews":
		views, err := s.AgentViews(ctx)
		sameOrError(t, call, views, err)
	case "liveAgentViews":
		views, err := s.LiveAgentViews(ctx)
		sameOrError(t, call, views, err)
	case "agentView":
		view, err := s.AgentView(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, view, err)
	case "agentViewIndex":
		index, err := s.AgentViewIndex(ctx)
		sameOrError(t, call, index, err)
	case "liveViews":
		sameOrError(t, call, store.LiveViews(parity.Arg[map[string]orchd.AgentView](t, call, 0)), nil)
	case "environmentOf":
		environment, err := s.EnvironmentOf(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, environment, err)
	case "paneOf":
		pane, err := s.PaneOf(ctx, types.HereAgent{ID: types.AgentId(parity.Arg[string](t, call, 0))})
		sameOrError(t, call, pane, err)
	case "holderOf":
		holder, err := s.HolderOf(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, holder, err)
	case "refreshAgent":
		*heard = []string{}
		err := s.RefreshAgent(ctx, parity.Arg[types.AgentId](t, call, 0))
		sameOrError(t, call, *heard, err)
	default:
		t.Fatalf("unknown parity function %q", call.Fn)
	}
}

// replayAgentViewOverGo writes the seed through the Go writers into a fresh store, and checks that the script's
// read-only run over that store records the same calls.
func replayAgentViewOverGo(t *testing.T, calls []parity.Call) {
	t.Helper()
	ctx := t.Context()
	fresh := t.TempDir()
	written, err := store.Open(ctx, fresh, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	seedAgentView(t, written, hostOf(t, calls))
	if err := written.Close(); err != nil {
		t.Fatal(err)
	}
	again := parity.Calls(t, agentViewScript, fresh, "--read-only")
	if len(again) != len(calls) {
		t.Fatalf("the read-only run recorded %d calls, the seeded run %d", len(again), len(calls))
	}
	for i, call := range calls {
		if again[i].Fn != call.Fn || !bytes.Equal(again[i].Result, call.Result) {
			t.Errorf("call %d (%s) differs over the Go-written store:\nseeded: %s\nread:   %s", i, call.Fn, call.Result, again[i].Result)
		}
	}
}

// sameOrError compares a Go reader's result with the recorded call: the error when the reader failed, the value otherwise.
func sameOrError(t *testing.T, call parity.Call, value any, err error) {
	t.Helper()
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	parity.Same(t, call, value)
}

// hostOf returns the host the script recorded as this machine's.
func hostOf(t *testing.T, calls []parity.Call) orchd.HostIdentity {
	t.Helper()
	for _, call := range calls {
		if call.Fn == "hostIdentity" {
			var host orchd.HostIdentity
			if err := json.Unmarshal(call.Result, &host); err != nil {
				t.Fatal(err)
			}
			return host
		}
	}
	t.Fatal("the script recorded no hostIdentity call")
	return orchd.HostIdentity{}
}

// seedAgentView writes the rows the script's seed writes, in the same order, with the same ids and
// times. A row whose writer is not ported yet is a plain INSERT, and the comment names the Go file that
// will own it. EnsureHost is the Go writer of the hosts row.
func seedAgentView(t *testing.T, s *store.Store, local orchd.HostIdentity) {
	t.Helper()
	ctx := t.Context()
	far := orchd.HostIdentity{Id: "far-host", Name: "far", Os: orchd.HostOsLinux}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := s.DB().Exec(ctx, store.Stmt(query, args...)); err != nil {
			t.Fatal(err)
		}
	}
	// agent-rows.go owns harnesses, plexers, agents, agent_hosts, agent_endings and agent_worktrees.
	exec("INSERT INTO harnesses (id, name, enabled_at) VALUES (?, ?, ?)", "pi", "pi", 1)
	exec("INSERT INTO plexers (id, name, enabled_at) VALUES (?, ?, ?)", "tmux", "tmux", 1)
	agent := func(id string, spawnedBy, label any, host orchd.HostIdentity, cwd string, createdAt int64) {
		t.Helper()
		if err := s.EnsureHost(ctx, host, createdAt); err != nil {
			t.Fatal(err)
		}
		exec("INSERT INTO agents (id, spawned_by, root_agent_id, harness_id, name, label, kind, session_token, claimed_at, created_at) VALUES (?, ?, 'lead', 'pi', ?, ?, 'agent', NULL, NULL, ?)", id, spawnedBy, id, label, createdAt)
		exec("INSERT INTO agent_hosts (agent_id, since, until, host_id, cwd) VALUES (?, ?, NULL, ?, ?)", id, createdAt, host.Id, cwd)
	}
	agent("lead", nil, nil, local, "/work/lead", 1)
	agent("worker-a", "lead", "A", local, "/work/worker-a", 2)
	agent("remote", "lead", nil, far, "/srv/remote", 3)
	agent("gone", "lead", nil, local, "/work/gone", 4)
	exec("INSERT INTO agent_endings (agent_id, ended_at, closed_by) VALUES (?, ?, ?)", "gone", 50, "lead")
	exec("INSERT INTO agent_worktrees (agent_id, path, branch, base, provider) VALUES (?, ?, ?, ?, ?)", "worker-a", "/work/wt-a", "orch/worker-a", "main", "git")
	// lease-rows.go owns agent_leases.
	exec("INSERT INTO agent_leases (agent_id, orch_id, since, until, release_reason) VALUES (?, ?, ?, NULL, NULL)", "worker-a", "lead", 10)
	exec("INSERT INTO agent_leases (agent_id, orch_id, since, until, release_reason) VALUES (?, ?, ?, NULL, NULL)", "remote", "lead", 11)
	// space-rows.go owns spaces; interval-rows.go owns the satellites that follow.
	exec("INSERT INTO spaces (id, name, created_by, created_at) VALUES (?, ?, NULL, ?)", "space-1", "Main", 5)
	exec("INSERT INTO agent_spaces (agent_id, since, until, space_id) VALUES (?, ?, NULL, ?)", "worker-a", 12, "space-1")
	exec("INSERT INTO agent_tunings (agent_id, since, until, model, thinking) VALUES (?, ?, NULL, ?, ?)", "worker-a", 13, "m-1", "high")
	exec("INSERT INTO agent_tunings (agent_id, since, until, model, thinking) VALUES (?, ?, NULL, ?, ?)", "lead", 14, "m-2", nil)
	exec("INSERT INTO agent_forms (agent_id, since, until, form) VALUES (?, ?, NULL, ?)", "worker-a", 15, "tui")
	exec("INSERT INTO agent_handles (agent_id, since, until, handle) VALUES (?, ?, NULL, ?)", "worker-a", 16, "pane-7")
	exec("INSERT INTO agent_plexers (agent_id, plexer_id) VALUES (?, ?)", "worker-a", "tmux")
	exec("INSERT INTO agent_handles (agent_id, since, until, handle) VALUES (?, ?, NULL, ?)", "lead", 17, "pane-1")
	exec("INSERT INTO agent_plexers (agent_id, plexer_id) VALUES (?, ?)", "lead", "tmux")
}
