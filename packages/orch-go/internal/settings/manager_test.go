package settings

import (
	"context"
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
