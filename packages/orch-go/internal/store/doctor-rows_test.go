package store_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func openDoctorStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := store.Open(t.Context(), dir, time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close(t.Context()) })
	return s, dir
}

func execAll(t *testing.T, s *store.Store, statements ...string) {
	t.Helper()
	for _, statement := range statements {
		if _, err := s.DB().Exec(t.Context(), store.Stmt(statement)); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
}

func TestDoctorRows(t *testing.T) {
	ctx := t.Context()
	s, _ := openDoctorStore(t)
	execAll(t, s,
		"PRAGMA foreign_keys = OFF",
		"INSERT INTO agents (id, spawned_by, root_agent_id, harness_id, name, kind, created_at) VALUES ('a1', NULL, 'a1', 'h', 'root', 'agent', 1), ('a2', 'a1', 'a1', 'h', 'twin', 'agent', 2), ('a3', 'a1', 'a1', 'h', 'twin', 'agent', 3), ('a4', 'a1', 'a1', 'h', 'ended', 'agent', 4)",
		"INSERT INTO agent_leases (agent_id, orch_id, since, until, release_reason) VALUES ('a2', 'a1', 1, NULL, NULL), ('a3', 'a1', 1, 5, 'released')",
		"INSERT INTO agent_processes (agent_id, since, until, pid) VALUES ('a2', 1, NULL, 10), ('a3', 1, NULL, 11), ('a4', 1, NULL, 12)",
		"INSERT INTO agent_endings (agent_id, ended_at) VALUES ('a4', 9)",
		"INSERT INTO agent_plexers (agent_id, plexer_id) VALUES ('a2', 'tmux'), ('a3', 'tmux'), ('a4', 'tmux')",
		"INSERT INTO agent_handles (agent_id, since, until, handle) VALUES ('a2', 1, NULL, '%1'), ('a4', 1, NULL, '%4')",
	)

	leases, err := s.OpenLeaseRows(ctx)
	if err != nil || !reflect.DeepEqual(leases, []store.LeaseRow{{AgentID: "a2", HolderID: "a1"}}) {
		t.Fatalf("OpenLeaseRows = %v, %v", leases, err)
	}
	environments, err := s.OpenEnvironmentRows(ctx)
	if err != nil || !reflect.DeepEqual(environments, []store.EnvironmentRow{{AgentID: "a2", PlexerID: "tmux", Handle: "%1"}}) {
		t.Fatalf("OpenEnvironmentRows = %v, %v", environments, err)
	}
	orphans, err := s.OpenOrphanRows(ctx)
	spawner := "a1"
	if err != nil || !reflect.DeepEqual(orphans, []store.OrphanRow{{AgentID: "a3", SpawnerID: orchd.Some(spawner)}}) {
		t.Fatalf("OpenOrphanRows = %v, %v", orphans, err)
	}
	ids, err := s.AgentIDsByName(ctx, "twin")
	if err != nil || !reflect.DeepEqual(ids, []string{"a2", "a3"}) {
		t.Fatalf("AgentIDsByName = %v, %v", ids, err)
	}
	none, err := s.AgentIDsByName(ctx, "nobody")
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("AgentIDsByName of an unknown name = %v, %v", none, err)
	}
}

func TestStoreHandleDetectsReplacement(t *testing.T) {
	dir := t.TempDir()
	handle, err := store.OpenHandle(t.Context(), dir, time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := handle.Close(t.Context()); err != nil {
			t.Error(err)
		}
	})
	if handle.StoreReplaced() {
		t.Fatal("a store just opened reads as replaced")
	}
	path := store.DatabasePath(types.OrchDir(dir))
	if err := os.Rename(path, path+".old"); err != nil {
		t.Skipf("cannot move an open store file here: %v", err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !handle.StoreReplaced() {
		t.Fatal("a store file replaced under the handle reads as unchanged")
	}
}
