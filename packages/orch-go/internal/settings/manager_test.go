package settings_test

import (
	"context"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type managerTestStorage struct {
	file types.SettingsFilePath
	text orchd.Optional[string]
}

func (s *managerTestStorage) File() types.SettingsFilePath { return s.file }
func (s *managerTestStorage) Read() (orchd.Optional[string], error) {
	return s.text, nil
}
func (s *managerTestStorage) WithLock(_ settings.SettingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) error {
	text, err := fn(s.text)
	if err != nil {
		return err
	}
	s.text = orchd.Some(text)
	return nil
}

func TestSettingsManagerOverMissingTextAndUpdate(t *testing.T) {
	storage := &managerTestStorage{file: "settings.json"}
	manager := settings.SettingsManagerOver(settings.TestRegistry(t), storage)
	if got := manager.File(); got != storage.file {
		t.Fatalf("File() = %q, want %q", got, storage.file)
	}
	if got, err := manager.CurrentOrNull(); err != nil || got != nil {
		t.Fatalf("CurrentOrNull() = %v, %v; want nil, nil", got, err)
	}
	if _, err := manager.Current(); err == nil {
		t.Fatal("Current() did not reject absent settings")
	}
	if err := manager.Update(context.Background(), func(current orchd.Optional[string]) (string, error) {
		if current.Set {
			t.Fatalf("mutate current = %q, want absent", current.Value)
		}
		return "settings text", nil
	}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	got, err := manager.Text()
	if err != nil || got != orchd.Some("settings text") {
		t.Fatalf("Text() = %v, want settings text", got)
	}
}

func TestProjectViewScopeAndInstallManager(t *testing.T) {
	global := settings.SettingsManagerOver(settings.TestRegistry(t), &managerTestStorage{file: "global/settings.json"})
	view := settings.ProjectViewSettingsManager(settings.TestRegistry(t), "/project", global)
	if view.Scope().Kind() != types.SettingsScopeKindView {
		t.Fatalf("view scope = %q", view.Scope().Kind())
	}
	if got := globalOf(view); got != global {
		t.Fatal("WithGlobalManager(view) did not run with its global manager")
	}
	if got := globalOf(global); got != global {
		t.Fatal("WithGlobalManager(global) did not run with the global manager")
	}
}

// globalOf is the global file's manager behind manager.
func globalOf(manager types.SettingsManager) types.SettingsManager {
	global, _ := settings.WithGlobalManager(manager, func(global types.SettingsManager) (types.SettingsManager, error) { return global, nil })
	return global
}

func TestSettingsManagerOverReloadOfAMalformedFileKeepsTheHeldValue(t *testing.T) {
	text := fmt.Sprintf(`{"schemaVersion": %d, "runtime": "node", "fleet": {"max_depth": 3}}`, settings.SETTINGS_SCHEMA)
	storage := &managerTestStorage{file: "settings.json", text: orchd.Some(text)}
	manager := settings.SettingsManagerOver(settings.TestRegistry(t), storage)
	if current, err := manager.Current(); err != nil || current.Fleet.MaxDepth != 3 {
		t.Fatalf("Current() = %v, %v; want max_depth 3", current.Fleet.MaxDepth, err)
	}
	malformed := "{not json"
	storage.text = orchd.Some(malformed)
	if _, err := manager.Reload(); err == nil {
		t.Fatal("Reload() of a malformed file was no error")
	}
	if current, err := manager.Current(); err != nil || current.Fleet.MaxDepth != 3 {
		t.Fatalf("Current() after a failed Reload = %v, %v; want the held max_depth 3", current.Fleet.MaxDepth, err)
	}
}

func TestProjectViewHoldsItsMergedSettingsUntilReload(t *testing.T) {
	text := fmt.Sprintf(`{"schemaVersion": %d, "runtime": "node", "fleet": {"max_depth": 2}}`, settings.SETTINGS_SCHEMA)
	global := settings.SettingsManagerOver(settings.TestRegistry(t), &managerTestStorage{file: types.SettingsFilePath(filepath.Join(t.TempDir(), "settings.json")), text: orchd.Some(text)})
	project := t.TempDir()
	writeProject := func(depth int) {
		if err := os.MkdirAll(filepath.Join(project, ".orch"), 0o755); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"schemaVersion": %d, "fleet": {"max_depth": %d}}`, settings.SETTINGS_SCHEMA, depth)
		if err := os.WriteFile(filepath.Join(project, ".orch", "settings.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeProject(3)
	view := settings.ProjectViewSettingsManager(settings.TestRegistry(t), project, global)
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

func depthText(depth int) string {
	return fmt.Sprintf(`{"schemaVersion": %d, "runtime": "node", "fleet": {"max_depth": %d}}`, settings.SETTINGS_SCHEMA, depth)
}

func TestEffectiveSeesAnUpdateOnTheNextRead(t *testing.T) {
	text := depthText(3)
	manager := settings.SettingsManagerOver(settings.TestRegistry(t), &managerTestStorage{file: "settings.json", text: orchd.Some(text)})
	if got := manager.Effective().Fleet.MaxDepth; got != 3 {
		t.Fatalf("Effective() max_depth = %d, want 3", got)
	}
	if err := manager.Update(context.Background(), func(orchd.Optional[string]) (string, error) { return depthText(5), nil }); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got := manager.Effective().Fleet.MaxDepth; got != 5 {
		t.Fatalf("Effective() after Update max_depth = %d, want 5", got)
	}
}

func TestEffectiveKeepsTheLastGoodValueWhenTheFileBecomesMalformed(t *testing.T) {
	text := depthText(3)
	storage := &managerTestStorage{file: "settings.json", text: orchd.Some(text)}
	manager := settings.SettingsManagerOver(settings.TestRegistry(t), storage)
	if got := manager.Effective().Fleet.MaxDepth; got != 3 {
		t.Fatalf("Effective() max_depth = %d, want 3", got)
	}
	if err := manager.Update(context.Background(), func(orchd.Optional[string]) (string, error) { return "{not json", nil }); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got := manager.Effective().Fleet.MaxDepth; got != 3 {
		t.Fatalf("Effective() of a malformed file max_depth = %d, want the last good 3", got)
	}
	if _, err := manager.CurrentOrNull(); err == nil {
		t.Fatal("CurrentOrNull() of a malformed file was no error")
	}
}

func TestEffectiveOfAMalformedFirstReadIsTheDefaults(t *testing.T) {
	malformed := "{not json"
	manager := settings.SettingsManagerOver(settings.TestRegistry(t), &managerTestStorage{file: "settings.json", text: orchd.Some(malformed)})
	if got, want := manager.Effective().Fleet.MaxDepth, settings.TestRegistry(t).Defaults().Fleet.MaxDepth; got != want {
		t.Fatalf("Effective() max_depth = %d, want the default %d", got, want)
	}
}
