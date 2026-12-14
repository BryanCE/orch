package settings

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestFileStorageReadAndWrite(t *testing.T) {
	file := types.SettingsFilePath(filepath.Join(t.TempDir(), "nested", "settings.json"))
	storage := projectSettingsStorage(file)
	got, err := storage.Read()
	if err != nil || got != nil {
		t.Fatalf("Read() = %v, %v; want absent", got, err)
	}
	if err := storage.WithLock(settingsLockPolicy{Retries: 1}, func(current *string) (string, error) {
		if current != nil {
			t.Fatalf("current = %q; want nil", *current)
		}
		return `{"schemaVersion":1}`, nil
	}); err != nil {
		t.Fatal(err)
	}
	got, err = storage.Read()
	if err != nil || got == nil || *got != `{"schemaVersion":1}` {
		t.Fatalf("Read() = %v, %v", got, err)
	}
	if _, err := os.Stat(string(file) + ".lock"); !os.IsNotExist(err) {
		t.Fatalf("lock remains: %v", err)
	}
}

func TestMemoryStorageChangeAndSettle(t *testing.T) {
	initial := "one"
	storage := InMemorySettingsStorage(&initial, "settings.json")
	if storage.Change() != nil {
		t.Fatal("unchanged text reports a change")
	}
	if err := storage.WithLock(settingsLockPolicy{}, func(current *string) (string, error) {
		if current == nil || *current != initial {
			t.Fatalf("current = %v", current)
		}
		return "two", nil
	}); err != nil {
		t.Fatal(err)
	}
	change := storage.Change()
	if change == nil || change.Base == nil || *change.Base != initial || change.Next != "two" {
		t.Fatalf("Change() = %#v", change)
	}
	storage.Settle(&initial)
	if storage.Change() != nil {
		t.Fatal("settled text reports a change")
	}
}
