package settings_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestFileStorageReadAndWrite(t *testing.T) {
	file := types.SettingsFilePath(filepath.Join(t.TempDir(), "nested", "settings.json"))
	storage := settings.ProjectSettingsStorage(file)
	got, err := settings.SettingsStorageRead(storage)
	if err != nil || got.Set {
		t.Fatalf("Read() = %v, %v; want absent", got, err)
	}
	if err := settings.SettingsStorageWithLock(storage, settings.SettingsLockPolicy{Retries: 1}, func(current orchd.Optional[string]) (string, error) {
		if current.Set {
			t.Fatalf("current = %q; want absent", current.Value)
		}
		return `{"schemaVersion":1}`, nil
	}); err != nil {
		t.Fatal(err)
	}
	got, err = settings.SettingsStorageRead(storage)
	if err != nil || !got.Set || got.Value != `{"schemaVersion":1}` {
		t.Fatalf("Read() = %v, %v", got, err)
	}
	if _, err := os.Stat(string(file) + ".lock"); !os.IsNotExist(err) {
		t.Fatalf("lock remains: %v", err)
	}
}

func TestMemoryStorageChangeAndSettle(t *testing.T) {
	initial := "one"
	storage := settings.InMemorySettingsStorage(orchd.Some(initial), "settings.json")
	if storage.Change() != nil {
		t.Fatal("unchanged text reports a change")
	}
	if err := storage.WithLock(settings.SettingsLockPolicy{}, func(current orchd.Optional[string]) (string, error) {
		if !current.Set || current.Value != initial {
			t.Fatalf("current = %v", current)
		}
		return "two", nil
	}); err != nil {
		t.Fatal(err)
	}
	change := storage.Change()
	if change == nil || !change.Base.Set || change.Base.Value != initial || change.Next != "two" {
		t.Fatalf("Change() = %#v", change)
	}
	storage.Settle(orchd.Some(initial))
	if storage.Change() != nil {
		t.Fatal("settled text reports a change")
	}
}
