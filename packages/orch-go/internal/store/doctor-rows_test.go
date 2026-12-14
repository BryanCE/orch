package store

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func openDoctorStore(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(t.Context(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, dir
}

func execAll(t *testing.T, s *Store, statements ...string) {
	t.Helper()
	for _, statement := range statements {
		if _, err := s.db.ExecContext(t.Context(), statement); err != nil {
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
	if err != nil || !reflect.DeepEqual(leases, []LeaseRow{{AgentID: "a2", HolderID: "a1"}}) {
		t.Fatalf("OpenLeaseRows = %v, %v", leases, err)
	}
	environments, err := s.OpenEnvironmentRows(ctx)
	if err != nil || !reflect.DeepEqual(environments, []EnvironmentRow{{AgentID: "a2", PlexerID: "tmux", Handle: "%1"}}) {
		t.Fatalf("OpenEnvironmentRows = %v, %v", environments, err)
	}
	orphans, err := s.OpenOrphanRows(ctx)
	spawner := "a1"
	if err != nil || !reflect.DeepEqual(orphans, []OrphanRow{{AgentID: "a3", SpawnerID: &spawner}}) {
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

func TestRegisterMemoReset(t *testing.T) {
	ran := 0
	RegisterMemoReset(func() { ran++ })
	s, err := Open(t.Context(), t.TempDir(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if ran != 0 {
		t.Fatalf("closing one store ran the reset %d times, want 0", ran)
	}
	if err := CloseAllStores(); err != nil {
		t.Fatal(err)
	}
	if ran != 1 {
		t.Fatalf("CloseAllStores ran the reset %d times, want 1", ran)
	}
}

func TestStoreReplaced(t *testing.T) {
	_, dir := openDoctorStore(t)
	orchDir := types.OrchDir(dir)
	if StoreReplaced(orchDir) {
		t.Fatal("a store just opened reads as replaced")
	}
	if StoreReplaced(types.OrchDir(t.TempDir())) {
		t.Fatal("an orch dir never opened reads as replaced")
	}
	path := DatabasePath(orchDir)
	if err := os.Rename(path, path+".old"); err != nil {
		t.Skipf("cannot move an open store file here: %v", err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if !StoreReplaced(orchDir) {
		t.Fatal("a store file replaced under the connection reads as unchanged")
	}
}

func TestStoreReplacedIgnoresReadOnlyOpen(t *testing.T) {
	dir := t.TempDir()
	orchDir := types.OrchDir(dir)
	created, err := Open(t.Context(), dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := created.Close(); err != nil {
		t.Fatal(err)
	}
	readOnly, err := OpenReadOnly(t.Context(), DatabasePath(orchDir), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = readOnly.Close() })
	path := DatabasePath(orchDir)
	if err := os.Rename(path, path+".old"); err != nil {
		t.Skipf("cannot move an open store file here: %v", err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// The TypeScript store tracks only the opens it makes for writing, so a replaced file under a
	// read-only open reads as unchanged.
	if StoreReplaced(orchDir) {
		t.Fatal("a store file replaced under a read-only open reads as replaced")
	}
}
