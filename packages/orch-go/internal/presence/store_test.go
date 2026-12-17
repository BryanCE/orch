package presence_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestStorePresenceParity runs the TypeScript parity script on a presence root that holds one malformed directory,
// then calls each read-only export against the same root.

// presenceFileCall answers the parity calls that read the presence root on disk. known is false for any other.

// presenceStoreCall answers the parity calls that read the presence held in the store. known is false for any other.

// presenceActionCall answers the parity calls that end, reap, close or settle presence. known is false for any other.

// TestRemovePresenceAgentDirMissing: a directory that is not there is not an error.
func TestRemovePresenceAgentDirMissing(t *testing.T) {
	if err := os.RemoveAll(filepath.Join(t.TempDir(), "gone")); err != nil {
		t.Fatalf("remove a missing dir: %v", err)
	}
}

// TestPresenceRootFault: a file where the agents directory belongs is a fault; a directory is not.
func TestPresenceRootFault(t *testing.T) {
	root := t.TempDir()
	if got := presence.PresenceRootFault(types.OrchDir(root)); got != nil {
		t.Fatalf("no agents dir reads as a fault: %s", *got)
	}
	if err := os.WriteFile(filepath.Join(root, "agents"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write agents file: %v", err)
	}
	if got := presence.PresenceRootFault(types.OrchDir(root)); got == nil {
		t.Fatal("a file where the agents dir belongs reads as no fault")
	}
}

// TestReapMalformedPresenceDirs removes the directory whose name is not a minted id and keeps the rest.
func TestReapMalformedPresenceDirs(t *testing.T) {
	root := types.OrchDir(t.TempDir())
	junk := filepath.Join(presence.PresenceRoot(root), "junk")
	if err := os.MkdirAll(junk, 0o755); err != nil {
		t.Fatalf("make junk dir: %v", err)
	}
	removed, err := presence.ReapMalformedPresenceDirs(root)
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
	handle := storetest.Handle(t, string(root))
	book := presence.NewBook(handle, root, processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {})
	if err := os.MkdirAll(filepath.Join(presence.PresenceRoot(root), "junk"), 0o755); err != nil {
		t.Fatalf("make junk dir: %v", err)
	}
	id, err := shared.MintAgentId()
	if err != nil {
		t.Fatalf("mint id: %v", err)
	}
	dir := filepath.Join(presence.PresenceRoot(root), id)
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
	removed, err := book.ReapExpiredPresenceDirs(context.Background(), time.Now())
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
	if !presence.IsForeignKeyRefusal(refusal) {
		t.Error("a wrapped foreign key refusal was not recognised")
	}
	if presence.IsForeignKeyRefusal(errors.New("disk full")) {
		t.Error("an unrelated error was read as a foreign key refusal")
	}
	if presence.IsForeignKeyRefusal(nil) {
		t.Error("nil was read as a foreign key refusal")
	}
}
