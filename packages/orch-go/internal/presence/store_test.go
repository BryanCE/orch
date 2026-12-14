package presence

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// openTestStore opens the store of an orch dir, which the test made under its own temp dir.
func openTestStore(t *testing.T, root string) *store.Store {
	t.Helper()
	db, err := store.Open(context.Background(), root, time.Second)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// TestStorePresenceParity runs the TypeScript parity script on a presence root that holds one malformed directory,
// then calls each read-only export against the same root.
func TestStorePresenceParity(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "agents", "not-an-id"), 0o755); err != nil {
		t.Fatalf("make malformed presence dir: %v", err)
	}
	calls := parity.Calls(t, "scripts/parity/presence/store.ts", root)
	db := openTestStore(t, root)
	book := NewBook(func(error) {})
	for _, call := range calls {
		var got any
		switch call.Fn {
		case "presenceRootFault":
			got = PresenceRootFault(parity.Arg[types.OrchDir](t, call, 0))
		case "malformedPresenceDirs":
			found, err := MalformedPresenceDirs(parity.Arg[types.OrchDir](t, call, 0))
			if err != nil {
				t.Fatalf("malformedPresenceDirs: %v", err)
			}
			got = found
		case "spawnedRecords":
			records, err := SpawnedRecords(context.Background(), db)
			if err != nil {
				t.Fatalf("spawnedRecords: %v", err)
			}
			got = records
		case "loadPresence":
			presence, err := book.LoadPresence(context.Background(), db)
			if err != nil {
				t.Fatalf("loadPresence: %v", err)
			}
			got = presence
		case "presenceEntry":
			entry, err := book.PresenceEntry(context.Background(), db, parity.Arg[string](t, call, 1))
			if err != nil {
				t.Fatalf("presenceEntry: %v", err)
			}
			got = entry
		case "endDeadAgents":
			ended, err := book.EndDeadAgents(context.Background(), db, parity.Arg[int64](t, call, 1))
			if err != nil {
				t.Fatalf("endDeadAgents: %v", err)
			}
			got = ended
		case "reapDeadAgentRecords":
			removed, err := book.ReapDeadAgentRecords(context.Background(), db, control.NewPrompts(), parity.Arg[int64](t, call, 1), parity.Arg[int64](t, call, 2))
			if err != nil {
				t.Fatalf("reapDeadAgentRecords: %v", err)
			}
			got = removed
		case "closeOutboxForDeadTargets":
			closed, err := book.CloseOutboxForDeadTargets(context.Background(), db)
			if err != nil {
				t.Fatalf("closeOutboxForDeadTargets: %v", err)
			}
			got = closed
		case "runIsSettled":
			settled, err := book.RunIsSettled(context.Background(), db, parity.Arg[string](t, call, 1))
			if err != nil {
				t.Fatalf("runIsSettled: %v", err)
			}
			got = settled
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
		parity.Same(t, call, got)
	}
}

// TestRemovePresenceAgentDirMissing: a directory that is not there is not an error.
func TestRemovePresenceAgentDirMissing(t *testing.T) {
	if err := removePresenceAgentDir(filepath.Join(t.TempDir(), "gone")); err != nil {
		t.Fatalf("remove a missing dir: %v", err)
	}
}

// TestPresenceRootFault: a file where the agents directory belongs is a fault; a directory is not.
func TestPresenceRootFault(t *testing.T) {
	root := t.TempDir()
	if got := PresenceRootFault(types.OrchDir(root)); got != nil {
		t.Fatalf("no agents dir reads as a fault: %s", *got)
	}
	if err := os.WriteFile(filepath.Join(root, "agents"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write agents file: %v", err)
	}
	if got := PresenceRootFault(types.OrchDir(root)); got == nil {
		t.Fatal("a file where the agents dir belongs reads as no fault")
	}
}

// TestReapMalformedPresenceDirs removes the directory whose name is not a minted id and keeps the rest.
func TestReapMalformedPresenceDirs(t *testing.T) {
	root := types.OrchDir(t.TempDir())
	junk := filepath.Join(PresenceRoot(root), "junk")
	if err := os.MkdirAll(junk, 0o755); err != nil {
		t.Fatalf("make junk dir: %v", err)
	}
	removed, err := ReapMalformedPresenceDirs(root)
	if err != nil {
		t.Fatalf("reap malformed: %v", err)
	}
	if len(removed) != 1 || removed[0] != "junk" {
		t.Fatalf("removed %v, want [junk]", removed)
	}
	if _, err := os.Stat(junk); !os.IsNotExist(err) {
		t.Fatalf("junk dir still there: %v", err)
	}
}

// TestReapExpiredPresenceDirs removes a history directory of an agent that is not live once its last write is
// older than the cutoff, after the malformed directories.
func TestReapExpiredPresenceDirs(t *testing.T) {
	root := types.OrchDir(t.TempDir())
	db := openTestStore(t, string(root))
	if err := os.MkdirAll(filepath.Join(PresenceRoot(root), "junk"), 0o755); err != nil {
		t.Fatalf("make junk dir: %v", err)
	}
	id, err := shared.MintAgentId()
	if err != nil {
		t.Fatalf("mint id: %v", err)
	}
	dir := filepath.Join(PresenceRoot(root), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("make agent dir: %v", err)
	}
	file := filepath.Join(dir, "status.jsonl")
	if err := os.WriteFile(file, []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("write history: %v", err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatalf("age history file: %v", err)
	}
	if err := os.Chtimes(dir, old, old); err != nil {
		t.Fatalf("age agent dir: %v", err)
	}
	book := NewBook(func(error) {})
	removed, err := book.ReapExpiredPresenceDirs(context.Background(), root, db, time.Now())
	if err != nil {
		t.Fatalf("reap expired: %v", err)
	}
	if len(removed) != 2 || removed[0] != "junk" || removed[1] != id {
		t.Fatalf("removed %v, want [junk %s]", removed, id)
	}
}

// TestIsForeignKeyRefusal finds sqlite's foreign key message anywhere in the chain of wrapped errors.
func TestIsForeignKeyRefusal(t *testing.T) {
	refusal := fmt.Errorf("delete agent: %w", errors.New("FOREIGN KEY constraint failed"))
	if !isForeignKeyRefusal(refusal) {
		t.Error("a wrapped foreign key refusal was not recognised")
	}
	if isForeignKeyRefusal(errors.New("disk full")) {
		t.Error("an unrelated error was read as a foreign key refusal")
	}
	if isForeignKeyRefusal(nil) {
		t.Error("nil was read as a foreign key refusal")
	}
}
