package settings

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type managerTestStorage struct {
	file types.SettingsFilePath
	text *string
}

func (s *managerTestStorage) File() types.SettingsFilePath { return s.file }
func (s *managerTestStorage) Read() (*string, error) {
	if s.text == nil {
		return nil, nil
	}
	copy := *s.text
	return &copy, nil
}
func (s *managerTestStorage) WithLock(_ SettingsLockPolicy, fn func(*string) (string, error)) error {
	text, err := fn(s.text)
	if err != nil {
		return err
	}
	s.text = &text
	return nil
}

func TestSettingsManagerOverMissingTextAndUpdate(t *testing.T) {
	storage := &managerTestStorage{file: "settings.json"}
	manager := SettingsManagerOver(storage)
	if got := manager.File(); got != storage.file {
		t.Fatalf("File() = %q, want %q", got, storage.file)
	}
	if got, err := manager.CurrentOrNull(); err != nil || got != nil {
		t.Fatalf("CurrentOrNull() = %v, %v; want nil, nil", got, err)
	}
	if _, err := manager.Current(); err == nil {
		t.Fatal("Current() did not reject absent settings")
	}
	if err := manager.Update(context.Background(), func(current *string) string {
		if current != nil {
			t.Fatalf("mutate current = %q, want nil", *current)
		}
		return "settings text"
	}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got := manager.Text(); got == nil || *got != "settings text" {
		t.Fatalf("Text() = %v, want settings text", got)
	}
}

func TestProjectViewScopeAndInstallManager(t *testing.T) {
	install := SettingsManagerOver(&managerTestStorage{file: "install/settings.json"})
	view := ProjectViewSettingsManager("/project", install)
	if view.Scope().Kind() != types.SettingsScopeKindView {
		t.Fatalf("view scope = %q", view.Scope().Kind())
	}
	if got := InstallManagerOf(view); got != install {
		t.Fatal("InstallManagerOf(view) did not return its install manager")
	}
	if got := InstallManagerOf(install); got != install {
		t.Fatal("InstallManagerOf(install) did not return the install manager")
	}
}

func TestSettingsManagerOverReloadOfAMalformedFileKeepsTheHeldValue(t *testing.T) {
	text := fmt.Sprintf(`{"schemaVersion": %d, "runtime": "node", "fleet": {"max_depth": 3}}`, SETTINGS_SCHEMA)
	storage := &managerTestStorage{file: "settings.json", text: &text}
	manager := SettingsManagerOver(storage)
	if current, err := manager.Current(); err != nil || current.Fleet.MaxDepth != 3 {
		t.Fatalf("Current() = %v, %v; want max_depth 3", current.Fleet.MaxDepth, err)
	}
	malformed := "{not json"
	storage.text = &malformed
	if _, err := manager.Reload(); err == nil {
		t.Fatal("Reload() of a malformed file was no error")
	}
	if current, err := manager.Current(); err != nil || current.Fleet.MaxDepth != 3 {
		t.Fatalf("Current() after a failed Reload = %v, %v; want the held max_depth 3", current.Fleet.MaxDepth, err)
	}
}

func TestProjectViewHoldsItsMergedSettingsUntilReload(t *testing.T) {
	text := fmt.Sprintf(`{"schemaVersion": %d, "runtime": "node", "fleet": {"max_depth": 2}}`, SETTINGS_SCHEMA)
	install := SettingsManagerOver(&managerTestStorage{file: types.SettingsFilePath(filepath.Join(t.TempDir(), "settings.json")), text: &text})
	project := t.TempDir()
	writeProject := func(depth int) {
		if err := os.MkdirAll(filepath.Join(project, ".orch"), 0o755); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"schemaVersion": %d, "fleet": {"max_depth": %d}}`, SETTINGS_SCHEMA, depth)
		if err := os.WriteFile(filepath.Join(project, ".orch", "settings.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeProject(3)
	view := ProjectViewSettingsManager(project, install)
	if current, err := view.Current(); err != nil || current.Fleet.MaxDepth != 3 {
		t.Fatalf("Current() = %v, %v; want max_depth 3", current.Fleet.MaxDepth, err)
	}
	writeProject(5)
	if current, err := view.Current(); err != nil || current.Fleet.MaxDepth != 3 {
		t.Fatalf("Current() before Reload = %v, %v; want the held max_depth 3", current.Fleet.MaxDepth, err)
	}
	if reloaded, err := view.Reload(); err != nil || reloaded == nil || reloaded.Fleet.MaxDepth != 5 {
		t.Fatalf("Reload() = %v, %v; want max_depth 5", reloaded, err)
	}
}
