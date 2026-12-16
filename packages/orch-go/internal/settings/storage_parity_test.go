package settings_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// replayWithLock writes the call's text under the lock and compares what the write saw and left.
func replayWithLock(t *testing.T, call parity.Call, store settings.SettingsStorage, policy settings.SettingsLockPolicy) {
	next := parity.Arg[string](t, call, 1)
	var seen orchd.Optional[string]
	err := settings.SettingsStorageWithLock(store, policy, func(current orchd.Optional[string]) (string, error) {
		seen = current
		return next, nil
	})
	if err != nil {
		parity.SameError(t, call, err)
		return
	}
	after, err := settings.SettingsStorageRead(store)
	parity.SameResult(t, call, map[string]any{"seen": seen, "after": after}, err)
}

// replayHeldLock writes while another process holds the lock, and compares the refusal with the
// working directory masked.
func replayHeldLock(t *testing.T, call parity.Call, store settings.SettingsStorage, policy settings.SettingsLockPolicy, work string) {
	lockFile := string(settings.SettingsStorageFile(store)) + ".lock"
	if err := os.WriteFile(lockFile, []byte("1"), 0o600); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(lockFile) }()
	err := settings.SettingsStorageWithLock(store, policy, func(orchd.Optional[string]) (string, error) { return "never\n", nil })
	if err == nil {
		parity.Same(t, call, "wrote")
		return
	}
	parity.Same(t, call, strings.ReplaceAll(err.Error(), work, "<dir>"))
}

// sameChange compares a held storage's change, or null when it has none.
func sameChange(t *testing.T, call parity.Call, change *settings.SettingsChange) {
	if change == nil {
		parity.Same(t, call, json.RawMessage("null"))
		return
	}
	parity.Same(t, call, map[string]any{"base": change.Base, "next": change.Next})
}

// TestSettingsStorageParity replays the calls the TypeScript script made on its file, project and
// held storages on the Go storages, in the same order, and compares what each returns.
func TestSettingsStorageParity(t *testing.T) {
	given := t.TempDir()
	work := filepath.Join(given, "go")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	policy := settings.SettingsLockPolicy{Retries: 2, IntervalMs: 1, StaleMs: 3_600_000}
	projectFile := filepath.Join(work, "project", ".orch", "settings.json")
	held := "one\n"
	file := settings.FileSettingsStorage(types.OrchDir(filepath.Join(work, "orch")))
	fixed := types.SettingsFilePath("/orch/settings.json")
	inMemory := map[string]*settings.HeldSettingsStorage{
		"held":  settings.InMemorySettingsStorage(orchd.Some(held), fixed),
		"empty": settings.InMemorySettingsStorage(orchd.Optional[string]{}, fixed),
	}
	stores := map[string]settings.SettingsStorage{
		"file":    settings.LendStorage(file),
		"project": settings.ProjectSettingsStorage(types.SettingsFilePath(projectFile)),
		"held":    settings.LendStorage(inMemory["held"]),
		"empty":   settings.LendStorage(inMemory["empty"]),
	}
	holder := func(name string) *settings.HeldSettingsStorage {
		store, ok := inMemory[name]
		if !ok {
			t.Fatalf("%s is not a held storage", name)
		}
		return store
	}
	for _, call := range parity.Calls(t, "scripts/parity/settings/storage.ts", given) {
		t.Run(call.Fn, func(t *testing.T) {
			name := parity.Arg[string](t, call, 0)
			store := stores[name]
			switch call.Fn {
			case "FileSettingsStorage.Read", "ProjectSettingsStorage.Read", "InMemorySettingsStorage.Read":
				text, err := settings.SettingsStorageRead(store)
				parity.SameResult(t, call, text, err)
			case "FileSettingsStorage.WithLock", "ProjectSettingsStorage.WithLock", "InMemorySettingsStorage.WithLock":
				replayWithLock(t, call, store, policy)
			case "FileSettingsStorage.WithLock held", "ProjectSettingsStorage.WithLock held":
				replayHeldLock(t, call, store, policy, work)
			case "InMemorySettingsStorage.Change":
				sameChange(t, call, holder(name).Change())
			case "InMemorySettingsStorage.Settle":
				text := parity.Arg[orchd.Optional[string]](t, call, 1)
				holder(name).Settle(text)
				after, err := settings.SettingsStorageRead(store)
				parity.SameResult(t, call, after, err)
			default:
				t.Fatalf("unknown parity function %q", call.Fn)
			}
		})
	}
}
