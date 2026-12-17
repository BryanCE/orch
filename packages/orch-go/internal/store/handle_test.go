package store_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// removeStoreFiles removes the store file and its sidecars, as a reset does.
func removeStoreFiles(t *testing.T, orchDir string) {
	t.Helper()
	path := filepath.Join(orchDir, orchd.StoreFilesDatabase)
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := os.Remove(path + suffix); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}

func TestHandleReopenFollowsTheReplacedFile(t *testing.T) {
	ctx := context.Background()
	orchDir := t.TempDir()
	handle, err := store.OpenHandle(ctx, orchDir, time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := handle.Close(ctx); err != nil {
			t.Errorf("close handle: %v", err)
		}
	})
	first := handle.Get()
	if _, err := first.DB().Exec(ctx, store.Stmt("CREATE TABLE handle_probe (id INTEGER)")); err != nil {
		t.Fatal(err)
	}

	// A reset replaces the store: the old file and its sidecars go, and a new one is made in its place.
	// Windows cannot remove an open file, so the handle closes its store first, as a daemon stop does.
	if err := handle.Close(ctx); err != nil {
		t.Fatal(err)
	}
	removeStoreFiles(t, orchDir)
	if err := handle.Reopen(ctx); err != nil {
		t.Fatal(err)
	}

	second := handle.Get()
	if second == first {
		t.Fatal("Get returns the connection to the replaced file")
	}
	var count int
	if err := second.DB().QueryRow(ctx, store.Stmt("SELECT count(*) FROM sqlite_master WHERE name = 'handle_probe'"))(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("the reopened store still holds the replaced file's table")
	}
	if err := first.DB().PingContext(ctx); err == nil {
		t.Fatal("the connection to the replaced file is still open")
	}
}

func TestHandleReopenKeepsTheConnectionWhenTheNewFileDoesNotOpen(t *testing.T) {
	ctx := context.Background()
	orchDir := t.TempDir()
	handle, err := store.OpenHandle(ctx, orchDir, time.Second, func() time.Time { return time.Unix(0, 0) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := handle.Close(ctx); err != nil {
			t.Errorf("close handle: %v", err)
		}
	})
	first := handle.Get()
	handle.SetOrchDir(filepath.Join(orchDir, "missing", "directory"))
	if err := handle.Reopen(ctx); err == nil {
		t.Fatal("Reopen opened a store in a directory that does not exist")
	}
	if handle.Get() != first {
		t.Fatal("a failed Reopen replaced the connection")
	}
	if err := first.DB().PingContext(ctx); err != nil {
		t.Fatalf("a failed Reopen closed the connection: %v", err)
	}
}
